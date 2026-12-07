package archiveextraction

import (
	"fmt"
	"sort"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "archive-extraction",
		Summary:        "an archive is extracted with absolute paths or unchecked",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(archiveExtractionCheck)
}

// archiveExtractionTarArgs is what bashq reads in the arguments of tar.
type archiveExtractionTarArgs struct {
	extract  bool
	absolute bool         // -P, --absolute-names
	file     *syntax.Word // -f FILE, --file=FILE; nil for stdin
}

// archiveExtractionParseTar reads the arguments of tar, in its three styles:
// tar xzf a.tgz, tar -xzf a.tgz, tar --extract --file=a.tgz.
func archiveExtractionParseTar(args []*syntax.Word) archiveExtractionTarArgs {
	var t archiveExtractionTarArgs
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		if !ok {
			continue
		}
		cluster := ""
		switch {
		case v == "--extract" || v == "--get":
			t.extract = true
		case v == "--absolute-names":
			t.absolute = true
		case v == "--file" && i+1 < len(args):
			i++
			t.file = args[i]
		case strings.HasPrefix(v, "--file="):
			t.file = args[i] // --file=a.tgz: the word holds the name
		case strings.HasPrefix(v, "--"):
		case strings.HasPrefix(v, "-"):
			cluster = v[1:]
		case i == 0:
			cluster = v // the old style: tar xzf a.tgz
		}
		for j, r := range cluster {
			switch r {
			case 'x':
				t.extract = true
			case 'P':
				t.absolute = true
			case 'f':
				if j == len(cluster)-1 && i+1 < len(args) {
					i++
					t.file = args[i]
				}
			}
		}
	}
	return t
}

// archiveExtractionCheck reports archives extracted without care:
//
//   - tar -P, which extracts absolute paths and .. as they are, so an
//     archive can write anywhere on the host;
//   - an archive downloaded (curl -o, wget -O) then extracted (tar x,
//     unzip) with no check of a checksum or signature in between, in
//     source order: a compromised server or a cut download unpacks
//     whatever it sent;
//   - a download piped straight into tar.
func archiveExtractionCheck(in *check.Inspector) {
	if !in.On("archive-extraction") {
		return
	}
	type event struct {
		kind byte // 'd'ownload, 'v'erify, 'x'tract
		file string
		pos  syntax.Pos
	}
	var events []event
	inPipe := map[*syntax.BinaryCmd]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.BinaryCmd:
			if (c.Op != syntax.Pipe && c.Op != syntax.PipeAll) || inPipe[c] {
				return true
			}
			stages := check.Pipeline(c, inPipe)
			fetched := false
			for _, s := range stages {
				if check.Downloads(s) {
					fetched = true
					continue
				}
				call, ok := s.Cmd.(*syntax.CallExpr)
				if !ok || !fetched {
					continue
				}
				if name, args := check.Command(call); name == "tar" || name == "bsdtar" {
					if t := archiveExtractionParseTar(args); t.extract && (t.file == nil || check.SecurityhostWordText(t.file) == "-") {
						in.Add("archive-extraction", c.Pos(), 1, "a download is extracted as it arrives, unchecked: download it to a file, verify its checksum or signature (sha256sum -c), then extract it")
					}
				}
			}
		case *syntax.CallExpr:
			name, args := check.Command(c)
			switch name {
			case "tar", "bsdtar":
				t := archiveExtractionParseTar(args)
				if t.extract && t.absolute {
					in.Add("archive-extraction", c.Pos(), 1, "tar -P extracts absolute paths and .. as they are: the archive can write anywhere; drop -P")
				}
				if t.extract && t.file != nil {
					events = append(events, event{'x', strings.TrimPrefix(check.SecurityhostWordText(t.file), "--file="), c.Pos()})
				}
			case "unzip":
				for _, w := range args {
					if v, ok := check.Static(w); !ok || !strings.HasPrefix(v, "-") {
						events = append(events, event{'x', check.SecurityhostWordText(w), c.Pos()})
						break
					}
				}
			case "curl", "wget":
				if f := archiveExtractionDownloadedFile(name, args); f != "" {
					events = append(events, event{'d', f, c.Pos()})
				}
			case "sha1sum", "sha224sum", "sha256sum", "sha384sum", "sha512sum", "shasum", "b2sum", "md5sum", "cksum", "gpgv", "cosign", "minisign":
				events = append(events, event{'v', "", c.Pos()})
			case "gpg", "gpg2", "openssl":
				for _, w := range args {
					if v, _ := check.Static(w); v == "--verify" || v == "-verify" {
						events = append(events, event{'v', "", c.Pos()})
						break
					}
				}
			}
		}
		return true
	})
	sort.SliceStable(events, func(i, j int) bool { return events[i].pos.Offset() < events[j].pos.Offset() })
	downloaded := map[string]bool{}
	for _, e := range events {
		switch e.kind {
		case 'd':
			downloaded[e.file] = true
		case 'v':
			downloaded = map[string]bool{} // a check covers what came before
		case 'x':
			if downloaded[e.file] {
				in.Add("archive-extraction", e.pos, 1, fmt.Sprintf("%s is extracted right after its download, unchecked: verify its checksum or signature first (sha256sum -c)", e.file))
				delete(downloaded, e.file)
			}
		}
	}
}

// archiveExtractionDownloadedFile returns the file curl or wget writes, as the
// script spells it, or "" when it writes to standard output.
func archiveExtractionDownloadedFile(name string, args []*syntax.Word) string {
	outShort, outLong := "o", "--output"
	if name == "wget" {
		outShort, outLong = "O", "--output-document"
	}
	url := ""
	remoteName := name == "wget"
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		if !ok {
			if strings.Contains(check.Prefix(args[i]), "://") {
				url = check.Prefix(args[i])
			}
			continue
		}
		switch {
		case v == outLong && i+1 < len(args):
			return archiveExtractionStdout(check.SecurityhostWordText(args[i+1]))
		case strings.HasPrefix(v, outLong+"="):
			return archiveExtractionStdout(strings.TrimPrefix(v, outLong+"="))
		case name == "curl" && (v == "-O" || v == "--remote-name"):
			remoteName = true
		case strings.HasPrefix(v, "--"):
		case strings.HasPrefix(v, "-") && len(v) > 1:
			cluster := v[1:]
			if k := strings.Index(cluster, outShort); k >= 0 {
				if k < len(cluster)-1 {
					return archiveExtractionStdout(cluster[k+1:]) // -ofile, -O-
				}
				if i+1 < len(args) {
					return archiveExtractionStdout(check.SecurityhostWordText(args[i+1]))
				}
			}
			if name == "curl" && strings.Contains(cluster, "O") {
				remoteName = true
			}
		case strings.Contains(v, "://"):
			url = v
		}
	}
	if remoteName && url != "" {
		base := url[strings.LastIndex(url, "/")+1:]
		if i := strings.IndexAny(base, "?#"); i >= 0 {
			base = base[:i]
		}
		return base
	}
	return ""
}

func archiveExtractionStdout(file string) string {
	if file == "-" {
		return ""
	}
	return file
}
