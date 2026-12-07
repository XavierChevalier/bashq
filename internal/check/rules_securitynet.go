package check

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	RegisterFileCheck(securitynetTLS)
	RegisterFileCheck(securitynetHostKey)
	RegisterFileCheck(securitynetClearText)
	RegisterFileCheck(securitynetRemoteCode)
	RegisterFileCheck(securitynetArgvSecret)
	RegisterFileCheck(securitynetEchoed)
	RegisterFileCheck(securitynetReadVisible)
	RegisterFileCheck(securitynetXtrace)
	RegisterFileCheck(securitynetWeakHash)
	RegisterFileCheck(securitynetWeakCipher)
	RegisterFileCheck(securitynetInsecureRandom)
}

// securitynetRandomName matches the variables that must be unguessable.
var securitynetRandomName = regexp.MustCompile(`(?i)(^|_)(pass(word|wd|phrase)?|secret|token|key|salt|nonce|otp|pin|session(_?id)?|cookie)$`)

// securitynetUsesRandom reports whether a word expands $RANDOM.
func securitynetUsesRandom(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ParamExp:
			found = found || (c.Param != nil && c.Param.Value == "RANDOM")
		case *syntax.ArithmExp:
			// $(( RANDOM % 10 )): a bare name.
			syntax.Walk(c.X, func(n syntax.Node) bool {
				if aw, ok := n.(*syntax.Word); ok && aw.Lit() == "RANDOM" {
					found = true
				}
				return !found
			})
		}
		return !found
	})
	return found
}

// securitynetHashers turn their input into a digest that looks random.
var securitynetHashers = map[string]bool{"md5sum": true, "sha1sum": true, "sha256sum": true, "sha512sum": true, "shasum": true, "md5": true, "base64": true, "openssl": true, "xxd": true}

// securitynetInsecureRandom reports insecure-random: $RANDOM, 15 bits from
// a generator seeded with the PID and the time, making something that must
// be unguessable.
func securitynetInsecureRandom(in *Inspector) {
	if !in.On("insecure-random") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil && a.Value != nil &&
			securitynetRandomName.MatchString(a.Name.Value) && securitynetUsesRandom(a.Value) {
			in.Add("insecure-random", a.Pos(), 1, fmt.Sprintf("$RANDOM makes %s: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32)", a.Name.Value))
		}
		return true
	})
	// Temporary files named with $RANDOM.
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if r, ok := n.(*syntax.Redirect); ok && r.Hdoc != nil {
			return false
		}
		if w, ok := n.(*syntax.Word); ok && securitynetUsesRandom(w) {
			p := Prefix(w)
			for _, dir := range publicDirs {
				if strings.HasPrefix(p, dir) {
					in.Add("insecure-random", w.Pos(), 1, "$RANDOM names a temporary file another user can guess and create first: make it with mktemp")
					return false
				}
			}
		}
		return true
	})
	// $RANDOM hashed into something that looks random: echo $RANDOM | md5sum.
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		b, ok := n.(*syntax.BinaryCmd)
		if !ok || (b.Op != syntax.Pipe && b.Op != syntax.PipeAll) {
			return true
		}
		stages := pipeline(b, map[*syntax.BinaryCmd]bool{})
		random := false
		for _, s := range stages {
			if c, ok := s.Cmd.(*syntax.CallExpr); ok {
				name, args := Command(c)
				if random && securitynetHashers[name] {
					in.Add("insecure-random", b.Pos(), 1, "hashing $RANDOM does not make it less guessable: 32768 values; read /dev/urandom (openssl rand -hex 32)")
					return false
				}
				for _, w := range args {
					random = random || securitynetUsesRandom(w)
				}
			}
		}
		return false
	})
}

// securitynetBrokenCipher matches the names of broken ciphers, and of the
// ECB mode, which encrypts equal blocks the same way.
var securitynetBrokenCipher = regexp.MustCompile(`^-?(des|des3|des-.*|desx.*|rc2.*|rc4.*|bf|bf-.*|blowfish|cast.*|seed.*|idea.*|.*-ecb)$`)

// securitynetCipherOption matches the options of openssl enc that name a
// cipher, broken or not (-aes-256-cbc, -camellia-128-cbc, -chacha20).
var securitynetCipherOption = regexp.MustCompile(`^-(aes|camellia|aria|chacha20|sm4)`)

// securitynetWeakCipher reports weak-cipher: openssl with a broken cipher.
func securitynetWeakCipher(in *Inspector) {
	if !in.On("weak-cipher") {
		return
	}
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if name != "openssl" {
			return
		}
		for _, w := range args {
			v, _ := Static(w)
			if securitynetBrokenCipher.MatchString(strings.ToLower(v)) {
				in.Add("weak-cipher", w.Pos(), 1, fmt.Sprintf("%s is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg", strings.TrimPrefix(v, "-")))
				return
			}
		}
		// openssl enc with a password and the legacy key derivation.
		if len(args) == 0 {
			return
		}
		if sub, _ := Static(args[0]); sub != "enc" {
			return
		}
		if securitynetHasWord(args, "-pbkdf2") || securitynetHasWord(args, "-iter") || securitynetHasWord(args, "-K") {
			return
		}
		cipher := false // enc -base64 alone only encodes
		for _, w := range args {
			v, _ := Static(w)
			cipher = cipher || securitynetCipherOption.MatchString(v)
		}
		if !cipher {
			return
		}
		in.Add("weak-cipher", c.Pos(), 1, "openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000")
	})
}

// securitynetWeakHash reports weak-hash: md5 and sha1, which an attacker
// can make collide, computing or checking a digest.
func securitynetWeakHash(in *Inspector) {
	if !in.On("weak-hash") {
		return
	}
	// Only integrity checks: a digest checked (-c), or computed in a file
	// that downloads. md5 to notice a local change is fine.
	downloads := false
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		downloads = downloads || downloaders[name] || name == "aria2c" || name == "scp" || name == "rsync"
	})
	report := func(c *syntax.CallExpr, algo string) {
		_, args := Command(c)
		if !downloads && securitynetOption(args, "a", "c", "--check") == nil {
			return
		}
		in.Add("weak-hash", c.Pos(), 1, algo+" is broken: two files can have the same digest; use sha256sum, or check a signature")
	}
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		switch name {
		case "md5sum", "md5":
			report(c, "md5")
		case "sha1sum", "sha1":
			report(c, "sha1")
		case "shasum":
			algo := securitynetOptionValue(args, "a", 'a')
			if algo == "" || algo == "1" {
				report(c, "sha1")
			}
		case "openssl":
			for _, w := range args {
				switch v, _ := Static(w); strings.TrimPrefix(v, "-") {
				case "md5", "md4":
					report(c, strings.TrimPrefix(v, "-"))
					return
				case "sha1":
					report(c, "sha1")
					return
				}
			}
		}
	})
}

// securitynetXtrace reports xtrace-with-secrets: a set -x still on, in
// source order, where a secret variable is read or assigned. Bash then
// prints the expanded command, secret included, on standard error.
func securitynetXtrace(in *Inspector) {
	if !in.On("xtrace-with-secrets") {
		return
	}
	type event struct {
		offset uint
		pos    syntax.Pos
		trace  int // 1: set -x, -1: set +x, 0: a secret
		secret string
	}
	var events []event
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CallExpr:
			if name, args := Command(c); name == "set" {
				if on, ok := securitynetXtraceSet(args); ok {
					trace := -1
					if on {
						trace = 1
					}
					events = append(events, event{offset: c.Pos().Offset(), pos: c.Pos(), trace: trace})
				}
			}
		case *syntax.ParamExp:
			if c.Param != nil && secretName.MatchString(c.Param.Value) {
				events = append(events, event{offset: c.Pos().Offset(), pos: c.Pos(), secret: c.Param.Value})
			}
		case *syntax.Assign:
			if c.Name != nil && secretName.MatchString(c.Name.Value) {
				events = append(events, event{offset: c.Pos().Offset(), pos: c.Pos(), secret: c.Name.Value})
			}
		}
		return true
	})
	sort.SliceStable(events, func(i, j int) bool { return events[i].offset < events[j].offset })
	var on *event
	reported := false
	// A shebang with -x (#!/bin/bash -x) traces from the first line.
	shebang := &event{trace: 1}
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		var flags []*syntax.Word
		for _, f := range strings.Fields(in.Lines[0][2:]) {
			flags = append(flags, &syntax.Word{Parts: []syntax.WordPart{&syntax.Lit{Value: f}}})
		}
		if traced, ok := securitynetXtraceSet(flags); ok && traced {
			on = shebang
		}
	}
	for i := range events {
		e := &events[i]
		switch {
		case e.trace == 1:
			if on == nil {
				on, reported = e, false
			}
		case e.trace == -1:
			on = nil
		case on != nil && !reported:
			reported = true
			msg := fmt.Sprintf("set -x prints the commands it runs, %s included: turn it off (set +x) around the secrets", e.secret)
			if on == shebang {
				in.AddFile("xtrace-with-secrets", 1, "the -x of the shebang"+strings.TrimPrefix(msg, "set -x"))
			} else {
				in.Add("xtrace-with-secrets", on.pos, 1, msg)
			}
		}
	}
}

// securitynetXtraceSet tells whether set arguments turn xtrace on or off.
func securitynetXtraceSet(args []*syntax.Word) (on, changed bool) {
	for i, w := range args {
		v, _ := Static(w)
		if len(v) < 2 || (v[0] != '-' && v[0] != '+') || v == "--" {
			continue
		}
		if (v == "-o" || v == "+o") && i+1 < len(args) {
			if next, _ := Static(args[i+1]); next == "xtrace" {
				on, changed = v[0] == '-', true
			}
			continue
		}
		if v[1] != '-' && strings.ContainsRune(v[1:], 'x') {
			on, changed = v[0] == '-', true
		}
	}
	return on, changed
}

// securitynetReadValues are the options of read followed by a value.
const securitynetReadValues = "adinNptu"

// securitynetSecretPrompt matches a prompt that asks for a secret.
var securitynetSecretPrompt = regexp.MustCompile(`(?i)(password|passphrase|passwd|secret|token|api.?key|pin\b)`)

// securitynetReadVisible reports secret-read-visible: read without -s,
// which echoes what is typed, into a variable named like a secret or after
// a prompt asking for one.
func securitynetReadVisible(in *Inspector) {
	if !in.On("secret-read-visible") {
		return
	}
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if name != "read" || securitynetOption(args, securitynetReadValues, "s") != nil {
			return
		}
		for _, w := range assignedBy("read", args) {
			if v, _ := Static(w); secretName.MatchString(v) {
				in.Add("secret-read-visible", c.Pos(), 1, fmt.Sprintf("read shows %s on the screen as it is typed: use read -s", v))
				return
			}
		}
		if prompt := securitynetOptionValue(args, securitynetReadValues, 'p'); securitynetSecretPrompt.MatchString(prompt) {
			in.Add("secret-read-visible", c.Pos(), 1, fmt.Sprintf("read shows the answer to %q on the screen as it is typed: use read -s", prompt))
		}
	})
}

// securitynetOptionValue returns the text of the value of a short option
// (-p 'Password: ', or glued: -p'Password: '), or "".
func securitynetOptionValue(args []*syntax.Word, values string, letter byte) string {
	for i := 0; i < len(args); i++ {
		v, ok := Static(args[i])
		if !ok || v == "--" || !strings.HasPrefix(v, "-") || len(v) < 2 {
			if v == "--" {
				return ""
			}
			continue
		}
		for j := 1; j < len(v); j++ {
			if strings.IndexByte(values, v[j]) < 0 {
				continue
			}
			value := v[j+1:]
			if j == len(v)-1 && i+1 < len(args) {
				i++
				value = securitynetText(args[i])
			}
			if v[j] == letter {
				return value
			}
			break
		}
	}
	return ""
}

// securitynetSecretRef returns the name of the first secret variable a
// word expands ($TOKEN, ${DB_PASSWORD}), or "".
func securitynetSecretRef(w *syntax.Word) string {
	found := ""
	syntax.Walk(w, func(n syntax.Node) bool {
		p, ok := n.(*syntax.ParamExp)
		if !ok || p.Param == nil || found != "" {
			return found == ""
		}
		// ${TOKEN:+set} expands to its word, never to the value.
		if p.Exp != nil && (p.Exp.Op == syntax.AlternateUnset || p.Exp.Op == syntax.AlternateUnsetOrNull) {
			return true
		}
		if secretName.MatchString(p.Param.Value) {
			found = p.Param.Value
		}
		return found == ""
	})
	return found
}

// securitynetToFile reports whether a statement writes its output to a
// file other than a log: a config or a secret file, not a screen.
func securitynetToFile(s *syntax.Stmt) bool {
	for _, r := range s.Redirs {
		if r.N != nil && r.N.Value != "1" {
			continue
		}
		switch r.Op {
		case syntax.RdrOut, syntax.AppOut, syntax.RdrClob, syntax.RdrAll, syntax.AppAll:
			target := Prefix(r.Word)
			if target == "/dev/stdout" || target == "/dev/stderr" || target == "/dev/tty" || strings.HasSuffix(securitynetText(r.Word), ".log") {
				return false
			}
			return true
		}
	}
	return false
}

// securitynetEchoed reports secret-echoed.
func securitynetEchoed(in *Inspector) {
	if !in.On("secret-echoed") {
		return
	}
	// The stages of a pipeline but the last write into the next command.
	piped := map[*syntax.Stmt]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if b, ok := n.(*syntax.BinaryCmd); ok && (b.Op == syntax.Pipe || b.Op == syntax.PipeAll) {
			piped[b.X] = true
		}
		return true
	})
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if _, ok := n.(*syntax.CmdSubst); ok {
			return false // the output is captured, not printed
		}
		s, ok := n.(*syntax.Stmt)
		if !ok || piped[s] || securitynetToFile(s) {
			return true
		}
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := Command(c)
		if name != "echo" && name != "printf" && name != "logger" {
			return true
		}
		if name == "printf" && len(args) > 0 {
			if v, _ := Static(args[0]); strings.HasPrefix(v, "-v") {
				return true // into a variable
			}
		}
		for _, w := range args {
			if v := securitynetSecretRef(w); v != "" {
				in.Add("secret-echoed", c.Pos(), 1, fmt.Sprintf("%s prints %s, which ends up on screens and in CI logs: print that it is set, not its value", name, v))
				break
			}
		}
		return true
	})
}

// securitynetText returns the text of a word, each expansion written $.
func securitynetText(w *syntax.Word) string {
	var b strings.Builder
	var parts func(ps []syntax.WordPart)
	parts = func(ps []syntax.WordPart) {
		for _, part := range ps {
			switch p := part.(type) {
			case *syntax.Lit:
				b.WriteString(p.Value)
			case *syntax.SglQuoted:
				b.WriteString(p.Value)
			case *syntax.DblQuoted:
				parts(p.Parts)
			default:
				b.WriteString("$")
			}
		}
	}
	parts(w.Parts)
	return b.String()
}

// securitynetArgvSecret reports secret-on-command-line: a password or a
// token in the arguments of a command, where any user of the machine reads
// it with ps, literal or not.
func securitynetArgvSecret(in *Inspector) {
	if !in.On("secret-on-command-line") {
		return
	}
	report := func(w *syntax.Word, what, fix string) {
		in.Add("secret-on-command-line", w.Pos(), 1, what+" puts a secret on the command line, where any user can read it with ps: "+fix)
	}
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		for i, w := range args {
			t := securitynetText(w)
			if securitynetHardcoded(w) {
				continue // hardcoded-secret reports it
			}
			next := ""
			if i+1 < len(args) {
				next = securitynetText(args[i+1])
			}
			switch {
			case securitynetURLPassword.MatchString(t):
				report(w, "a URL with a password", "give the password through the tool's own variable or file (.netrc, .pgpass, a git credential helper)")
				continue
			case strings.HasPrefix(t, "pass:") && name == "openssl":
				report(w, "openssl pass:", "use -pass env:VAR or -pass file:path")
				continue
			}
			switch name {
			case "mysql", "mariadb", "mysqldump", "mysqladmin":
				switch {
				case strings.HasPrefix(t, "-p") && len(t) > 2:
					report(w, name+" -p", "set MYSQL_PWD or use --defaults-extra-file")
				case strings.HasPrefix(t, "--password=") && len(t) > len("--password="):
					report(w, name+" --password", "set MYSQL_PWD or use --defaults-extra-file")
				}
			case "curl":
				if (t == "-u" || t == "--user") && strings.Contains(strings.TrimSuffix(next, ":"), ":") {
					report(w, "curl "+t+" user:password", "put it in a .netrc file (--netrc-file) or a config file (-K)")
				}
				if (t == "-H" || t == "--header") && securitynetSecretHeader.MatchString(next) {
					report(w, "curl "+t+" with a credential", "read the header from a file (-H @file)")
				}
			case "sshpass":
				if t == "-p" && i+1 < len(args) {
					report(w, "sshpass -p", "use sshpass -e (SSHPASS) or -f file")
				}
			case "wget":
				for _, opt := range []string{"--password=", "--http-password=", "--ftp-password=", "--proxy-password="} {
					if strings.HasPrefix(t, opt) && len(t) > len(opt) {
						report(w, "wget "+strings.TrimSuffix(opt, "="), "put it in a .netrc or .wgetrc file, or use --ask-password")
					}
				}
			case "docker", "podman", "helm", "nerdctl":
				if !securitynetHasWord(args, "login") {
					continue // docker run -p is a port
				}
				if ((t == "-p" || t == "--password") && i+1 < len(args)) || strings.HasPrefix(t, "--password=") {
					report(w, name+" login "+strings.SplitN(t, "=", 2)[0], "pipe it to --password-stdin")
				}
			case "htpasswd":
				if strings.HasPrefix(t, "-") && !strings.HasPrefix(t, "--") && strings.Contains(t, "b") {
					report(w, "htpasswd -b", "use htpasswd -i, which reads it on standard input")
				}
			}
		}
	})
}

// securitynetHasWord reports whether one of the arguments is word.
func securitynetHasWord(args []*syntax.Word, word string) bool {
	for _, w := range args {
		if v, _ := Static(w); v == word {
			return true
		}
	}
	return false
}

// securitynetURLPassword matches a URL with a user and a password.
var securitynetURLPassword = regexp.MustCompile(`://[^/@\s:]+:[^/@\s]+@`)

// securitynetSecretHeader matches an HTTP header that carries a credential.
var securitynetSecretHeader = regexp.MustCompile(`(?i)^\s*(authorization|proxy-authorization|x-api-key|api-key|x-auth-token|private-token|cookie)\s*:\s*\S`)

// securitynetHardcoded reports whether hardcoded-secret reports a word: a
// literal given to a secret option, or a literal with the format of a
// credential. Fixing that finding fixes the command line too.
func securitynetHardcoded(w *syntax.Word) bool {
	v, ok := Static(w)
	if !ok {
		return false
	}
	if secretOption.MatchString(v) {
		return true
	}
	for _, sv := range secretValues {
		if sv.re.MatchString(v) {
			return true
		}
	}
	return false
}

// securitynetSSHValues are the short options of ssh followed by a value.
const securitynetSSHValues = "BbcDEeFIiJLlmOopQRSWw"

// securitynetShellQuoted reports whether every expansion of a word is
// quoted for the shell that parses it again: $(printf '%q ' …) with %q as
// its only verb, or ${var@Q}. That is the fix remote-dynamic-code gives.
func securitynetShellQuoted(w *syntax.Word) bool {
	var parts []syntax.WordPart
	for _, p := range w.Parts {
		if dq, ok := p.(*syntax.DblQuoted); ok {
			parts = append(parts, dq.Parts...)
			continue
		}
		parts = append(parts, p)
	}
	for _, p := range parts {
		switch x := p.(type) {
		case *syntax.Lit, *syntax.SglQuoted:
		case *syntax.ParamExp:
			if x.Exp == nil || x.Exp.Op != syntax.OtherParamOps || x.Exp.Word == nil || x.Exp.Word.Lit() != "Q" {
				return false
			}
		case *syntax.CmdSubst:
			if len(x.Stmts) != 1 {
				return false
			}
			call, ok := x.Stmts[0].Cmd.(*syntax.CallExpr)
			if !ok || len(call.Args) < 2 {
				return false
			}
			name, _ := Static(call.Args[0])
			format, ok := Static(call.Args[1])
			if name != "printf" || !ok || !securitynetOnlyQ(format) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// securitynetOnlyQ reports whether a printf format quotes every value: it
// has %q verbs and no other (%% aside).
func securitynetOnlyQ(format string) bool {
	verbs := 0
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		if i+1 < len(format) && format[i+1] == '%' {
			i++
			continue
		}
		if i+1 >= len(format) || format[i+1] != 'q' {
			return false
		}
		verbs++
	}
	return verbs > 0
}

// securitynetRemoteCode reports remote-dynamic-code.
func securitynetRemoteCode(in *Inspector) {
	if !in.On("remote-dynamic-code") {
		return
	}
	report := func(c *syntax.CallExpr, msg string) { in.Add("remote-dynamic-code", c.Pos(), 1, msg) }
	// Options kept in a variable ("${SSH_OPTS[@]}") come before the host.
	values := reliabilityOptionValues(in.Tree)
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		switch name {
		case "ssh":
			for _, w := range securitynetAfterOperand(reliabilityExpand(args, values), securitynetSSHValues) {
				if _, ok := Static(w); !ok && !securitynetShellQuoted(w) {
					report(c, "ssh runs a string built at run time on the host, whose shell parses the values again: quote them with printf %q, or pass them to a script on the host")
					return
				}
			}
		case "su":
			for i, w := range args {
				v, _ := Static(w)
				code := (*syntax.Word)(nil)
				switch {
				case (v == "-c" || v == "--command") && i+1 < len(args):
					code = args[i+1]
				case strings.HasPrefix(Prefix(w), "--command="):
					code = w
				}
				if code != nil {
					if _, ok := Static(code); !ok {
						report(c, "su -c runs a string built at run time as another user, whose shell parses the values again: pass them as arguments (su -c 'cmd \"$1\"' user _ \"$value\")")
					}
					return
				}
			}
		case "docker", "podman", "kubectl", "oc", "xargs", "find", "parallel":
			// The shell they run: docker exec c sh -c "…", find -exec sh -c '…'.
			for i, w := range args {
				v, _ := Static(w)
				if !shells[path.Base(v)] {
					continue
				}
				code := dashC(args[i+1:])
				if code == nil {
					continue
				}
				text, isStatic := Static(code)
				switch {
				case !isStatic:
					report(c, name+" runs "+path.Base(v)+" -c on a string built at run time: pass the values as arguments ("+path.Base(v)+" -c '…\"$1\"…' _ \"$value\")")
					return
				case (name == "find" || name == "xargs" || name == "parallel") && strings.Contains(text, "{}"):
					report(c, name+" puts each file name inside the code of "+path.Base(v)+" -c, where a name with a quote or a ; runs as code: pass it as an argument ("+path.Base(v)+" -c '…\"$1\"…' _ {})")
					return
				}
			}
		}
	})
}

// securitynetAfterOperand returns the arguments after the first operand
// (the host of ssh), skipping the options and their values.
func securitynetAfterOperand(args []*syntax.Word, values string) []*syntax.Word {
	for i := 0; i < len(args); i++ {
		v, ok := Static(args[i])
		if ok && v == "--" {
			if i+1 < len(args) {
				return args[i+2:]
			}
			return nil
		}
		if !ok || !strings.HasPrefix(v, "-") || len(v) < 2 {
			return args[i+1:]
		}
		for j := 1; j < len(v); j++ {
			if strings.IndexByte(values, v[j]) >= 0 {
				if j == len(v)-1 {
					i++
				}
				break
			}
		}
	}
	return nil
}

// securitynetClearURL matches a URL over a protocol with no encryption.
var securitynetClearURL = regexp.MustCompile(`^(?i)(http|ftp)://(\[[^\]]*\]|[^/:?#]*)`)

// securitynetFetchers download, clone or install from the URLs they are
// given.
var securitynetFetchers = map[string]bool{
	"curl": true, "wget": true, "aria2c": true, "axel": true, "git": true, "svn": true, "hg": true,
	"pip": true, "pip3": true, "npm": true, "yarn": true, "pnpm": true, "gem": true, "bundle": true,
}

// securitynetClearTools only talk in clear text, passwords included.
var securitynetClearTools = map[string]string{"telnet": "ssh", "ftp": "sftp", "tftp": "sftp", "rsh": "ssh", "rlogin": "ssh", "rcp": "scp"}

// securitynetLocal reports whether a host is this machine: nothing leaves
// it, clear text or not.
func securitynetLocal(host string) bool {
	host = strings.ToLower(host)
	return host == "localhost" || host == "[::1]" || strings.HasPrefix(host, "127.") || strings.HasSuffix(host, ".localhost")
}

// securitynetClearText reports clear-text-protocol: URLs over http or ftp
// given to the commands that download, clone or install from them (as an
// argument, or the value of an option: --index-url=…), and the tools that
// only speak clear text.
func securitynetClearText(in *Inspector) {
	if !in.On("clear-text-protocol") {
		return
	}
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if secure, ok := securitynetClearTools[name]; ok {
			in.Add("clear-text-protocol", c.Pos(), 1, fmt.Sprintf("%s sends and receives in clear text, passwords included: use %s", name, secure))
			return
		}
		if !securitynetFetchers[name] {
			return
		}
		for _, w := range args {
			p := Prefix(w)
			if strings.HasPrefix(p, "-") {
				_, p, _ = strings.Cut(p, "=")
			}
			if m := securitynetClearURL.FindStringSubmatch(p); m != nil && !securitynetLocal(m[2]) {
				in.Add("clear-text-protocol", w.Pos(), 1, fmt.Sprintf("%s:// sends and receives in clear text: anyone on the network can read or change it; use %s", strings.ToLower(m[1]), securitynetSecureOf(m[1])))
			}
		}
	})
}

// securitynetSecureOf names the encrypted protocol that replaces one.
func securitynetSecureOf(protocol string) string {
	if strings.EqualFold(protocol, "ftp") {
		return "sftp or https"
	}
	return "https"
}

// securitynetSSHClients take ssh options, themselves or for the ssh they
// run (rsync -e "ssh -o …").
var securitynetSSHClients = map[string]bool{"ssh": true, "scp": true, "sftp": true, "autossh": true, "sshfs": true, "rsync": true, "mosh": true, "git": true}

// securitynetNoHostKey matches the ssh options that turn host key checking
// off. accept-new is not one: it trusts a new host once, then rejects a
// changed key.
var securitynetNoHostKey = regexp.MustCompile(`(?i)(StrictHostKeyChecking\s*[= ]\s*(no|off|false)\b|UserKnownHostsFile\s*[= ]\s*/dev/null)`)

// securitynetHostKey reports host-key-verification-disabled.
func securitynetHostKey(in *Inspector) {
	if !in.On("host-key-verification-disabled") {
		return
	}
	report := func(w *syntax.Word, text string) bool {
		if m := securitynetNoHostKey.FindString(text); m != "" {
			in.Add("host-key-verification-disabled", w.Pos(), 1, m+" does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked)")
			return true
		}
		return false
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		// The ssh that git and rsync run.
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil && a.Value != nil {
			switch a.Name.Value {
			case "GIT_SSH_COMMAND", "RSYNC_RSH":
				report(a.Value, Prefix(a.Value))
			}
		}
		return true
	})
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if !securitynetSSHClients[name] {
			return
		}
		for _, w := range args {
			if report(w, Prefix(w)) {
				return
			}
		}
	})
}

// securitynetCalls calls visit on every simple command of the tree, with
// the name of the command it runs past the wrappers (sudo, env…) and its
// arguments.
func securitynetCalls(tree *syntax.File, visit func(c *syntax.CallExpr, name string, args []*syntax.Word)) {
	syntax.Walk(tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
			name, args := Command(c)
			visit(c, name, args)
		}
		return true
	})
}

// securitynetTLS reports tls-verification-disabled.
func securitynetTLS(in *Inspector) {
	if !in.On("tls-verification-disabled") {
		return
	}
	report := func(w *syntax.Word, what string) {
		in.Add("tls-verification-disabled", w.Pos(), 1, what+" does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA")
	}
	setting := func(w *syntax.Word, name, value string) {
		switch {
		case name == "GIT_SSL_NO_VERIFY":
			report(w, "GIT_SSL_NO_VERIFY")
		case (name == "NODE_TLS_REJECT_UNAUTHORIZED" || name == "PYTHONHTTPSVERIFY") && value == "0":
			report(w, name+"=0")
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil {
			v, _ := Static(a.Value)
			setting(&syntax.Word{Parts: []syntax.WordPart{a.Name}}, a.Name.Value, v)
		}
		return true
	})
	securitynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if first, _ := Static(c.Args[0]); first == "env" {
			for _, w := range c.Args[1:] {
				v, _ := Static(w)
				if key, value, ok := strings.Cut(v, "="); ok {
					setting(w, key, value)
				}
			}
		}
		switch name {
		case "curl":
			if w := securitynetOption(args, securitynetCurlValues, "k", "--insecure"); w != nil {
				report(w, "curl --insecure")
			}
		case "wget":
			if w := securitynetOption(args, "", "", "--no-check-certificate"); w != nil {
				report(w, "wget --no-check-certificate")
			}
		case "pip", "pip3":
			if w := securitynetOption(args, "", "", "--trusted-host"); w != nil {
				report(w, "pip --trusted-host")
			}
		case "npm", "yarn", "pnpm":
			for i, w := range args {
				if v, _ := Static(w); v == "strict-ssl" && i+1 < len(args) {
					if next, _ := Static(args[i+1]); securitynetFalse(next) {
						report(w, name+" strict-ssl false")
					}
				}
			}
		case "kubectl", "helm", "oc":
			for _, w := range args {
				v, _ := Static(w)
				if v == "--insecure-skip-tls-verify" || v == "--insecure-skip-tls-verify=true" {
					report(w, name+" --insecure-skip-tls-verify")
				}
			}
		case "git":
			for i, w := range args {
				v, _ := Static(w)
				key, value, ok := strings.Cut(v, "=")
				if ok && strings.EqualFold(key, "http.sslVerify") && securitynetFalse(value) && i > 0 {
					if prev, _ := Static(args[i-1]); prev == "-c" {
						report(w, "git -c http.sslVerify=false")
					}
				}
				if strings.EqualFold(v, "http.sslVerify") && i+1 < len(args) {
					if next, _ := Static(args[i+1]); securitynetFalse(next) {
						report(w, "git config http.sslVerify false")
					}
				}
			}
		}
	})
}

// securitynetFalse reports whether a setting turns something off.
func securitynetFalse(v string) bool {
	switch strings.ToLower(v) {
	case "false", "0", "no", "off":
		return true
	}
	return false
}

// securitynetCurlValues are the short options of curl followed by a value.
const securitynetCurlValues = "AbcCdDeEFHKmoPQrtTuUwxXyYz"

// securitynetOption returns the argument that gives one of the short
// options in letters (alone or grouped: -sSk) or one of the long options
// (--insecure, or --insecure=…), or nil. values lists the short options
// followed by a value: the rest of their group, or the next argument, is
// that value, not options.
func securitynetOption(args []*syntax.Word, values, letters string, long ...string) *syntax.Word {
	for i := 0; i < len(args); i++ {
		v, ok := Static(args[i])
		if !ok || v == "--" {
			if v == "--" {
				return nil
			}
			continue
		}
		if strings.HasPrefix(v, "--") {
			for _, l := range long {
				if v == l || strings.HasPrefix(v, l+"=") {
					return args[i]
				}
			}
			continue
		}
		if !strings.HasPrefix(v, "-") || len(v) < 2 {
			continue
		}
		for j := 1; j < len(v); j++ {
			if strings.IndexByte(letters, v[j]) >= 0 {
				return args[i]
			}
			if strings.IndexByte(values, v[j]) >= 0 {
				if j == len(v)-1 {
					i++ // the value is the next argument
				}
				break
			}
		}
	}
	return nil
}
