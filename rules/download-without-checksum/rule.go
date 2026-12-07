package downloadwithoutchecksum

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "download-without-checksum",
		Summary:        "a downloaded file is run or installed without a checksum or signature check",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(downloadWithoutChecksum)
}

// downloadWithoutChecksumFile is a file as the script names it.
type downloadWithoutChecksumFile struct {
	key  string   // what compares: quotes dropped, $a and ${a} both ${a}, no leading ./
	name string   // what the message shows: the path without its quotes
	vars []string // the variables the path reads
	// path: the word names a file, not a command looked up in the PATH:
	// it has a slash, or starts with an expansion ("$tmp").
	path bool
}

// downloadWithoutChecksumEvent is a step in the life of a downloaded file.
type downloadWithoutChecksumEvent struct {
	kind byte // 'd'ownload, 'c'heck (of every file), 'r'un, 'i'nstall, 'x': chmod +x
	file downloadWithoutChecksumFile
	pos  syntax.Pos
}

// downloadWithoutChecksum reports a file downloaded by curl or wget, then
// run (bash FILE, ./FILE, source FILE, python3 FILE) or installed (dpkg -i,
// rpm -i, pip install, install or mv into a bin directory) in the same
// function, with no checksum or signature check in between, in source
// order. HTTPS proves where the bytes come from, not that they are the
// ones expected: a compromised server or mirror runs its code here.
func downloadWithoutChecksum(in *check.Inspector) {
	if !in.On("download-without-checksum") {
		return
	}
	checks := downloadWithoutChecksumCheckingFunctions(in.Tree)
	var events []downloadWithoutChecksumEvent
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		st, ok := n.(*syntax.Stmt)
		if !ok {
			return true
		}
		if call, ok := st.Cmd.(*syntax.CallExpr); ok {
			events = append(events, downloadWithoutChecksumEvents(st, call, checks)...)
		}
		return true
	})
	sort.SliceStable(events, func(i, j int) bool { return events[i].pos.Offset() < events[j].pos.Offset() })
	decls := check.FuncDecls(in.Tree)
	assigned := downloadWithoutChecksumAssignments(in.Tree)
	pending := map[string]downloadWithoutChecksumEvent{}
	for _, e := range events {
		switch e.kind {
		case 'd':
			pending[e.file.key] = e
		case 'c':
			pending = map[string]downloadWithoutChecksumEvent{} // a check covers what came before
		default:
			d, ok := pending[e.file.key]
			if !ok || (e.kind == 'x' && !downloadWithoutChecksumBinPath(d.file.key, false)) ||
				downloadWithoutChecksumScope(decls, d.pos) != downloadWithoutChecksumScope(decls, e.pos) ||
				downloadWithoutChecksumExclusive(in.Tree, d.pos, e.pos) ||
				downloadWithoutChecksumReassigned(assigned, d.file.vars, d.pos, e.pos) {
				continue
			}
			delete(pending, e.file.key)
			if e.kind == 'r' {
				in.Add("download-without-checksum", e.pos, 1, fmt.Sprintf("%s is downloaded at line %d and run without a checksum or signature check: a tampered download runs with the script's rights; check it first, sha256sum -c", d.file.name, d.pos.Line()))
			} else {
				in.Add("download-without-checksum", e.pos, 1, fmt.Sprintf("%s is downloaded at line %d and installed without a checksum or signature check: a tampered download is installed and runs on the host; check it first, sha256sum -c", d.file.name, d.pos.Line()))
			}
		}
	}
}

// downloadWithoutChecksumEvents returns what a simple command does to a
// downloaded file: download it, check it, run it or install it.
func downloadWithoutChecksumEvents(st *syntax.Stmt, call *syntax.CallExpr, checks map[string]bool) []downloadWithoutChecksumEvent {
	words := downloadWithoutChecksumUnwrap(call.Args)
	if len(words) == 0 {
		return nil
	}
	pos := call.Pos()
	var out []downloadWithoutChecksumEvent
	add := func(kind byte, ws ...*syntax.Word) {
		for _, w := range ws {
			if f, ok := downloadWithoutChecksumFileOf(w); ok {
				out = append(out, downloadWithoutChecksumEvent{kind, f, pos})
			}
		}
	}
	name, isStatic := check.Static(words[0])
	name = path.Base(name)
	args := words[1:]
	if downloadWithoutChecksumIsCheck(name, isStatic, words[0], args, checks) {
		return []downloadWithoutChecksumEvent{{kind: 'c', pos: pos}}
	}
	// The file itself is the command: ./install.sh, "$tmp/tool".
	if f, ok := downloadWithoutChecksumFileOf(words[0]); ok && f.path {
		out = append(out, downloadWithoutChecksumEvent{'r', f, pos})
	}
	if !isStatic {
		return out
	}
	switch {
	case name == "curl" || name == "wget":
		for _, f := range downloadWithoutChecksumOutputs(name, args, st) {
			out = append(out, downloadWithoutChecksumEvent{'d', f, pos})
		}
	case name == "source" || name == ".":
		add('r', args[:min(len(args), 1)]...)
	case downloadWithoutChecksumPython.MatchString(name) && downloadWithoutChecksumPipModule(args) != nil:
		add('i', downloadWithoutChecksumPipInstall(downloadWithoutChecksumPipModule(args))...)
	case downloadWithoutChecksumInterpreterOf(name) != nil:
		script, stdin := downloadWithoutChecksumScript(*downloadWithoutChecksumInterpreterOf(name), args)
		add('r', script)
		if stdin {
			add('r', downloadWithoutChecksumRedirect(st, syntax.RdrIn, "0"))
		}
	default:
		ws, kind := downloadWithoutChecksumInstalled(name, args)
		add(kind, ws...)
	}
	return out
}

// downloadWithoutChecksumUnwrap returns the words of a command from the
// command itself, past sudo, env, exec and timeout.
func downloadWithoutChecksumUnwrap(args []*syntax.Word) []*syntax.Word {
	for len(args) > 0 {
		name, ok := check.Static(args[0])
		if !ok {
			return args
		}
		name = path.Base(name)
		switch {
		case check.Wrappers[name]:
			args = args[1:]
			for len(args) > 0 {
				arg, ok := check.Static(args[0])
				if !ok || !(strings.HasPrefix(arg, "-") || (name == "env" && strings.Contains(arg, "="))) {
					break
				}
				args = args[1:]
				if (name == "sudo" || name == "doas") && check.SudoValueOptions[arg] && len(args) > 0 {
					args = args[1:]
				}
			}
		case name == "timeout":
			args = args[1:]
			for len(args) > 0 {
				arg, ok := check.Static(args[0])
				if !ok || !strings.HasPrefix(arg, "-") {
					break
				}
				args = args[1:]
				if (arg == "-s" || arg == "-k") && len(args) > 0 {
					args = args[1:]
				}
			}
			if len(args) > 0 {
				args = args[1:] // the duration
			}
		default:
			return args
		}
	}
	return args
}

// downloadWithoutChecksumTools check a checksum or a signature, whatever
// their arguments.
var downloadWithoutChecksumTools = map[string]bool{
	"sha1sum": true, "sha224sum": true, "sha256sum": true, "sha384sum": true, "sha512sum": true,
	"sha3sum": true, "shasum": true, "b2sum": true, "b3sum": true, "md5sum": true, "cksum": true,
	"rhash": true, "sha1": true, "sha256": true, "sha512": true, "md5": true,
	"gpgv": true, "gpgv2": true, "cosign": true, "minisign": true, "signify": true, "signify-openbsd": true,
	"slsa-verifier": true, "debsig-verify": true, "in-toto-verify": true, "rekor-cli": true, "notation": true,
}

// downloadWithoutChecksumToolArgs check a signature or a digest with one
// of these arguments: gpg --verify, rpm -K, gh attestation verify.
var downloadWithoutChecksumToolArgs = map[string][]string{
	"gpg":        {"--verify", "--verify-files", "--decrypt", "-d"},
	"gpg2":       {"--verify", "--verify-files", "--decrypt", "-d"},
	"openssl":    {"dgst", "sha1", "sha224", "sha256", "sha384", "sha512", "sha3-256", "sha3-512", "md5", "verify", "-verify", "smime", "cms", "pkeyutl", "rsautl", "ts"},
	"rpm":        {"-K", "--checksig"},
	"rpmkeys":    {"-K", "--checksig"},
	"gh":         {"attestation", "verify-asset"},
	"ssh-keygen": {"-Y"},
	"dpkg-sig":   {"--verify"},
	"pkgutil":    {"--check-signature"},
	"codesign":   {"--verify", "-v"},
	"spctl":      {"--assess", "-a"},
}

// downloadWithoutChecksumCheckName is the name of a command from elsewhere
// (a library) that may check a file: verify_download, lib::checksum.
var downloadWithoutChecksumCheckName = regexp.MustCompile(`(?i)verif|valid|check|sum|sign|hash|digest|attest|integrity|trust|auth|secur|gpg|pgp|sha`)

// downloadWithoutChecksumInlineHash is a digest in a program given
// inline to an interpreter.
var downloadWithoutChecksumInlineHash = regexp.MustCompile(`hashlib|Digest::|createHash`)

// downloadWithoutChecksumIsCheck reports whether a command checks a
// checksum or a signature, or may: a function of the file that does, a
// command the file does not define named like one (verify_download), or
// a command chosen at run time named like one ("$GPG" --verify).
func downloadWithoutChecksumIsCheck(name string, isStatic bool, word *syntax.Word, args []*syntax.Word, checks map[string]bool) bool {
	toolArgs, known := downloadWithoutChecksumToolArgs[name]
	for _, w := range args {
		v, ok := check.Static(w)
		if !ok {
			continue
		}
		// A check run by another command (retry sha256sum -c, xargs
		// gpgv), an option that checks whatever the command, or a digest
		// computed by a program given inline (python3 -c 'import hashlib…').
		inline := downloadWithoutChecksumInterpreterOf(name) != nil && downloadWithoutChecksumInlineHash.MatchString(v)
		through := downloadWithoutChecksumTools[v] || v == "--verify" || inline
		rpmCluster := (name == "rpm" || name == "rpmkeys") && !strings.HasPrefix(v, "--") && strings.HasPrefix(v, "-") && strings.Contains(v, "K")
		if through || (isStatic && slices.Contains(toolArgs, v)) || rpmCluster {
			return true
		}
	}
	if checking, defined := checks[name]; isStatic && defined {
		return checking
	}
	if isStatic && downloadWithoutChecksumTools[name] {
		return true
	}
	if !isStatic {
		return downloadWithoutChecksumCheckName.MatchString(downloadWithoutChecksumPrint(word))
	}
	raw, _ := check.Static(word)
	return !known && name != "hash" && !strings.Contains(raw, "/") && downloadWithoutChecksumCheckName.MatchString(name)
}

// downloadWithoutChecksumCheckingFunctions returns the functions of the
// file, true for those that check a checksum or a signature, themselves or
// through another function.
func downloadWithoutChecksumCheckingFunctions(tree *syntax.File) map[string]bool {
	checks := map[string]bool{}
	var decls []*syntax.FuncDecl
	for _, fn := range check.FuncDecls(tree) {
		if fn.Name != nil {
			checks[fn.Name.Value] = false
			decls = append(decls, fn)
		}
	}
	for changed := true; changed; {
		changed = false
		for _, fn := range decls {
			if checks[fn.Name.Value] {
				continue
			}
			found := false
			syntax.Walk(fn.Body, func(n syntax.Node) bool {
				if call, ok := n.(*syntax.CallExpr); ok && !found {
					if words := downloadWithoutChecksumUnwrap(call.Args); len(words) > 0 {
						name, isStatic := check.Static(words[0])
						found = downloadWithoutChecksumIsCheck(path.Base(name), isStatic, words[0], words[1:], checks)
					}
				}
				return !found
			})
			if found {
				checks[fn.Name.Value] = true
				changed = true
			}
		}
	}
	return checks
}

// downloadWithoutChecksumSegment is a part of a word: literal text, or an
// expansion.
type downloadWithoutChecksumSegment struct {
	key, name string
	lit       bool
	variable  string // the variable an expansion reads
	special   bool   // $1, $@, $$: shift and set -- change them
}

// downloadWithoutChecksumSegments splits a word into its literal text and
// its expansions.
func downloadWithoutChecksumSegments(w *syntax.Word) []downloadWithoutChecksumSegment {
	var out []downloadWithoutChecksumSegment
	var part func(p syntax.WordPart, first bool)
	part = func(p syntax.WordPart, first bool) {
		switch p := p.(type) {
		case *syntax.Lit:
			s := downloadWithoutChecksumSegment{key: p.Value, name: p.Value, lit: true}
			if first && (p.Value == "~" || strings.HasPrefix(p.Value, "~/")) {
				s.key, s.variable = "${HOME}"+p.Value[1:], "HOME"
			}
			out = append(out, s)
		case *syntax.SglQuoted:
			out = append(out, downloadWithoutChecksumSegment{key: p.Value, name: p.Value, lit: true})
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				part(inner, false)
			}
		case *syntax.ParamExp:
			s := downloadWithoutChecksumSegment{name: downloadWithoutChecksumPrint(p)}
			s.key = s.name
			if p.Param == nil || !check.Identifier.MatchString(p.Param.Value) {
				s.special = true
			} else {
				s.variable = p.Param.Value
				if !p.Excl && !p.Length && !p.Width && p.Index == nil && p.Slice == nil && p.Repl == nil && p.Names == 0 && p.Exp == nil {
					s.key = "${" + p.Param.Value + "}"
				}
			}
			out = append(out, s)
		default:
			text := downloadWithoutChecksumPrint(p)
			out = append(out, downloadWithoutChecksumSegment{key: text, name: text})
		}
	}
	for i, p := range w.Parts {
		part(p, i == 0)
	}
	return out
}

func downloadWithoutChecksumPrint(n syntax.Node) string {
	var b strings.Builder
	syntax.NewPrinter().Print(&b, n)
	return b.String()
}

// downloadWithoutChecksumFileOf returns the file a word names. It is
// false for a word that changes with shift ($1), for standard output (-)
// and for devices (/dev/null).
func downloadWithoutChecksumFileOf(w *syntax.Word) (downloadWithoutChecksumFile, bool) {
	if w == nil {
		return downloadWithoutChecksumFile{}, false
	}
	return downloadWithoutChecksumJoin(downloadWithoutChecksumSegments(w))
}

func downloadWithoutChecksumJoin(segs []downloadWithoutChecksumSegment) (downloadWithoutChecksumFile, bool) {
	var key, name strings.Builder
	var f downloadWithoutChecksumFile
	for _, s := range segs {
		if s.special {
			return f, false
		}
		key.WriteString(s.key)
		name.WriteString(s.name)
		if s.variable != "" {
			f.vars = append(f.vars, s.variable)
		}
	}
	raw := key.String()
	f.path = strings.Contains(raw, "/") || (len(segs) > 0 && !segs[0].lit)
	for strings.Contains(raw, "//") {
		raw = strings.ReplaceAll(raw, "//", "/")
	}
	for strings.HasPrefix(raw, "./") {
		raw = raw[2:]
	}
	f.key, f.name = raw, name.String()
	if raw == "" || raw == "-" || raw == "." || strings.HasPrefix(raw, "/dev/") {
		return f, false
	}
	return f, true
}

// downloadWithoutChecksumText returns the file of a literal text: the
// value of -ofile.
func downloadWithoutChecksumText(s string) (downloadWithoutChecksumFile, bool) {
	return downloadWithoutChecksumJoin([]downloadWithoutChecksumSegment{{key: s, name: s, lit: true}})
}

// downloadWithoutChecksumBase returns the file curl -O or wget names
// after a URL: the end of its path. curl drops the query; wget keeps it.
func downloadWithoutChecksumBase(url *syntax.Word, dropQuery bool) (downloadWithoutChecksumFile, bool) {
	segs := downloadWithoutChecksumSegments(url)
	last, cut := -1, 0
	for i, s := range segs {
		if k := strings.LastIndexByte(s.key, '/'); s.lit && k >= 0 {
			last, cut = i, k
		}
	}
	if last < 0 {
		return downloadWithoutChecksumFile{}, false
	}
	tail := append([]downloadWithoutChecksumSegment{{key: segs[last].key[cut+1:], name: segs[last].key[cut+1:], lit: true}}, segs[last+1:]...)
	if dropQuery {
		for i, s := range tail {
			if k := strings.IndexAny(s.key, "?#"); s.lit && k >= 0 {
				tail = append(tail[:i:i], downloadWithoutChecksumSegment{key: s.key[:k], name: s.key[:k], lit: true})
				break
			}
		}
	}
	return downloadWithoutChecksumJoin(tail)
}

// downloadWithoutChecksumInDir returns a file in a directory: curl
// --output-dir, wget -P. It is false for a directory that changes with
// shift ($1).
func downloadWithoutChecksumInDir(dir *syntax.Word, f downloadWithoutChecksumFile) (downloadWithoutChecksumFile, bool) {
	if dir == nil || strings.HasPrefix(f.key, "/") {
		return f, true
	}
	d, ok := downloadWithoutChecksumFileOf(dir)
	if d.key == "." {
		return f, true
	}
	if !ok {
		return f, false
	}
	joined, ok := downloadWithoutChecksumJoin([]downloadWithoutChecksumSegment{
		{key: strings.TrimSuffix(d.key, "/") + "/" + f.key, name: strings.TrimSuffix(d.name, "/") + "/" + f.name, lit: true},
	})
	joined.vars = append(append([]string{}, d.vars...), f.vars...)
	return joined, ok
}

// downloadWithoutChecksumLocalURL matches a URL of this machine, where
// nothing crosses a network.
var downloadWithoutChecksumLocalURL = regexp.MustCompile(`^(file:|[a-zA-Z][a-zA-Z0-9+.-]*://(localhost|127\.[0-9.]+|\[::1\])([:/]|$))`)

// downloadWithoutChecksumCurlValues and downloadWithoutChecksumWgetValues
// are the options of curl and wget followed by a value.
var (
	downloadWithoutChecksumCurlShort  = "EKCbcdDFPHmoQreXUYytzTuAw"
	downloadWithoutChecksumCurlValues = check.SecurityhostSet(`--abstract-unix-socket --alt-svc --aws-sigv4 --cacert --capath --cert
		--cert-type --ciphers --config --connect-timeout --connect-to --continue-at --cookie --cookie-jar
		--create-file-mode --crlfile --curves --data --data-ascii --data-binary --data-raw --data-urlencode
		--delegation --dns-interface --dns-ipv4-addr --dns-ipv6-addr --dns-servers --doh-url --dump-header
		--egd-file --engine --etag-compare --etag-save --expect100-timeout --form --form-string --ftp-account
		--ftp-alternative-to-user --ftp-method --ftp-port --ftp-ssl-ccc-mode --happy-eyeballs-timeout-ms
		--header --hostpubmd5 --hostpubsha256 --hsts --interface --ipfs-gateway --json --keepalive-time --key
		--key-type --krb --libcurl --limit-rate --local-port --login-options --mail-auth --mail-from
		--mail-rcpt --max-filesize --max-redirs --max-time --netrc-file --noproxy --oauth2-bearer --output
		--output-dir --parallel-max --pass --pinnedpubkey --proto --proto-default --proto-redir --proxy
		--proxy-cacert --proxy-capath --proxy-cert --proxy-cert-type --proxy-ciphers --proxy-crlfile
		--proxy-header --proxy-key --proxy-key-type --proxy-pass --proxy-pinnedpubkey --proxy-service-name
		--proxy-tls13-ciphers --proxy-tlsauthtype --proxy-tlspassword --proxy-tlsuser --proxy-user --proxy1.0
		--pubkey --quote --random-file --range --rate --referer --request --request-target --resolve --retry
		--retry-delay --retry-max-time --sasl-authzid --service-name --socks4 --socks4a --socks5
		--socks5-gssapi-service --socks5-hostname --speed-limit --speed-time --stderr --telnet-option
		--tftp-blksize --time-cond --tls-max --tls13-ciphers --tlsauthtype --tlspassword --tlsuser --trace
		--trace-ascii --trace-config --unix-socket --upload-file --url --url-query --user --user-agent
		--variable --write-out`)
	downloadWithoutChecksumWgetShort  = "eoaiBtOTwQPUlARDIXn"
	downloadWithoutChecksumWgetValues = check.SecurityhostSet(`--execute --output-file --append-output --input-file --base
		--config --rejected-log --tries --retry-on-http-error --output-document --start-pos --progress
		--timeout --dns-timeout --connect-timeout --read-timeout --wait --waitretry --quota --bind-address
		--limit-rate --restrict-file-names --prefer-family --user --password --use-askpass --local-encoding
		--remote-encoding --directory-prefix --cut-dirs --http-user --http-password --default-page --header
		--compression --proxy-user --proxy-password --referer --load-cookies --save-cookies --post-data
		--post-file --method --body-data --body-file --secure-protocol --certificate --certificate-type
		--private-key --private-key-type --ca-certificate --ca-directory --crl-file --pinnedpubkey
		--random-file --ciphers --ftp-user --ftp-password --warc-file --warc-header --warc-max-size
		--warc-dedup --warc-tempdir --level --backups --accept --reject --accept-regex --reject-regex
		--regex-type --domains --exclude-domains --follow-tags --ignore-tags --include-directories
		--exclude-directories`)
	// downloadWithoutChecksumWgetNames make wget name its files otherwise
	// than after the URL: recursion, directories per host, the server's
	// name, a list of URLs in a file, or no file at all.
	downloadWithoutChecksumWgetNames = check.SecurityhostSet(`--recursive --mirror --page-requisites --force-directories
		--content-disposition --trust-server-names --spider --input-file -r -m -p -x -i`)
)

// downloadWithoutChecksumOption is an option of curl or wget, read from
// its arguments: its name (-o, --output), and its value when it takes one.
type downloadWithoutChecksumOption struct {
	name  string
	value *syntax.Word // the next argument
	text  string       // or the end of the argument: -ofile, --output-document=file
}

// downloadWithoutChecksumOptions splits the arguments of curl or wget into
// options, one per letter of -fsSLo, and operands: the URLs.
func downloadWithoutChecksumOptions(args []*syntax.Word, short string, long map[string]bool, equals bool) ([]downloadWithoutChecksumOption, []*syntax.Word) {
	var opts []downloadWithoutChecksumOption
	var urls []*syntax.Word
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		switch {
		case !ok || v == "-" || !strings.HasPrefix(v, "-"):
			urls = append(urls, args[i])
		case v == "--":
			return opts, append(urls, args[i+1:]...)
		case strings.HasPrefix(v, "--"):
			o := downloadWithoutChecksumOption{name: v}
			if k := strings.IndexByte(v, '='); equals && k >= 0 {
				o.name, o.text = v[:k], v[k+1:]
			} else if long[v] && i+1 < len(args) {
				i++
				o.value = args[i]
			}
			opts = append(opts, o)
		default:
			for j := 1; j < len(v); j++ {
				o := downloadWithoutChecksumOption{name: "-" + v[j:j+1]}
				if strings.IndexByte(short, v[j]) >= 0 {
					if j+1 < len(v) {
						o.text = v[j+1:]
					} else if i+1 < len(args) {
						i++
						o.value = args[i]
					}
					opts = append(opts, o)
					break
				}
				opts = append(opts, o)
			}
		}
	}
	return opts, urls
}

// downloadWithoutChecksumValue returns the file an option is given.
func downloadWithoutChecksumValue(o downloadWithoutChecksumOption) (downloadWithoutChecksumFile, bool) {
	if o.value != nil {
		return downloadWithoutChecksumFileOf(o.value)
	}
	return downloadWithoutChecksumText(o.text)
}

// downloadWithoutChecksumOutputs returns the files curl or wget writes:
// curl -o FILE, -O (named after the URL), > FILE; wget -O FILE, or by
// default the end of the URL.
func downloadWithoutChecksumOutputs(name string, args []*syntax.Word, st *syntax.Stmt) []downloadWithoutChecksumFile {
	var opts []downloadWithoutChecksumOption
	var urls []*syntax.Word
	if name == "curl" {
		opts, urls = downloadWithoutChecksumOptions(args, downloadWithoutChecksumCurlShort, downloadWithoutChecksumCurlValues, false)
	} else {
		opts, urls = downloadWithoutChecksumOptions(args, downloadWithoutChecksumWgetShort, downloadWithoutChecksumWgetValues, true)
	}
	for _, u := range urls {
		if downloadWithoutChecksumLocalURL.MatchString(check.Prefix(u)) {
			return nil
		}
	}
	var files []downloadWithoutChecksumFile
	stdout := false
	if name == "curl" {
		files, stdout = downloadWithoutChecksumCurl(opts, urls)
	} else {
		files, stdout = downloadWithoutChecksumWget(opts, urls)
	}
	if stdout {
		if f, ok := downloadWithoutChecksumFileOf(downloadWithoutChecksumRedirect(st, syntax.RdrOut, "1")); ok {
			files = append(files, f)
		}
	}
	return files
}

// downloadWithoutChecksumCurl returns the files curl writes, and whether
// it writes to standard output. Its -o and -O go to its URLs in order;
// a URL without one goes to standard output.
func downloadWithoutChecksumCurl(opts []downloadWithoutChecksumOption, urls []*syntax.Word) ([]downloadWithoutChecksumFile, bool) {
	type spec struct {
		file   downloadWithoutChecksumFile
		ok     bool
		remote bool
	}
	var specs []spec
	var dir *syntax.Word
	remoteAll := false
	for _, o := range opts {
		switch o.name {
		case "-o", "--output":
			f, ok := downloadWithoutChecksumValue(o)
			specs = append(specs, spec{file: f, ok: ok})
		case "-O", "--remote-name":
			specs = append(specs, spec{remote: true})
		case "--remote-name-all":
			remoteAll = true
		case "--output-dir":
			dir = o.value
		case "-J", "--remote-header-name", "-K", "--config", "-:", "--next":
			return nil, false // the server, a file or another set of options names the output
		}
	}
	var files []downloadWithoutChecksumFile
	stdout := false
	for i, u := range urls {
		var f downloadWithoutChecksumFile
		var ok bool
		switch {
		case i < len(specs) && specs[i].remote, i >= len(specs) && remoteAll:
			f, ok = downloadWithoutChecksumBase(u, true)
		case i < len(specs):
			f, ok = specs[i].file, specs[i].ok
			stdout = stdout || f.key == "-"
		default:
			stdout = true
		}
		if !ok {
			continue
		}
		if f, ok := downloadWithoutChecksumInDir(dir, f); ok {
			files = append(files, f)
		}
	}
	return files, stdout
}

// downloadWithoutChecksumWget returns the files wget writes, and whether
// it writes to standard output: -O FILE takes every URL, and -P does not
// apply to it; without -O, each URL goes to its own name, in -P.
func downloadWithoutChecksumWget(opts []downloadWithoutChecksumOption, urls []*syntax.Word) ([]downloadWithoutChecksumFile, bool) {
	var dir *syntax.Word
	for _, o := range opts {
		switch {
		case o.name == "-O" || o.name == "--output-document":
			f, ok := downloadWithoutChecksumValue(o)
			if f.key == "-" {
				return nil, true
			}
			if !ok {
				return nil, false
			}
			return []downloadWithoutChecksumFile{f}, false
		case downloadWithoutChecksumWgetNames[o.name]:
			return nil, false
		case o.name == "-P" || o.name == "--directory-prefix":
			dir = o.value
			if o.value == nil {
				dir = &syntax.Word{Parts: []syntax.WordPart{&syntax.Lit{Value: o.text}}}
			}
		}
	}
	var files []downloadWithoutChecksumFile
	for _, u := range urls {
		if f, ok := downloadWithoutChecksumBase(u, false); ok {
			if f, ok := downloadWithoutChecksumInDir(dir, f); ok {
				files = append(files, f)
			}
		}
	}
	return files, false
}

// downloadWithoutChecksumRedirect returns the file a statement redirects
// one of its descriptors to (>) or from (<).
func downloadWithoutChecksumRedirect(st *syntax.Stmt, op syntax.RedirOperator, fd string) *syntax.Word {
	var out *syntax.Word
	for _, r := range st.Redirs {
		same := r.Op == op || (op == syntax.RdrOut && r.Op == syntax.ClbOut)
		if same && (r.N == nil || r.N.Value == fd) {
			out = r.Word
		}
	}
	return out
}

// downloadWithoutChecksumInterpreter is how an interpreter reads the
// program to run in its arguments: bash -euo pipefail FILE.
type downloadWithoutChecksumInterpreter struct {
	value string // short options followed by a value: bash -o pipefail
	stop  string // short options after which no file runs: code given inline (-c, -e), a syntax check (-n)
	stdin string // short options that read the program on standard input: bash -s
	file  string // short options followed by the file to run: php -f
	plus  bool   // +o and +x are options too
	long  map[string]bool
}

var (
	downloadWithoutChecksumShell = downloadWithoutChecksumInterpreter{value: "oO", stop: "cnD", stdin: "s", plus: true, long: check.SecurityhostSet("--rcfile --init-file")}
	// downloadWithoutChecksumInterpreters are python, perl, ruby, node and
	// php.
	downloadWithoutChecksumInterpreters = []downloadWithoutChecksumInterpreter{
		{value: "WX", stop: "cmhV", long: check.SecurityhostSet("--check-hash-based-pycs")},
		{value: "I", stop: "eEcvh"},
		{value: "IrC", stop: "ech"},
		{value: "r", stop: "ecph", long: check.SecurityhostSet("--require --import --loader --experimental-loader")},
		{value: "cdzt", stop: "rlhviswaBRES", file: "fF"},
	}
	downloadWithoutChecksumPython = regexp.MustCompile(`^(python|pypy)[0-9.]*$`)
	downloadWithoutChecksumPip    = regexp.MustCompile(`^pip[0-9.]*$`)
	// downloadWithoutChecksumStopLong are long options after which no
	// file runs.
	downloadWithoutChecksumStopLong = check.SecurityhostSet("--help --version --eval --print --check --dump-strings --dump-po-strings")
)

// downloadWithoutChecksumInterpreterOf returns how an interpreter reads
// its arguments, or nil for another command.
func downloadWithoutChecksumInterpreterOf(name string) *downloadWithoutChecksumInterpreter {
	switch {
	case check.Shells[name]:
		return &downloadWithoutChecksumShell
	case downloadWithoutChecksumPython.MatchString(name):
		return &downloadWithoutChecksumInterpreters[0]
	case name == "perl":
		return &downloadWithoutChecksumInterpreters[1]
	case name == "ruby":
		return &downloadWithoutChecksumInterpreters[2]
	case name == "node" || name == "nodejs":
		return &downloadWithoutChecksumInterpreters[3]
	case name == "php":
		return &downloadWithoutChecksumInterpreters[4]
	}
	return nil
}

// downloadWithoutChecksumScript returns the file an interpreter runs, and
// whether it runs its standard input instead.
func downloadWithoutChecksumScript(spec downloadWithoutChecksumInterpreter, args []*syntax.Word) (*syntax.Word, bool) {
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		switch {
		case !ok:
			return args[i], false
		case v == "-":
			return nil, true
		case v == "--":
			if i+1 < len(args) {
				return args[i+1], false
			}
			return nil, true
		case strings.HasPrefix(v, "--"):
			name, _, _ := strings.Cut(v, "=")
			if downloadWithoutChecksumStopLong[name] {
				return nil, false
			}
			if spec.long[v] {
				i++
			}
		case len(v) > 1 && (v[0] == '-' || (spec.plus && v[0] == '+')):
			for j := 1; j < len(v); j++ {
				c := v[j]
				switch {
				case strings.IndexByte(spec.stop, c) >= 0:
					return nil, false
				case strings.IndexByte(spec.stdin, c) >= 0:
					return nil, true
				case strings.IndexByte(spec.file, c) >= 0:
					if j+1 < len(v) {
						return &syntax.Word{Parts: []syntax.WordPart{&syntax.Lit{Value: v[j+1:]}}}, false
					}
					if i+1 < len(args) {
						return args[i+1], false
					}
					return nil, false
				case strings.IndexByte(spec.value, c) >= 0:
					if j == len(v)-1 {
						i++
					}
					j = len(v)
				}
			}
		default:
			return args[i], false
		}
	}
	return nil, true
}

// downloadWithoutChecksumPipModule returns the arguments of pip in
// python3 -m pip …, or nil.
func downloadWithoutChecksumPipModule(args []*syntax.Word) []*syntax.Word {
	for i, w := range args {
		v, _ := check.Static(w)
		switch {
		case v == "-mpip":
			return args[i+1:]
		case v == "-m" && i+1 < len(args):
			if m, _ := check.Static(args[i+1]); m == "pip" || m == "pip3" {
				return args[i+2:]
			}
			return nil
		case !strings.HasPrefix(v, "-"):
			return nil
		}
	}
	return nil
}

// downloadWithoutChecksumPipValues are the options of pip followed by a
// value: a requirements file is not the package.
var downloadWithoutChecksumPipValues = check.SecurityhostSet(`-r --requirement -c --constraint -e --editable -t --target
	-i --index-url --extra-index-url -f --find-links --prefix --root --src --upgrade-strategy --platform
	--python-version --implementation --abi --progress-bar --report --global-option --config-settings -C
	--no-binary --only-binary --log --proxy --retries --timeout --exists-action --trusted-host --cert
	--client-cert --cache-dir`)

// downloadWithoutChecksumPipInstall returns the packages pip install
// installs.
func downloadWithoutChecksumPipInstall(args []*syntax.Word) []*syntax.Word {
	var out []*syntax.Word
	install := false
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		switch {
		case ok && downloadWithoutChecksumPipValues[v]:
			i++
		case ok && strings.HasPrefix(v, "-"):
		case !install:
			if v != "install" {
				return nil
			}
			install = true
		default:
			out = append(out, args[i])
		}
	}
	return out
}

// downloadWithoutChecksumOperands returns the arguments that are not
// options, past the given subcommand when there is one (apt-get install).
func downloadWithoutChecksumOperands(args []*syntax.Word, values map[string]bool, subcommands ...string) []*syntax.Word {
	var out []*syntax.Word
	found := len(subcommands) == 0
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		switch {
		case ok && values[v]:
			i++
		case ok && strings.HasPrefix(v, "-") && v != "-":
		case !found:
			for _, s := range subcommands {
				found = found || v == s
			}
			if !found {
				return nil
			}
		default:
			out = append(out, args[i])
		}
	}
	return out
}

// downloadWithoutChecksumInstallValues are the options of package
// managers followed by a value.
var downloadWithoutChecksumInstallValues = map[string]map[string]bool{
	"dpkg":    check.SecurityhostSet("--admindir --root --instdir"),
	"gdebi":   check.SecurityhostSet("--option --root"),
	"apt":     check.SecurityhostSet("-o --option -c --config-file -t --target-release -a --host-architecture"),
	"apt-get": check.SecurityhostSet("-o --option -c --config-file -t --target-release -a --host-architecture"),
	"rpm":     check.SecurityhostSet("--root --dbpath --prefix --relocate --excludepath"),
	"yum":     check.SecurityhostSet("-c --config -d --debuglevel -e --errorlevel -x --exclude -R --randomwait --installroot --releasever"),
}

// downloadWithoutChecksumInstalled returns the files a command installs
// (dpkg -i, rpm -U, yum install, pip install, install or mv into a bin
// directory), or makes executable ('x': chmod +x).
func downloadWithoutChecksumInstalled(name string, args []*syntax.Word) ([]*syntax.Word, byte) {
	switch {
	case name == "dpkg":
		for _, w := range args {
			if v, _ := check.Static(w); v == "-i" || v == "--install" || v == "--unpack" {
				return downloadWithoutChecksumOperands(args, downloadWithoutChecksumInstallValues[name]), 'i'
			}
		}
	case name == "gdebi":
		return downloadWithoutChecksumOperands(args, downloadWithoutChecksumInstallValues[name]), 'i'
	case name == "apt" || name == "apt-get":
		// A file is a path, ./tool.deb: a bare word is a package name.
		var out []*syntax.Word
		for _, w := range downloadWithoutChecksumOperands(args, downloadWithoutChecksumInstallValues[name], "install", "reinstall") {
			if f, ok := downloadWithoutChecksumFileOf(w); ok && f.path {
				out = append(out, w)
			}
		}
		return out, 'i'
	case name == "rpm":
		for _, w := range args {
			v, _ := check.Static(w)
			cluster := strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "--") && strings.ContainsAny(v, "iUF") && !strings.ContainsAny(v, "qeVK")
			if cluster || v == "--install" || v == "--upgrade" || v == "--freshen" || v == "--reinstall" {
				return downloadWithoutChecksumOperands(args, downloadWithoutChecksumInstallValues[name]), 'i'
			}
		}
	case name == "yum" || name == "dnf" || name == "microdnf" || name == "tdnf":
		return downloadWithoutChecksumOperands(args, downloadWithoutChecksumInstallValues["yum"], "install", "localinstall", "reinstall", "upgrade", "update", "in"), 'i'
	case downloadWithoutChecksumPip.MatchString(name):
		return downloadWithoutChecksumPipInstall(args), 'i'
	case name == "install" || name == "mv" || name == "cp":
		return downloadWithoutChecksumCopied(name, args), 'i'
	case name == "chmod":
		return downloadWithoutChecksumChmod(args), 'x'
	}
	return nil, 0
}

// downloadWithoutChecksumCopied returns the files install, mv or cp puts
// into a bin directory, or that install makes executable (-m 755).
func downloadWithoutChecksumCopied(name string, args []*syntax.Word) []*syntax.Word {
	var dest *syntax.Word
	var ops []*syntax.Word
	mode, dirs := "", false
	value := func(i *int, text string) *syntax.Word {
		if text != "" {
			return &syntax.Word{Parts: []syntax.WordPart{&syntax.Lit{Value: text}}}
		}
		if *i+1 < len(args) {
			*i++
			return args[*i]
		}
		return nil
	}
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		if !ok || !strings.HasPrefix(v, "-") || v == "-" {
			ops = append(ops, args[i])
			continue
		}
		if v == "--" {
			ops = append(ops, args[i+1:]...)
			break
		}
		if strings.HasPrefix(v, "--") {
			opt, text, _ := strings.Cut(v, "=")
			switch opt {
			case "--target-directory":
				dest = value(&i, text)
			case "--mode":
				if w := value(&i, text); w != nil {
					mode, _ = check.Static(w)
				}
			case "--owner", "--group", "--suffix":
				if text == "" {
					value(&i, "")
				}
			case "--directory":
				dirs = true
			}
			continue
		}
		for j := 1; j < len(v); j++ {
			c := v[j]
			if c == 'd' && name == "install" {
				dirs = true
			}
			if strings.IndexByte("tS", c) < 0 && (name != "install" || strings.IndexByte("mog", c) < 0) {
				continue
			}
			w := value(&i, v[j+1:])
			if c == 't' {
				dest = w
			}
			if c == 'm' && w != nil {
				mode, _ = check.Static(w)
			}
			break
		}
	}
	if dirs {
		return nil
	}
	if dest == nil {
		if len(ops) < 2 {
			return nil
		}
		dest, ops = ops[len(ops)-1], ops[:len(ops)-1]
	}
	d, ok := downloadWithoutChecksumFileOf(dest)
	if (ok && downloadWithoutChecksumBinPath(d.key, true)) || (name == "install" && downloadWithoutChecksumExecutable(mode)) {
		return ops
	}
	return nil
}

// downloadWithoutChecksumMode matches a mode of chmod: 755, u+x,go-w.
var downloadWithoutChecksumMode = regexp.MustCompile(`^([0-7]{1,4}|[ugoa]*[-+=][rwxXst]*([-+=][rwxXst]*)*(,[ugoa]*[-+=][rwxXst]*([-+=][rwxXst]*)*)*)$`)

// downloadWithoutChecksumExecutable reports whether a mode makes a file
// executable: 755, +x, u=rwx.
func downloadWithoutChecksumExecutable(mode string) bool {
	if !downloadWithoutChecksumMode.MatchString(mode) {
		return false
	}
	if mode[0] >= '0' && mode[0] <= '7' {
		for _, c := range mode[max(0, len(mode)-3):] {
			if (c-'0')&1 == 1 {
				return true
			}
		}
		return false
	}
	for _, clause := range strings.Split(mode, ",") {
		if i := strings.IndexAny(clause, "+="); i >= 0 && strings.ContainsAny(clause[i:], "xX") {
			return true
		}
	}
	return false
}

// downloadWithoutChecksumChmod returns the files chmod makes executable.
func downloadWithoutChecksumChmod(args []*syntax.Word) []*syntax.Word {
	for i, w := range args {
		v, ok := check.Static(w)
		switch {
		case ok && downloadWithoutChecksumMode.MatchString(v):
			if downloadWithoutChecksumExecutable(v) {
				return args[i+1:]
			}
			return nil
		case !ok || !strings.HasPrefix(v, "-"):
			return nil
		}
	}
	return nil
}

// downloadWithoutChecksumBinVariable is a variable that names a bin
// directory: $BIN_DIR, ${bindir}, $INSTALL_BIN.
var downloadWithoutChecksumBinVariable = regexp.MustCompile(`(?i)^\$\{([a-z0-9_]*_)?s?bin(_?(dir|path))?\}$`)

// downloadWithoutChecksumBinPath reports whether a path is in a bin
// directory, or is one when withLast: /usr/local/bin/tool, ~/.local/bin,
// "$PREFIX/bin", "$BIN_DIR/tool".
func downloadWithoutChecksumBinPath(key string, withLast bool) bool {
	parts := strings.Split(strings.TrimSuffix(key, "/"), "/")
	if !withLast {
		parts = parts[:len(parts)-1]
	}
	for _, p := range parts {
		if p == "bin" || p == "sbin" || downloadWithoutChecksumBinVariable.MatchString(p) {
			return true
		}
	}
	return false
}

// downloadWithoutChecksumScope returns the innermost function that holds
// a position, or nil at the top level.
func downloadWithoutChecksumScope(decls []*syntax.FuncDecl, pos syntax.Pos) *syntax.FuncDecl {
	var found *syntax.FuncDecl
	for _, fn := range decls {
		if fn.Pos().Offset() <= pos.Offset() && pos.Offset() < fn.End().Offset() &&
			(found == nil || fn.Pos().Offset() > found.Pos().Offset()) {
			found = fn
		}
	}
	return found
}

// downloadWithoutChecksumExclusive reports whether two positions are in
// branches of an if or a case that never both run.
func downloadWithoutChecksumExclusive(tree *syntax.File, a, b syntax.Pos) bool {
	x, y := a.Offset(), b.Offset()
	found := false
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			if c.Else != nil && c.ThenPos.IsValid() {
				then, els, end := c.ThenPos.Offset(), c.Else.Pos().Offset(), c.End().Offset()
				inThen := func(o uint) bool { return then <= o && o < els }
				inElse := func(o uint) bool { return els <= o && o < end }
				found = found || (inThen(x) && inElse(y)) || (inThen(y) && inElse(x))
			}
		case *syntax.CaseClause:
			ix, iy := -1, -1
			for i, item := range c.Items {
				if item.Pos().Offset() <= x && x < item.End().Offset() {
					ix = i
				}
				if item.Pos().Offset() <= y && y < item.End().Offset() {
					iy = i
				}
			}
			found = found || (ix >= 0 && iy >= 0 && ix != iy)
		}
		return !found
	})
	return found
}

// downloadWithoutChecksumAssignments returns where each variable is
// assigned: name=…, local name=…, for name in, read name.
func downloadWithoutChecksumAssignments(tree *syntax.File) map[string][]uint {
	out := map[string][]uint{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Assign:
			if c.Name != nil {
				out[c.Name.Value] = append(out[c.Name.Value], c.Pos().Offset())
			}
		case *syntax.WordIter:
			out[c.Name.Value] = append(out[c.Name.Value], c.Pos().Offset())
		case *syntax.CallExpr:
			if name, args := check.Command(c); name == "read" {
				for _, w := range args {
					if v, ok := check.Static(w); ok && check.Identifier.MatchString(v) {
						out[v] = append(out[v], c.Pos().Offset())
					}
				}
			}
		}
		return true
	})
	return out
}

// downloadWithoutChecksumReassigned reports whether one of the variables
// of a path is assigned between the download and the use: the path then
// names another file.
func downloadWithoutChecksumReassigned(assigned map[string][]uint, vars []string, from, to syntax.Pos) bool {
	for _, v := range vars {
		for _, at := range assigned[v] {
			if from.Offset() < at && at < to.Offset() {
				return true
			}
		}
	}
	return false
}
