package check

import (
	"fmt"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// Shells read the code to run on their standard input.
var Shells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true, "mksh": true, "ash": true}

// interpreters read a program on their standard input when given no file.
var interpreters = map[string]bool{"python": true, "python3": true, "perl": true, "ruby": true, "node": true, "php": true}

// downloaders fetch a URL.
var downloaders = map[string]bool{"curl": true, "wget": true, "fetch": true}

// dynamicCode reports eval, and sh -c, bash -c…, given a string built at
// run time: whatever the variables hold, quotes and semicolons included,
// runs as code.
func (in *Inspector) dynamicCode() {
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := Command(c)
		switch {
		case name == "eval":
			for _, w := range args {
				if _, ok := Static(w); !ok {
					in.Add("dynamic-code", c.Pos(), 1, "eval runs a string built at run time as code: run the command itself, with its arguments in an array")
					break
				}
			}
		case Shells[name]:
			if code := dashC(args); code != nil {
				if _, ok := Static(code); !ok {
					in.Add("dynamic-code", c.Pos(), 1, name+" -c runs a string built at run time as code: pass the values as arguments ("+name+" -c '…$1…' _ \"$value\")")
				}
			}
		}
		return true
	})
}

// dashC returns the code a shell runs with -c, or nil.
func dashC(args []*syntax.Word) *syntax.Word {
	for i, w := range args {
		v, ok := Static(w)
		if !ok || !strings.HasPrefix(v, "-") || v == "-" || v == "--" {
			return nil
		}
		if !strings.HasPrefix(v, "--") && strings.Contains(v, "c") && i+1 < len(args) {
			return args[i+1]
		}
	}
	return nil
}

// remoteCode reports code downloaded and run in one go, never read nor
// checked: curl … | bash, wget -O- … | sudo sh, bash <(curl …),
// source <(curl …), eval "$(curl …)", sh -c "$(wget -O- …)".
func (in *Inspector) remoteCode() {
	inPipe := map[*syntax.BinaryCmd]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.BinaryCmd:
			if (c.Op != syntax.Pipe && c.Op != syntax.PipeAll) || inPipe[c] {
				return true
			}
			stages := Pipeline(c, inPipe)
			last := stages[len(stages)-1]
			if !runsStdin(last) {
				return true
			}
			for _, s := range stages[:len(stages)-1] {
				if downloads(s) {
					in.Add("remote-code", c.Pos(), 1, "downloaded code runs unread: download it to a file, check its checksum or signature, then run it")
					break
				}
			}
		case *syntax.Stmt:
			call, ok := c.Cmd.(*syntax.CallExpr)
			if !ok {
				return true
			}
			name, args := Command(call)
			if !Shells[name] && !interpreters[name] && name != "source" && name != "." && name != "eval" {
				return true
			}
			words := args
			for _, r := range c.Redirs {
				if r.Op == syntax.RdrIn {
					words = append(words, r.Word)
				}
			}
			for _, w := range words {
				if fetchesInSubst(w) {
					in.Add("remote-code", c.Pos(), 1, "downloaded code runs unread: download it to a file, check its checksum or signature, then run it")
					break
				}
			}
		}
		return true
	})
}

// Pipeline returns the stages of a Pipeline, and marks its inner pipes.
func Pipeline(c *syntax.BinaryCmd, inner map[*syntax.BinaryCmd]bool) []*syntax.Stmt {
	var out []*syntax.Stmt
	var visit func(s *syntax.Stmt)
	visit = func(s *syntax.Stmt) {
		if b, ok := s.Cmd.(*syntax.BinaryCmd); ok && (b.Op == syntax.Pipe || b.Op == syntax.PipeAll) {
			inner[b] = true
			visit(b.X)
			visit(b.Y)
			return
		}
		out = append(out, s)
	}
	visit(c.X)
	visit(c.Y)
	return out
}

// runsStdin reports whether a command runs the code it reads on its
// standard input: a shell without -c, an interpreter without a file.
func runsStdin(s *syntax.Stmt) bool {
	call, ok := s.Cmd.(*syntax.CallExpr)
	if !ok {
		return false
	}
	name, args := Command(call)
	switch {
	case Shells[name]:
		return dashC(args) == nil
	case interpreters[name]:
		for _, w := range args {
			if v, _ := Static(w); v != "-" {
				return false
			}
		}
		return true
	}
	return false
}

func downloads(s *syntax.Stmt) bool {
	call, ok := s.Cmd.(*syntax.CallExpr)
	if !ok {
		return false
	}
	name, _ := Command(call)
	return downloaders[name]
}

// fetchesInSubst reports whether a word holds a $( … ) or <( … ) that
// downloads.
func fetchesInSubst(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		var stmts []*syntax.Stmt
		switch c := n.(type) {
		case *syntax.CmdSubst:
			stmts = c.Stmts
		case *syntax.ProcSubst:
			stmts = c.Stmts
		default:
			return !found
		}
		for _, s := range stmts {
			syntax.Walk(s, func(n syntax.Node) bool {
				if st, ok := n.(*syntax.Stmt); ok && downloads(st) {
					found = true
				}
				return !found
			})
		}
		return false
	})
	return found
}

// publicDirs are writable by every user.
var publicDirs = []string{"/tmp/", "/var/tmp/", "/dev/shm/"}

// hardcodedTmp reports fixed paths in /tmp, /var/tmp and /dev/shm. Any
// user can create the file first: a link to a file of yours, which the
// script then overwrites, or a file of theirs, which it then reads. Two
// runs at once also share it. mktemp's templates are not reported, nor
// defaults of expansions (${TMPDIR:-/tmp}), nor heredoc bodies, which are
// text.
func (in *Inspector) hardcodedTmp() {
	check := func(w *syntax.Word) {
		if w == nil {
			return
		}
		p := Prefix(w)
		for _, dir := range publicDirs {
			if strings.HasPrefix(p, dir) && len(p) > len(dir) {
				in.Add("hardcoded-tmp", w.Pos(), 1, fmt.Sprintf("%s is a fixed path in %s, where any user can create it first: make it with mktemp", firstField(p), strings.TrimSuffix(dir, "/")))
				return
			}
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Redirect:
			if c.Hdoc == nil {
				check(c.Word)
			}
			return false
		case *syntax.ParamExp:
			return false
		case *syntax.CallExpr:
			if name, _ := Command(c); name == "mktemp" {
				for _, a := range c.Assigns {
					check(a.Value)
				}
				return false
			}
		case *syntax.Word:
			check(c)
		}
		return true
	})
}

func firstField(s string) string {
	if i := strings.IndexAny(s, " \t\n"); i >= 0 {
		return s[:i]
	}
	return s
}

// secretName matches the variables that hold a secret: DB_PASSWORD,
// GITHUB_TOKEN, api_key… but not TOKEN_FILE or PASSWORD_URL, nor passwd,
// which is /etc/passwd far more often than a password.
var secretName = regexp.MustCompile(`(?i)(^|_)(password|passphrase|secret|token|api_?key|access_?key|secret_?key|private_?key|client_?secret|credentials?)$`)

// secretOption matches an option given a secret: --password=…, --token=….
var secretOption = regexp.MustCompile(`(?i)^--?(password|passwd|passphrase|secret|token|api-?key|access-?key|secret-?key|client-?secret)=(.+)$`)

// secretValues match the formats of well-known credentials.
var secretValues = []struct {
	name string
	re   *regexp.Regexp
}{
	{"an AWS access key", regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{"a GitHub token", regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{22,})\b`)},
	{"a GitLab token", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`)},
	{"a Slack token", regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`)},
	{"a Google API key", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}`)},
	{"a Stripe key", regexp.MustCompile(`\b[sr]k_live_[0-9A-Za-z]{20,}`)},
	{"an Anthropic API key", regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}`)},
	{"a private key", regexp.MustCompile(`-----BEGIN ([A-Z]+ )*PRIVATE KEY-----`)},
	{"a password in a URL", regexp.MustCompile(`\b[a-z][a-z0-9+.-]*://[^/\s:@$]+:[^/\s@$]+@`)},
}

// hardcodedSecrets reports secrets written in the code: assigned to a
// variable named like one (PASSWORD=hunter2), given to an option
// (--token=abc), or with the format of a known credential anywhere, heredoc
// bodies included. A value with an expansion (TOKEN="$(vault read …)",
// PASSWORD=${PASSWORD:-}) comes from elsewhere and is not reported. One
// finding per line.
func (in *Inspector) hardcodedSecrets() {
	lines := map[int]bool{}
	report := func(pos syntax.Pos, msg string) {
		if !lines[int(pos.Line())] {
			lines[int(pos.Line())] = true
			in.Add("hardcoded-secret", pos, 1, msg)
		}
	}
	scan := func(pos syntax.Pos, text string) {
		for _, sv := range secretValues {
			if sv.re.MatchString(text) {
				report(pos, fmt.Sprintf("%s is written in the code: read it from the environment or a secret store", sv.name))
				return
			}
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Assign:
			if c.Name == nil || !secretName.MatchString(c.Name.Value) {
				return true
			}
			if v, ok := Static(c.Value); ok && v != "" {
				report(c.Pos(), fmt.Sprintf("%s holds a secret written in the code: read it from the environment or a secret store", c.Name.Value))
			}
		case *syntax.CallExpr:
			for _, w := range c.Args {
				v, ok := Static(w)
				if m := secretOption.FindStringSubmatch(v); ok && m != nil {
					report(w.Pos(), fmt.Sprintf("--%s is given a secret written in the code: read it from the environment or a secret store", strings.ToLower(m[1])))
				}
			}
		case *syntax.Lit:
			scan(c.Pos(), c.Value)
		case *syntax.SglQuoted:
			scan(c.Pos(), c.Value)
		}
		return true
	})
	for _, c := range allComments(in.Tree) {
		scan(c.Hash, c.Text)
	}
}
