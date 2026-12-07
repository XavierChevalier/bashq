package pipefailsigpipe

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "pipefail-sigpipe",
		Summary:        "under pipefail, grep -q or head stops reading and fails the pipeline",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(pipefailSigpipeCheck)
}

// pipefailSigpipeCheck reports, in a script with pipefail, a stage of a
// pipeline that stops reading before the end of its input (grep -q,
// grep -m, head, sed q, awk exit, read) after a stage that can write a
// lot. The writer is killed by SIGPIPE, status 141, and pipefail makes it
// the status of the pipeline: if … | grep -q takes the else branch,
// x=$(… | head -n 1) stops a set -e script. It only happens when the
// writer has more to write than the pipe holds, 64 KiB on Linux: in
// production, not in tests. Pipelines whose status changes nothing are
// left alone: … || true, an argument $( … ), local x=$( … ).
func pipefailSigpipeCheck(in *check.Inspector) {
	if !in.On("pipefail-sigpipe") || !check.ReliabilityShellOptions(in)["pipefail"] {
		return
	}
	var c *pipefailSigpipeContext
	inner := map[*syntax.BinaryCmd]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		b, ok := n.(*syntax.BinaryCmd)
		if !ok || (b.Op != syntax.Pipe && b.Op != syntax.PipeAll) || inner[b] {
			return true
		}
		stages := check.Pipeline(b, inner)
		for i := 1; i < len(stages); i++ {
			stop := pipefailSigpipeStops(stages[i])
			if stop.kind == "" || pipefailSigpipeShort(stages, i-1) {
				continue
			}
			if c == nil {
				c = pipefailSigpipeNewContext(in)
			}
			s, ok := c.parents[b].(*syntax.Stmt)
			if !ok || !c.option(s, "pipefail") || !c.fails(s) {
				break
			}
			writer, endless := pipefailSigpipeWriter(stages[i-1])
			in.Add("pipefail-sigpipe", stages[i].Pos(), 1, stop.message(writer, endless))
		}
		return true
	})
}

// pipefailSigpipeStop is how a stage stops reading early.
type pipefailSigpipeStop struct {
	kind  string // grep -q, grep -m, head, head -c, sed, awk, read; "" when it reads to the end
	count string // the count of grep -m and head, "" when it is not a literal
}

// message is the finding for a stop after writer, the stage before it.
// A writer that never ends (yes, tail -f) can only end by SIGPIPE:
// reading to the end would hang, so the fix ignores its status.
func (s pipefailSigpipeStop) message(writer string, endless bool) string {
	what := map[string]string{
		"grep -q": "grep -q stops reading at the first match",
		"grep -m": "grep -m stops reading after its last match",
		"head":    "head stops reading after its first lines",
		"head -c": "head -c stops reading after its first bytes",
		"sed":     "sed stops reading at its q command",
		"awk":     "awk stops reading at exit",
		"read":    "read stops reading after one line",
	}[s.kind]
	if endless {
		cmd := writer + " …"
		if writer == "the command before it" {
			cmd = "…"
		}
		return what + ": " + writer + " never stops writing, so it gets SIGPIPE, and pipefail fails the pipeline; ignore its status on purpose: { " + cmd + " || true; } | " + s.kind
	}
	why := ": " + writer + " gets SIGPIPE when its output is long, and pipefail fails the pipeline; "
	lines := "1,Np"
	switch {
	case s.count == "1":
		lines = "1p"
	case s.count != "":
		lines = "1," + s.count + "p"
	}
	switch s.kind {
	case "grep -q":
		return what + why + "use grep … >/dev/null, or match on a variable"
	case "grep -m":
		return what + why + "keep the first lines with grep … | sed -n " + lines + ", which reads to the end"
	case "head":
		return what + why + "use sed -n " + lines + ", which reads to the end"
	case "head -c":
		n := s.count
		if n == "" {
			n = "N"
		}
		return what + why + "read the rest too: { head -c " + n + "; cat >/dev/null; }"
	case "sed":
		return what + why + "print with an address instead, sed -n 1p reads to the end"
	case "awk":
		return what + why + "replace the exit with a condition, awk 'NR == 1' reads to the end"
	}
	return what + why + "take the line with sed -n 1p, which reads to the end"
}

// pipefailSigpipeWriter names the stage that gets SIGPIPE, and tells
// whether it never ends: yes, tail -f, journalctl -f, docker logs -f, a
// command that reads /dev/urandom or /dev/zero.
func pipefailSigpipeWriter(s *syntax.Stmt) (name string, endless bool) {
	for _, r := range s.Redirs {
		if v, _ := check.Static(r.Word); r.Op == syntax.RdrIn && pipefailSigpipeEndlessFiles[v] {
			endless = true
		}
	}
	call, ok := s.Cmd.(*syntax.CallExpr)
	if !ok {
		return "the command before it", endless
	}
	name, args := check.Command(call)
	if name == "" {
		return "the command before it", endless
	}
	follow, logs := false, false
	for _, w := range args {
		v, _ := check.Static(w)
		switch {
		case pipefailSigpipeEndlessFiles[v] && name == "cat":
			endless = true
		case v == "logs":
			logs = true
		case v == "--follow" || (len(v) > 1 && v[0] == '-' && v[1] != '-' && (strings.Contains(v, "f") || (name == "tail" && strings.Contains(v, "F")))):
			follow = true
		}
	}
	follow = follow && (name == "tail" || name == "journalctl" || logs)
	return name, endless || follow || name == "yes"
}

// pipefailSigpipeEndlessFiles are the files that never end.
var pipefailSigpipeEndlessFiles = map[string]bool{"/dev/urandom": true, "/dev/random": true, "/dev/zero": true}

// pipefailSigpipeStops tells whether a stage stops reading its standard
// input before the end. A stage that reads a file instead (grep -q x file,
// head < file) is not one: it does not read the pipe at all.
func pipefailSigpipeStops(s *syntax.Stmt) pipefailSigpipeStop {
	call, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || pipefailSigpipeInput(s) != "" {
		return pipefailSigpipeStop{}
	}
	name, args := check.Command(call)
	switch name {
	case "grep", "egrep", "fgrep":
		g := pipefailSigpipeParseGrep(args)
		switch {
		case !g.stdin:
		case g.quiet:
			return pipefailSigpipeStop{kind: "grep -q"}
		case g.max:
			return pipefailSigpipeStop{kind: "grep -m", count: g.count}
		}
	case "head":
		h := pipefailSigpipeParseHead(args)
		if h.stdin && !h.all {
			return pipefailSigpipeStop{kind: h.kind, count: h.count}
		}
	case "sed":
		if script, ok := pipefailSigpipeSedScript(args); ok && pipefailSigpipeSedQuits(script) {
			return pipefailSigpipeStop{kind: "sed"}
		}
	case "awk", "gawk", "mawk", "nawk":
		if prog, ok := pipefailSigpipeAwkProgram(args); ok && pipefailSigpipeAwkExits(prog) {
			return pipefailSigpipeStop{kind: "awk"}
		}
	case "read":
		opts, _, ok := pipefailSigpipeScan(args, "adinNptu", nil)
		if ok && !pipefailSigpipeHasOpt(opts, "d", "u") {
			return pipefailSigpipeStop{kind: "read"}
		}
	}
	return pipefailSigpipeStop{}
}

// pipefailSigpipeInput tells where a statement reads its standard input
// from, when not from the pipe: "here" for a here-string or a heredoc,
// "file" for < file or <&3; "" for the pipe.
func pipefailSigpipeInput(s *syntax.Stmt) string {
	input := ""
	for _, r := range s.Redirs {
		if r.N != nil && r.N.Value != "0" {
			continue
		}
		switch r.Op {
		case syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc:
			input = "here"
		case syntax.RdrIn, syntax.RdrInOut, syntax.DplIn:
			input = "file"
		}
	}
	return input
}

// pipefailSigpipeShort reports whether stage i of a pipeline cannot be
// killed by a reader that stops early: it writes little (echo, printf, a
// command that prints a line, a filter of such an output), its output goes
// elsewhere (> file), or it ignores its own failure ({ yes || true; }).
func pipefailSigpipeShort(stages []*syntax.Stmt, i int) bool {
	s := stages[i]
	if pipefailSigpipeStdoutAway(s) {
		return true
	}
	switch cmd := s.Cmd.(type) {
	case *syntax.Block:
		return pipefailSigpipeAllIgnored(cmd.Stmts)
	case *syntax.Subshell:
		return pipefailSigpipeAllIgnored(cmd.Stmts)
	case *syntax.CallExpr:
		if len(cmd.Args) == 0 {
			return false
		}
		if first, _ := check.Static(cmd.Args[0]); first == "command" && len(cmd.Args) > 1 {
			if v, _ := check.Static(cmd.Args[1]); v == "-v" || v == "-V" {
				return true // command -v name prints a line
			}
		}
		if pipefailSigpipeVersion(cmd.Args[1:]) {
			return true
		}
		name, args := check.Command(cmd)
		if name == "" {
			return false
		}
		if pipefailSigpipeBounded(name, args) {
			return true
		}
		if !pipefailSigpipeFilter(name, args) {
			return false
		}
		switch pipefailSigpipeInput(s) {
		case "here":
			return true // a here-string or a heredoc: short in practice
		case "":
			return i > 0 && pipefailSigpipeShort(stages, i-1)
		}
	}
	return false
}

// pipefailSigpipeStdoutAway reports whether a statement sends its standard
// output somewhere else than the pipe: cmd >file, cmd &>/dev/null.
func pipefailSigpipeStdoutAway(s *syntax.Stmt) bool {
	for _, r := range s.Redirs {
		switch r.Op {
		case syntax.RdrAll, syntax.AppAll:
			return true
		case syntax.RdrOut, syntax.AppOut, syntax.RdrClob, syntax.DplOut:
			if r.N == nil || r.N.Value == "1" {
				return true
			}
		}
	}
	return false
}

// pipefailSigpipeAllIgnored reports whether every statement of a block
// ignores its failure: { yes || true; }.
func pipefailSigpipeAllIgnored(stmts []*syntax.Stmt) bool {
	for _, s := range stmts {
		b, ok := s.Cmd.(*syntax.BinaryCmd)
		if !ok || b.Op != syntax.OrStmt || !pipefailSigpipeIgnores(b.Y) {
			return false
		}
	}
	return len(stmts) > 0
}

// pipefailSigpipeIgnores reports whether the right side of a || ignores
// the failure on purpose: || true, || :, or a test of status 141.
func pipefailSigpipeIgnores(s *syntax.Stmt) bool {
	if call, ok := s.Cmd.(*syntax.CallExpr); ok && len(call.Args) == 1 && !s.Negated {
		if v, _ := check.Static(call.Args[0]); v == "true" || v == ":" {
			return true
		}
	}
	sigpipe := false
	syntax.Walk(s, func(n syntax.Node) bool {
		if lit, ok := n.(*syntax.Lit); ok && lit.Value == "141" {
			sigpipe = true
		}
		return !sigpipe
	})
	return sigpipe
}

// pipefailSigpipeOneLine are the commands that print a line or two, too
// little to fill a pipe.
var pipefailSigpipeOneLine = map[string]bool{
	"echo": true, "printf": true, "true": true, "false": true, ":": true, "sleep": true,
	"uname": true, "id": true, "whoami": true, "hostname": true, "date": true, "pwd": true,
	"basename": true, "dirname": true, "realpath": true, "readlink": true, "tty": true,
	"arch": true, "nproc": true, "logname": true, "groups": true, "getconf": true,
	"mktemp": true, "sw_vers": true, "lsb_release": true, "type": true, "which": true,
	"wc": true, "md5sum": true, "sha1sum": true, "sha224sum": true, "sha256sum": true,
	"sha384sum": true, "sha512sum": true, "b2sum": true, "cksum": true, "expr": true,
	"file": true, "stat": true,
}

// pipefailSigpipeVersion reports whether the arguments of a command ask
// for its version or its help, whatever the command: "$java" -version,
// $python -V.
func pipefailSigpipeVersion(args []*syntax.Word) bool {
	for _, w := range args {
		v, _ := check.Static(w)
		if v == "--version" || v == "-version" || v == "--help" || v == "-help" || (v == "-V" && len(args) == 1) {
			return true
		}
	}
	return false
}

// pipefailSigpipeBounded reports whether a command writes little whatever
// it reads: a command that prints a line, a version, tail without -f,
// head, grep -q, -c, -l or -m, cat of a small system file.
func pipefailSigpipeBounded(name string, args []*syntax.Word) bool {
	if pipefailSigpipeOneLine[name] {
		return true
	}
	if len(args) > 0 {
		if v, _ := check.Static(args[0]); v == "version" {
			return true // docker version, go version
		}
	}
	switch name {
	case "head":
		return !pipefailSigpipeParseHead(args).all
	case "tail":
		return pipefailSigpipeTailBounded(args)
	case "grep", "egrep", "fgrep":
		g := pipefailSigpipeParseGrep(args)
		return g.quiet || g.max || g.counts
	case "git":
		if len(args) > 0 {
			sub, _ := check.Static(args[0])
			return sub == "rev-parse" || sub == "describe" || sub == "symbolic-ref" || sub == "config" || sub == "remote"
		}
	case "cat":
		for _, w := range args {
			if v, ok := check.Static(w); !ok || !pipefailSigpipeSmallFile(v) {
				return false
			}
		}
		return len(args) > 0
	}
	return false
}

// pipefailSigpipeSmallFile reports whether a path is a system file that
// holds a few lines: /etc/os-release, /proc/version, a file of /sys.
func pipefailSigpipeSmallFile(p string) bool {
	switch p {
	case "/proc/version", "/etc/hostname", "/etc/timezone", "/etc/debian_version", "/etc/issue", "/etc/machine-id":
		return true
	}
	return strings.HasPrefix(p, "/sys/") || strings.HasPrefix(p, "/proc/sys/") ||
		(strings.HasPrefix(p, "/etc/") && strings.HasSuffix(p, "release")) || strings.HasSuffix(p, "/os-release")
}

// pipefailSigpipeTailBounded reports whether tail prints a bounded end of
// its input: not tail -f, which never ends, nor tail -n +2, which prints
// all but the first lines.
func pipefailSigpipeTailBounded(args []*syntax.Word) bool {
	opts, operands, ok := pipefailSigpipeScan(args, "ncs", map[string]bool{"--lines": true, "--bytes": true, "--sleep-interval": true, "--pid": true, "--max-unchanged-stats": true})
	if !ok || pipefailSigpipeHasOpt(opts, "f", "F", "--follow", "--retry") {
		return false
	}
	for _, o := range opts {
		if (o.name == "n" || o.name == "c" || o.name == "--lines" || o.name == "--bytes") && strings.HasPrefix(o.value, "+") {
			return false
		}
	}
	for _, w := range operands {
		if strings.HasPrefix(check.Prefix(w), "+") {
			return false
		}
	}
	return true
}

// pipefailSigpipeFilters are the commands that write about as much as
// they read, with their short options that take a value. They read their
// standard input when they have no operand.
var pipefailSigpipeFilters = map[string]string{
	"cut": "bcdf", "sort": "kotST", "uniq": "fsw", "rev": "", "tac": "s", "fold": "w",
	"paste": "d", "base64": "w", "cat": "", "nl": "bdfhilnsvw", "expand": "t",
}

// pipefailSigpipeFilter reports whether a command writes about as much as
// it reads, and reads only its standard input: tr, cut, sort, grep, sed
// or awk without a file operand.
func pipefailSigpipeFilter(name string, args []*syntax.Word) bool {
	switch name {
	case "tr", "tee":
		return true // tr takes no file; tee writes its files, and the pipe
	case "grep", "egrep", "fgrep":
		return pipefailSigpipeParseGrep(args).stdin
	case "sed":
		_, ok := pipefailSigpipeSedScript(args)
		return ok
	case "awk", "gawk", "mawk", "nawk":
		_, ok := pipefailSigpipeAwkProgram(args)
		return ok
	}
	valued, ok := pipefailSigpipeFilters[name]
	if !ok {
		return false
	}
	_, operands, ok := pipefailSigpipeScan(args, valued, nil)
	return ok && pipefailSigpipeStdinOnly(operands)
}

// pipefailSigpipeStdinOnly reports whether the file operands of a command
// leave it reading its standard input: none, or -.
func pipefailSigpipeStdinOnly(files []*syntax.Word) bool {
	for _, w := range files {
		if v, ok := check.Static(w); !ok || v != "-" {
			return false
		}
	}
	return true
}

// pipefailSigpipeOpt is an option of a command line, and its value.
type pipefailSigpipeOpt struct {
	name  string // a short option letter (q), a long option (--quiet), or # for -NUM
	value string // its value, or the literal start of it; "" without one
}

// pipefailSigpipeScan splits the arguments of a command into options and
// operands, in the GNU way: options may follow operands, -- ends them.
// The short options in valued take a value, attached (-m1) or next
// (-m 1); so do the long ones in longValued (--max-count 1), and any long
// option written --name=value. A run of digits (-20) is the option #. ok
// is false when an argument that may be an option is not a literal.
func pipefailSigpipeScan(args []*syntax.Word, valued string, longValued map[string]bool) (opts []pipefailSigpipeOpt, operands []*syntax.Word, ok bool) {
	next := func(i int) string {
		if i < len(args) {
			return check.Prefix(args[i])
		}
		return ""
	}
	for i := 0; i < len(args); i++ {
		v, lit := check.Static(args[i])
		if !lit {
			if strings.HasPrefix(check.Prefix(args[i]), "-") {
				return nil, nil, false
			}
			operands = append(operands, args[i])
			continue
		}
		switch {
		case v == "--":
			return opts, append(operands, args[i+1:]...), true
		case v == "-" || !strings.HasPrefix(v, "-"):
			operands = append(operands, args[i])
		case strings.HasPrefix(v, "--"):
			name, value, hasValue := strings.Cut(v, "=")
			if !hasValue && longValued[name] {
				i++
				value = next(i)
			}
			opts = append(opts, pipefailSigpipeOpt{name: name, value: value})
		case v[1] >= '0' && v[1] <= '9':
			opts = append(opts, pipefailSigpipeOpt{name: "#", value: v[1:]})
		default:
			for j := 1; j < len(v); j++ {
				o := pipefailSigpipeOpt{name: v[j : j+1]}
				if strings.IndexByte(valued, v[j]) >= 0 {
					if o.value = v[j+1:]; o.value == "" {
						i++
						o.value = next(i)
					}
					opts = append(opts, o)
					break
				}
				opts = append(opts, o)
			}
		}
	}
	return opts, operands, true
}

// pipefailSigpipeHasOpt reports whether one of the names is among the
// options.
func pipefailSigpipeHasOpt(opts []pipefailSigpipeOpt, names ...string) bool {
	for _, o := range opts {
		for _, n := range names {
			if o.name == n {
				return true
			}
		}
	}
	return false
}

// pipefailSigpipeGrep is what the options of a grep say.
type pipefailSigpipeGrep struct {
	quiet  bool   // -q: exits at the first match
	max    bool   // -m N: exits after N matches
	count  string // the N of -m
	counts bool   // -c, -l, -L: prints a count or a name
	stdin  bool   // reads its standard input only
}

var pipefailSigpipeGrepLong = map[string]bool{
	"--regexp": true, "--file": true, "--max-count": true, "--after-context": true,
	"--before-context": true, "--context": true, "--directories": true, "--devices": true,
	"--include": true, "--exclude": true, "--exclude-from": true, "--exclude-dir": true,
	"--label": true, "--binary-files": true, "--group-separator": true,
}

// pipefailSigpipeParseGrep reads the options and operands of a grep.
func pipefailSigpipeParseGrep(args []*syntax.Word) pipefailSigpipeGrep {
	opts, operands, ok := pipefailSigpipeScan(args, "efmABCdD", pipefailSigpipeGrepLong)
	if !ok {
		return pipefailSigpipeGrep{}
	}
	var g pipefailSigpipeGrep
	pattern, recursive := false, false
	for _, o := range opts {
		switch o.name {
		case "q", "--quiet", "--silent":
			g.quiet = true
		case "m", "--max-count":
			g.max, g.count = true, o.value
		case "c", "--count", "l", "L", "--files-with-matches", "--files-without-match":
			g.counts = true
		case "e", "f", "--regexp", "--file":
			pattern = true
		case "r", "R", "--recursive", "--dereference-recursive":
			recursive = true
		}
	}
	if !pattern {
		if len(operands) == 0 {
			return g
		}
		operands = operands[1:]
	}
	g.stdin = pipefailSigpipeStdinOnly(operands) && !(recursive && len(operands) == 0)
	return g
}

// pipefailSigpipeHead is what the options of a head say.
type pipefailSigpipeHead struct {
	kind  string // head, or head -c for a count of bytes
	count string // the count, "" when it is not a literal
	all   bool   // a negative count: all but the last lines, read to the end
	stdin bool   // reads its standard input only
}

// pipefailSigpipeParseHead reads the options and operands of a head.
func pipefailSigpipeParseHead(args []*syntax.Word) pipefailSigpipeHead {
	opts, operands, ok := pipefailSigpipeScan(args, "nc", map[string]bool{"--lines": true, "--bytes": true})
	if !ok {
		return pipefailSigpipeHead{all: true}
	}
	h := pipefailSigpipeHead{kind: "head", count: "10"}
	for _, o := range opts {
		switch o.name {
		case "n", "--lines", "#":
			h.kind, h.count = "head", o.value
		case "c", "--bytes":
			h.kind, h.count = "head -c", o.value
		default:
			continue
		}
		h.all = strings.HasPrefix(o.value, "-")
	}
	if h.count = strings.TrimPrefix(h.count, "+"); strings.Trim(h.count, "0123456789") != "" {
		h.count = ""
	}
	h.stdin = pipefailSigpipeStdinOnly(operands)
	return h
}

// pipefailSigpipeSedScript returns the script of a sed that reads its
// standard input only: the -e values, or its first operand. ok is false
// for a script in a file (-f), an in-place edit (-i), or file operands.
func pipefailSigpipeSedScript(args []*syntax.Word) (script string, ok bool) {
	opts, operands, ok := pipefailSigpipeScan(args, "efl", map[string]bool{"--expression": true, "--file": true, "--line-length": true})
	if !ok || pipefailSigpipeHasOpt(opts, "f", "--file", "i", "--in-place") {
		return "", false
	}
	var parts []string
	for _, o := range opts {
		if o.name == "e" || o.name == "--expression" {
			parts = append(parts, o.value)
		}
	}
	if len(parts) == 0 {
		if len(operands) == 0 {
			return "", false
		}
		parts, operands = []string{pipefailSigpipeText(operands[0])}, operands[1:]
	}
	return strings.Join(parts, "\n"), pipefailSigpipeStdinOnly(operands)
}

// pipefailSigpipeAwkProgram returns the program of an awk that reads its
// standard input only: its first operand, followed by var=value operands
// at most. ok is false for a program in a file (-f).
func pipefailSigpipeAwkProgram(args []*syntax.Word) (prog string, ok bool) {
	opts, operands, ok := pipefailSigpipeScan(args, "FvfeilW", map[string]bool{
		"--field-separator": true, "--assign": true, "--file": true, "--source": true,
		"--include": true, "--load": true, "--exec": true,
	})
	if !ok || len(operands) == 0 || pipefailSigpipeHasOpt(opts, "f", "e", "i", "--file", "--source", "--include", "--exec") {
		return "", false
	}
	for _, w := range operands[1:] {
		v := check.Prefix(w)
		if name, _, assign := strings.Cut(v, "="); !(assign && check.Identifier.MatchString(name)) && v != "-" {
			return "", false
		}
		if _, lit := check.Static(w); !lit && !strings.Contains(check.Prefix(w), "=") {
			return "", false
		}
	}
	return pipefailSigpipeText(operands[0]), true
}

// pipefailSigpipeText returns the text of a word, with 1 in place of each
// expansion: the program of sed "${n}q" reads 1q.
func pipefailSigpipeText(w *syntax.Word) string {
	var b strings.Builder
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if lit, ok := inner.(*syntax.Lit); ok {
					b.WriteString(lit.Value)
				} else {
					b.WriteString("1")
				}
			}
		default:
			b.WriteString("1")
		}
	}
	return b.String()
}

// pipefailSigpipeSed reads a sed script, one command at a time.
type pipefailSigpipeSed struct {
	s string
	i int
}

func (p *pipefailSigpipeSed) eof() bool { return p.i >= len(p.s) }

func (p *pipefailSigpipeSed) peek() byte {
	if p.eof() {
		return 0
	}
	return p.s[p.i]
}

// skip moves past the characters of set.
func (p *pipefailSigpipeSed) skip(set string) {
	for !p.eof() && strings.IndexByte(set, p.s[p.i]) >= 0 {
		p.i++
	}
}

// until moves to the next character of set, or to the end.
func (p *pipefailSigpipeSed) until(set string) {
	for !p.eof() && strings.IndexByte(set, p.s[p.i]) < 0 {
		p.i++
	}
}

// delimited moves past n parts that end with the delimiter at p.i: the
// regex and the replacement of s/a/b/. ok is false on an unterminated one.
func (p *pipefailSigpipeSed) delimited(n int) bool {
	if p.eof() || p.peek() == '\n' || p.peek() == '\\' {
		return false
	}
	delim := p.s[p.i]
	p.i++
	for ; n > 0; n-- {
		for {
			if p.eof() {
				return false
			}
			c := p.s[p.i]
			p.i++
			if c == '\\' {
				p.i++
			} else if c == delim {
				break
			}
		}
	}
	return true
}

// address moves past the addresses of a command, and reports whether the
// only one is $, the last line.
func (p *pipefailSigpipeSed) address() (last, ok bool) {
	for n := 0; ; n++ {
		switch c := p.peek(); {
		case c >= '0' && c <= '9':
			p.skip("0123456789")
			if p.peek() == '~' {
				p.i++
				p.skip("0123456789")
			}
		case c == '$':
			p.i++
			last = n == 0
		case c == '/' || c == '\\':
			if c == '\\' {
				p.i++
			}
			if !p.delimited(1) {
				return false, false
			}
			p.skip("IM")
		case n == 1 && (c == '+' || c == '~'):
			p.i++
			p.skip("0123456789")
		default:
			return false, n == 0 // no address, or a , with nothing after it
		}
		p.skip(" \t")
		if n == 1 || p.peek() != ',' {
			return last && n == 0, true
		}
		p.i++
		p.skip(" \t")
	}
}

// pipefailSigpipeSedQuits reports whether a sed script quits before the
// end of its input: a q or Q command, unless it only runs on the last
// line ($q). A script bashq cannot read is not reported.
func pipefailSigpipeSedQuits(script string) bool {
	p := &pipefailSigpipeSed{s: script}
	var blocks []bool // for each open {, whether it only runs on the last line
	quits := false
	for {
		p.skip(" \t\n;")
		if p.eof() {
			return quits
		}
		switch p.peek() {
		case '#':
			p.until("\n")
			continue
		case '}':
			if len(blocks) == 0 {
				return false
			}
			blocks = blocks[:len(blocks)-1]
			p.i++
			continue
		}
		last, ok := p.address()
		if !ok {
			return false
		}
		if p.peek() == '!' {
			last = false
			p.i++
			p.skip(" \t")
		}
		if p.eof() {
			return false
		}
		cmd := p.s[p.i]
		p.i++
		switch cmd {
		case '{':
			blocks = append(blocks, last)
		case 'q', 'Q':
			late := last
			for _, b := range blocks {
				late = late || b
			}
			p.skip(" \t")
			start := p.i
			p.skip("0123456789")
			// q5 fails on its own: pipefail keeps its status, the
			// rightmost failure.
			quits = quits || (!late && strings.Trim(p.s[start:p.i], "0") == "")
		case 's':
			if !p.delimited(2) {
				return false
			}
			p.skip("gpiImMe0123456789")
			if p.peek() == 'w' {
				p.until("\n")
			}
		case 'y':
			if !p.delimited(2) {
				return false
			}
		case 'a', 'i', 'c', 'r', 'R', 'w', 'W', 'e':
			// Text or a file name, to the end of the line.
			for p.until("\n"); p.i > 0 && p.i < len(p.s) && p.s[p.i-1] == '\\'; p.until("\n") {
				p.i++
			}
		case ':', 'b', 't', 'T', 'v':
			p.until(";\n}")
		case 'l', 'L':
			p.skip(" \t")
			p.skip("0123456789")
		case '=', 'd', 'D', 'g', 'G', 'h', 'H', 'n', 'N', 'p', 'P', 'x', 'z', 'F':
		default:
			return false
		}
	}
}

// pipefailSigpipeAwkKeywords are the awk words after which a / starts a
// regex rather than a division.
var pipefailSigpipeAwkKeywords = map[string]bool{"print": true, "printf": true, "return": true, "in": true, "case": true}

// pipefailSigpipeAwkExits reports whether an awk program calls exit in a
// rule that reads its input: a pattern { action } or BEGIN, which stops
// before the first line. Not in END, which runs after the last line, nor
// in a function, which bashq does not follow. Strings, regexes and
// comments are skipped.
func pipefailSigpipeAwkExits(prog string) bool {
	depth := 0
	header := ""   // the words of the current rule before its {
	kind := ""     // of the current rule: BEGIN, END, function, or "" for a pattern
	var prev byte  // the last character that is not a blank
	prevWord := "" // the last word, when prev ends it
	regexOK := func() bool {
		return prev == 0 || strings.IndexByte("(,{};!~&|=<>?:+-*%^\n", prev) >= 0 || pipefailSigpipeAwkKeywords[prevWord]
	}
	for i := 0; i < len(prog); i++ {
		c := prog[i]
		switch {
		case c == '#':
			for i < len(prog) && prog[i] != '\n' {
				i++
			}
			i--
			continue
		case c == '"' || (c == '/' && regexOK()):
			for i++; i < len(prog) && prog[i] != c; i++ {
				if prog[i] == '\\' {
					i++
				} else if prog[i] == '\n' {
					return false
				}
			}
			if i >= len(prog) {
				return false
			}
			prev, prevWord = 'x', ""
			continue
		case c == '{':
			if depth == 0 {
				kind = header
			}
			depth++
		case c == '}':
			if depth--; depth < 0 {
				return false
			}
			if depth == 0 {
				header = ""
			}
		case c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			j := i
			for j < len(prog) && (prog[j] == '_' || prog[j] >= 'a' && prog[j] <= 'z' || prog[j] >= 'A' && prog[j] <= 'Z' || prog[j] >= '0' && prog[j] <= '9') {
				j++
			}
			word := prog[i:j]
			i = j - 1
			switch {
			case depth > 0 && word == "exit" && kind != "END" && kind != "ENDFILE" && kind != "function" && kind != "func":
				if pipefailSigpipeAwkSucceeds(prog[j:]) {
					return true
				}
			case depth == 0 && header == "":
				header = word
			}
			prev, prevWord = 'x', word
			continue
		case depth == 0 && (c == ';' || (c == '\n' && header != "function" && header != "func")):
			header = ""
		}
		if c != ' ' && c != '\t' {
			prev, prevWord = c, ""
		}
	}
	return false
}

// pipefailSigpipeAwkSucceeds reports whether the status that follows an
// awk exit is 0: none, or 0. An exit 1 fails on its own, and pipefail
// keeps its status, the rightmost failure; an expression may be either.
func pipefailSigpipeAwkSucceeds(rest string) bool {
	rest = strings.TrimLeft(rest, " \t")
	if strings.HasPrefix(rest, "(") {
		rest = strings.TrimLeft(rest[1:], " \t")
	}
	if rest == "" || strings.IndexByte(";}\n#", rest[0]) >= 0 {
		return true
	}
	digits := len(rest) - len(strings.TrimLeft(rest, "0123456789"))
	if digits == 0 || strings.Trim(rest[:digits], "0") != "" {
		return false
	}
	rest = strings.TrimLeft(rest[digits:], " \t)")
	return rest == "" || strings.IndexByte(";}\n#", rest[0]) >= 0
}

// pipefailSigpipeContext knows, for a statement, its parents and the
// shell options that hold where it runs.
type pipefailSigpipeContext struct {
	parents map[syntax.Node]syntax.Node
	shebang map[string]bool // the options of the shebang
	file    map[string]bool // the options of the file: shebang and top-level set
	sets    []pipefailSigpipeSet
}

// pipefailSigpipeSet is a set command, and the function that runs it.
type pipefailSigpipeSet struct {
	fn   *syntax.FuncDecl // nil outside functions
	at   uint
	args []string
}

func pipefailSigpipeNewContext(in *check.Inspector) *pipefailSigpipeContext {
	c := &pipefailSigpipeContext{parents: map[syntax.Node]syntax.Node{}, shebang: map[string]bool{}, file: check.ReliabilityShellOptions(in)}
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		check.SetOptions(strings.Fields(strings.TrimPrefix(in.Lines[0], "#!")), c.shebang)
	}
	var stack []syntax.Node
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			c.parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		call, ok := n.(*syntax.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		if name, _ := check.Static(call.Args[0]); name != "set" {
			return true
		}
		set := pipefailSigpipeSet{fn: c.function(call), at: call.Pos().Offset()}
		for _, w := range call.Args[1:] {
			v, _ := check.Static(w)
			set.args = append(set.args, v)
		}
		c.sets = append(c.sets, set)
		return true
	})
	return c
}

// function returns the function that holds a node, nil outside functions.
func (c *pipefailSigpipeContext) function(n syntax.Node) *syntax.FuncDecl {
	for p := c.parents[n]; p != nil; p = c.parents[p] {
		if fn, ok := p.(*syntax.FuncDecl); ok {
			return fn
		}
	}
	return nil
}

// stmtAbove returns the statement that holds a node.
func (c *pipefailSigpipeContext) stmtAbove(n syntax.Node) *syntax.Stmt {
	for p := c.parents[n]; p != nil; p = c.parents[p] {
		if s, ok := p.(*syntax.Stmt); ok {
			return s
		}
	}
	return nil
}

// option reports whether a shell option is on where a statement runs.
// Outside functions: the shebang, then the set commands above it. In a
// function: the options of the file, then the set commands of the
// function above it (set +o pipefail before a head turns it off).
func (c *pipefailSigpipeContext) option(s *syntax.Stmt, name string) bool {
	fn := c.function(s)
	base := c.shebang
	if fn != nil {
		base = c.file
	}
	on := map[string]bool{}
	for k, v := range base {
		on[k] = v
	}
	for _, set := range c.sets {
		if set.fn == fn && set.at < s.Pos().Offset() {
			check.SetOptions(set.args, on)
		}
	}
	return on[name]
}

// fails reports whether the failure of a statement changes what the
// script does: it decides a condition, skips the rest of a && list, runs
// the fallback of a || (but || true), stops a set -e script, is the
// status of a function or of the script, or of an assignment x=$( … ).
func (c *pipefailSigpipeContext) fails(s *syntax.Stmt) bool {
	if s.Background || s.Coprocess {
		return false
	}
	switch p := c.parents[s].(type) {
	case *syntax.BinaryCmd:
		switch {
		case s == p.X && p.Op == syntax.AndStmt:
			return true
		case s == p.X && p.Op == syntax.OrStmt:
			return !pipefailSigpipeIgnores(p.Y)
		}
		// The last command of a list, or a stage of a pipeline under
		// pipefail: its status is the status of the whole.
		up := c.stmtAbove(p)
		return up != nil && c.fails(up)
	case *syntax.IfClause:
		if pipefailSigpipeHas(p.Cond, s) {
			return p.Cond[len(p.Cond)-1] == s
		}
		return c.inList(s, p.Then, p)
	case *syntax.WhileClause:
		if pipefailSigpipeHas(p.Cond, s) {
			return p.Cond[len(p.Cond)-1] == s
		}
		return c.inList(s, p.Do, p)
	case *syntax.ForClause:
		return c.inList(s, p.Do, p)
	case *syntax.CaseItem:
		return c.inList(s, p.Stmts, p)
	case *syntax.Block:
		return c.inList(s, p.Stmts, p)
	case *syntax.Subshell:
		return c.inList(s, p.Stmts, p)
	case *syntax.File:
		return c.inList(s, p.Stmts, p)
	case *syntax.FuncDecl:
		return true // the status of the function
	case *syntax.TimeClause:
		up := c.stmtAbove(p)
		return up != nil && c.fails(up)
	case *syntax.CmdSubst:
		return p.Stmts[len(p.Stmts)-1] == s && c.substFails(p)
	}
	return false
}

// inList reports whether the failure of a statement in a list of
// statements matters: set -e stops there, or it is the last one, whose
// status is the status of the compound command that holds the list.
func (c *pipefailSigpipeContext) inList(s *syntax.Stmt, list []*syntax.Stmt, holder syntax.Node) bool {
	if c.errexitStops(s) {
		return true
	}
	if len(list) == 0 || list[len(list)-1] != s {
		return false
	}
	if _, ok := holder.(*syntax.File); ok {
		return true // the status of the script
	}
	up := c.stmtAbove(holder)
	return up != nil && c.fails(up)
}

// errexitStops reports whether set -e stops the script, or the subshell
// that holds the statement, when it fails. Bash ignores set -e in a
// condition, on the left of && and ||, after !, in a stage of a pipeline
// but the last, and in $( … ).
func (c *pipefailSigpipeContext) errexitStops(s *syntax.Stmt) bool {
	if !c.option(s, "errexit") {
		return false
	}
	var n syntax.Node = s
	for {
		if st, ok := n.(*syntax.Stmt); ok && st.Negated {
			return false
		}
		switch p := c.parents[n].(type) {
		case nil, *syntax.File, *syntax.FuncDecl:
			return true
		case *syntax.BinaryCmd:
			if p.Op == syntax.Pipe || p.Op == syntax.PipeAll || n == syntax.Node(p.X) {
				return false
			}
		case *syntax.IfClause:
			if pipefailSigpipeHas(p.Cond, n) {
				return false
			}
		case *syntax.WhileClause:
			if pipefailSigpipeHas(p.Cond, n) {
				return false
			}
		case *syntax.Subshell:
			// The subshell exits, with the failure as its status.
			up := c.stmtAbove(p)
			return up != nil && c.fails(up)
		case *syntax.CmdSubst, *syntax.ProcSubst, *syntax.CoprocClause:
			return false
		}
		n = c.parents[n]
	}
}

// substFails reports whether the status of a $( … ) is the status of its
// statement: an assignment with no command, x=$( … ) or a=($( … )), where
// bash returns the status of the last substitution. local, export,
// declare and readonly return their own status, and the status of a
// substitution in an argument is lost.
func (c *pipefailSigpipeContext) substFails(cs *syntax.CmdSubst) bool {
	var child syntax.Node = cs
	p := c.parents[cs]
	for {
		switch p.(type) {
		case *syntax.Word, *syntax.DblQuoted, *syntax.ArrayElem, *syntax.ArrayExpr:
			child, p = p, c.parents[p]
			continue
		}
		break
	}
	a, ok := p.(*syntax.Assign)
	if !ok || (child != syntax.Node(a.Value) && child != syntax.Node(a.Array)) {
		return false
	}
	call, ok := c.parents[a].(*syntax.CallExpr)
	if !ok || len(call.Args) > 0 {
		return false
	}
	var last *syntax.CmdSubst
	syntax.Walk(call, func(n syntax.Node) bool {
		if sub, ok := n.(*syntax.CmdSubst); ok {
			last = sub
			return false
		}
		return true
	})
	s, ok := c.parents[call].(*syntax.Stmt)
	return last == cs && ok && c.fails(s)
}

// pipefailSigpipeHas reports whether a list of statements holds a node.
func pipefailSigpipeHas(list []*syntax.Stmt, n syntax.Node) bool {
	for _, s := range list {
		if syntax.Node(s) == n {
			return true
		}
	}
	return false
}
