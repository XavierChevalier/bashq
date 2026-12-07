package check

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	registerFileCheck(reliabilityNetworkTimeout)
	registerFileCheck(reliabilityTmpWithoutCleanup)
	registerFileCheck(reliabilityBackgroundNotWaited)
	registerFileCheck(reliabilityWaitWithoutStatus)
	registerFileCheck(reliabilityLibrarySideEffects)
	registerFileCheck(reliabilityExitInLibrary)
	registerFileCheck(reliabilityPushdWithoutPopd)
	registerFileCheck(reliabilityMissingArgCheck)
	registerFileCheck(reliabilityBashVersion)
	registerFileCheck(reliabilityMissingUsage)
	registerFileCheck(reliabilityRetryWithoutBackoff)
}

// reliabilityTimeout is how a network command takes a timeout: long
// options (--max-time 5, --max-time=5), and short option letters (-m 5,
// -m5, -fsSm 5).
type reliabilityTimeout struct {
	long  []string
	short string
	// ssh: the ConnectTimeout option, -o ConnectTimeout=5, in any case.
	ssh bool
	// listen are short option letters that make the command wait on
	// purpose: nc -l.
	listen string
	// remote: the command only uses the network with a host:path argument
	// (rsync).
	remote bool
	// fix is the option the message suggests.
	fix string
}

// reliabilityTimeouts are the network commands bashq checks, and their
// timeout options. A timeout on the connection alone (curl and wget
// --connect-timeout, wget --dns-timeout, rsync --contimeout) is not one: a
// server that accepts the connection, then does not answer, still hangs
// the command.
var reliabilityTimeouts = map[string]reliabilityTimeout{
	"curl":   {long: []string{"--max-time"}, short: "m", fix: "--max-time"},
	"wget":   {long: []string{"--timeout", "--read-timeout"}, short: "T", fix: "--timeout"},
	"ssh":    {ssh: true, fix: "-o ConnectTimeout=10"},
	"scp":    {ssh: true, fix: "-o ConnectTimeout=10"},
	"sftp":   {ssh: true, fix: "-o ConnectTimeout=10"},
	"rsync":  {long: []string{"--timeout"}, ssh: true, remote: true, fix: "--timeout"},
	"nc":     {short: "w", listen: "l", fix: "-w"},
	"ncat":   {long: []string{"--wait", "--idle-timeout"}, short: "wi", listen: "l", fix: "-w"},
	"netcat": {short: "w", listen: "l", fix: "-w"},
}

// reliabilityNetworkTimeout reports the network commands that have no
// timeout: the day the other end hangs, they hang the script.
func reliabilityNetworkTimeout(in *inspector) {
	if !in.on("network-timeout") {
		return
	}
	values := reliabilityOptionValues(in.tree)
	replaced := replacedCommands(in.tree)
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := command(c)
		spec, ok := reliabilityTimeouts[name]
		if !ok || replaced[name] || reliabilityHasTimeout(spec, reliabilityExpand(args, values)) || (spec.remote && !reliabilityRemote(args)) {
			return true
		}
		in.add("network-timeout", c.Pos(), 1, name+" has no timeout: it hangs the script when the other end does not answer; add "+spec.fix)
		return true
	})
}

// reliabilityOptionValues returns the static words assigned to each
// variable of a file: SSH_OPTS=(-o ConnectTimeout=10) gives SSH_OPTS its
// two words, CURL_OPTS='--max-time 5' its two fields. Options kept in a
// constant are as good as written on the command.
func reliabilityOptionValues(tree *syntax.File) map[string][]*syntax.Word {
	values := map[string][]*syntax.Word{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		a, ok := n.(*syntax.Assign)
		if !ok || a.Name == nil {
			return true
		}
		if a.Array != nil {
			for _, e := range a.Array.Elems {
				if e.Value != nil {
					values[a.Name.Value] = append(values[a.Name.Value], e.Value)
				}
			}
			return true
		}
		if v, ok := static(a.Value); ok {
			for _, f := range strings.Fields(v) {
				values[a.Name.Value] = append(values[a.Name.Value], &syntax.Word{Parts: []syntax.WordPart{&syntax.Lit{Value: f}}})
			}
		}
		return true
	})
	return values
}

// reliabilityExpand replaces the arguments that only expand a variable
// ("${opts[@]}", $opts) with the words the file assigns to it.
func reliabilityExpand(args []*syntax.Word, values map[string][]*syntax.Word) []*syntax.Word {
	var out []*syntax.Word
	for _, w := range args {
		parts := w.Parts
		if len(parts) == 1 {
			if dq, ok := parts[0].(*syntax.DblQuoted); ok {
				parts = dq.Parts
			}
		}
		if len(parts) == 1 {
			if p, ok := parts[0].(*syntax.ParamExp); ok && p.Param != nil && values[p.Param.Value] != nil {
				out = append(out, values[p.Param.Value]...)
				continue
			}
		}
		out = append(out, w)
	}
	return out
}

// reliabilityHasTimeout reports whether arguments hold a timeout option.
func reliabilityHasTimeout(spec reliabilityTimeout, args []*syntax.Word) bool {
	for _, w := range args {
		v := prefix(w)
		for _, long := range spec.long {
			if v == long || strings.HasPrefix(v, long+"=") {
				return true
			}
		}
		short := len(v) > 1 && v[0] == '-' && v[1] != '-'
		if short && spec.short != "" && strings.ContainsAny(v[1:], spec.short) {
			return true
		}
		if short && spec.listen != "" && strings.ContainsAny(v[1:], spec.listen) {
			return true // waits on purpose
		}
		if spec.ssh && strings.Contains(strings.ToLower(v), "connecttimeout") {
			return true
		}
	}
	return false
}

// reliabilityRemote reports whether an argument names a remote path:
// host:path, host::module, rsync://host/module.
func reliabilityRemote(args []*syntax.Word) bool {
	for _, w := range args {
		v := prefix(w)
		if strings.HasPrefix(v, "-") {
			continue
		}
		if strings.Contains(v, "://") || strings.Contains(v, ":") {
			return true
		}
	}
	return false
}

// reliabilityTmpWithoutCleanup reports the variables assigned a file or a
// directory made by mktemp in a file that sets no trap to remove it: an
// error, set -e or Ctrl-C leaves it behind.
func reliabilityTmpWithoutCleanup(in *inspector) {
	if !in.on("tmp-without-cleanup") {
		return
	}
	type made struct {
		name string
		pos  syntax.Pos
	}
	var temps []made
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil && a.Value != nil && reliabilityRunsMktemp(a.Value) {
			temps = append(temps, made{a.Name.Value, a.Pos()})
		}
		return true
	})
	if len(temps) == 0 {
		return
	}
	actions := reliabilityExitTraps(in)
	reported := map[string]bool{}
	for _, t := range temps {
		if reported[t.name] || reliabilityCleans(actions, t.name) {
			continue
		}
		reported[t.name] = true
		in.add("tmp-without-cleanup", t.pos, 1, t.name+" holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf \"$"+t.name+"\"' EXIT")
	}
}

// reliabilityExitSignals are the traps that run when a script ends,
// whatever the reason: INT or TERM alone miss the normal exit, and RETURN
// misses an exit, set -e or Ctrl-C in the function, which end the script
// without running it.
var reliabilityExitSignals = map[string]bool{"EXIT": true, "0": true, "SIGEXIT": true}

// reliabilityExitTraps returns the code of the traps on exit of a file:
// the text of their action, followed by the source of the functions of
// the file it calls (trap cleanup EXIT).
func reliabilityExitTraps(in *inspector) []string {
	bodies := map[string]string{}
	for _, fn := range funcDecls(in.tree) {
		if fn.Name != nil {
			bodies[fn.Name.Value] = string(in.src[fn.Pos().Offset():fn.End().Offset()])
		}
	}
	var out []string
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) < 3 {
			return true
		}
		if name, _ := static(c.Args[0]); name != "trap" {
			return true
		}
		exit := false
		for _, w := range c.Args[2:] {
			if v, _ := static(w); reliabilityExitSignals[strings.ToUpper(v)] {
				exit = true
			}
		}
		if !exit {
			return true
		}
		action := string(in.src[c.Args[1].Pos().Offset():c.Args[1].End().Offset()])
		if _, ok := static(c.Args[1]); !ok && strings.TrimLeft(prefix(c.Args[1]), "\"'") == "" {
			// trap "$cleanup" EXIT: bashq cannot read the action; give it
			// the benefit of the doubt.
			action += "\nrm"
		}
		for _, word := range strings.FieldsFunc(action, func(r rune) bool {
			return !(r == '_' || r == ':' || r == '-' || r == '.' || unicode.IsLetter(r) || unicode.IsDigit(r))
		}) {
			action += "\n" + bodies[word]
		}
		out = append(out, action)
		return true
	})
	return out
}

var reliabilityRm = regexp.MustCompile(`(^|[^\w-])rm\b`)

// reliabilityCleans reports whether one of the trap actions removes the
// file in a variable: it mentions the variable, or runs rm.
func reliabilityCleans(actions []string, name string) bool {
	mention := regexp.MustCompile(`\$\{?` + regexp.QuoteMeta(name) + `\b`)
	for _, a := range actions {
		if mention.MatchString(a) || reliabilityRm.MatchString(a) {
			return true
		}
	}
	return false
}

// reliabilityRunsMktemp reports whether a word holds a $( … ) that runs
// mktemp.
func reliabilityRunsMktemp(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if name, _ := command(c); name == "mktemp" {
				found = true
			}
		}
		return !found
	})
	return found
}

// reliabilityBackgroundNotWaited reports the commands run in the background
// (cmd &) when nothing after them in the file waits for them: their
// failure goes unnoticed, and the script may end before they do.
func reliabilityBackgroundNotWaited(in *inspector) {
	if !in.on("background-not-waited") {
		return
	}
	// Where the file waits for, disowns or kills its jobs.
	var handled []uint
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
			switch name, _ := static(c.Args[0]); name {
			case "wait", "disown", "kill":
				handled = append(handled, c.Pos().Offset())
			}
		}
		return true
	})
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		s, ok := n.(*syntax.Stmt)
		if !ok || !s.Background || reliabilityDetached(s) {
			return true
		}
		for _, off := range handled {
			if off > s.Pos().Offset() {
				return true
			}
		}
		in.add("background-not-waited", s.Pos(), 1, "command runs in the background and nothing waits for it: its failure goes unnoticed; wait for it, or disown it on purpose")
		return true
	})
}

// reliabilityDetached reports whether a background command detaches on
// purpose: nohup, setsid, daemonize.
func reliabilityDetached(s *syntax.Stmt) bool {
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Args) == 0 {
		return false
	}
	switch name, _ := static(c.Args[0]); name {
	case "nohup", "setsid", "daemonize", "start-stop-daemon":
		return true
	}
	return false
}

// reliabilityWaitWithoutStatus reports the waits whose status nobody reads:
// not in a condition, not followed by a read of $?, in a file without
// errexit. A wait without a pid always returns 0, so it is reported in
// any case, when the file starts background commands.
func reliabilityWaitWithoutStatus(in *inspector) {
	if !in.on("wait-without-status") {
		return
	}
	jobs := false
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		if s, ok := n.(*syntax.Stmt); ok && s.Background {
			jobs = true
		}
		return !jobs
	})
	if !jobs {
		return
	}
	checked := map[*syntax.CallExpr]bool{}
	mark := func(s *syntax.Stmt) {
		if c, ok := s.Cmd.(*syntax.CallExpr); ok {
			checked[c] = true
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			for _, s := range c.Cond {
				mark(s)
			}
		case *syntax.WhileClause:
			for _, s := range c.Cond {
				mark(s)
			}
		case *syntax.BinaryCmd:
			if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
				mark(c.X)
				mark(c.Y)
			}
		}
		// A statement followed by a read of $?.
		for _, list := range reliabilityStmtLists(n) {
			for i, s := range list[:max(len(list)-1, 0)] {
				next := list[i+1]
				if strings.Contains(string(in.src[next.Pos().Offset():next.End().Offset()]), "$?") {
					mark(s)
				}
			}
		}
		return true
	})
	errexit := reliabilityErrexit(in)
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		if name, _ := static(c.Args[0]); name != "wait" {
			return true
		}
		if len(c.Args) == 1 {
			in.add("wait-without-status", c.Pos(), 1, "wait without a pid always returns 0: the failures of the background commands are lost; wait for each pid and check it")
			return true
		}
		if !checked[c] && !errexit {
			in.add("wait-without-status", c.Pos(), 1, "the status of wait is not checked: a failed background command goes unnoticed; use wait \"$pid\" || …, or set -e")
		}
		return true
	})
}

// reliabilityStmtLists returns the lists of statements a node holds.
func reliabilityStmtLists(n syntax.Node) [][]*syntax.Stmt {
	switch c := n.(type) {
	case *syntax.File:
		return [][]*syntax.Stmt{c.Stmts}
	case *syntax.Block:
		return [][]*syntax.Stmt{c.Stmts}
	case *syntax.Subshell:
		return [][]*syntax.Stmt{c.Stmts}
	case *syntax.IfClause:
		return [][]*syntax.Stmt{c.Then}
	case *syntax.WhileClause:
		return [][]*syntax.Stmt{c.Do}
	case *syntax.ForClause:
		return [][]*syntax.Stmt{c.Do}
	case *syntax.CaseItem:
		return [][]*syntax.Stmt{c.Stmts}
	case *syntax.CmdSubst:
		return [][]*syntax.Stmt{c.Stmts}
	}
	return nil
}

// reliabilityErrexit reports whether a file turns errexit on, in its
// shebang or with a set at its top level.
func reliabilityErrexit(in *inspector) bool { return reliabilityShellOptions(in)["errexit"] }

// reliabilityShellOptions returns the options a file turns on, in its
// shebang or with a set at its top level: errexit, nounset, pipefail….
func reliabilityShellOptions(in *inspector) map[string]bool {
	on := map[string]bool{}
	if len(in.lines) > 0 && strings.HasPrefix(in.lines[0], "#!") {
		setOptions(strings.Fields(strings.TrimPrefix(in.lines[0], "#!")), on)
	}
	for _, s := range in.tree.Stmts {
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			continue
		}
		if name, _ := static(c.Args[0]); name != "set" {
			continue
		}
		var args []string
		for _, w := range c.Args[1:] {
			v, _ := static(w)
			args = append(args, v)
		}
		setOptions(args, on)
	}
	return on
}

// reliabilityLibrary reports whether a file is a library, which scripts
// source rather than run: no shebang, at least one function, and no read
// of the script's arguments outside functions. A file without a shebang
// that has no function, or that runs main "$@", is a script run with
// bash x.sh.
func reliabilityLibrary(in *inspector) bool {
	if len(in.lines) > 0 && strings.HasPrefix(in.lines[0], "#!") {
		return false
	}
	if len(in.file.Functions) == 0 {
		return false
	}
	args := false
	for _, s := range in.tree.Stmts {
		syntax.Walk(s, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.FuncDecl:
				return false
			case *syntax.ParamExp:
				if c.Param != nil && (c.Param.Value == "@" || c.Param.Value == "*" || c.Param.Value == "#" || (c.Param.Value >= "1" && c.Param.Value <= "9")) {
					args = true
				}
			}
			return !args
		})
	}
	return !args
}

// reliabilityLibrarySideEffects reports the statements a library runs at
// its top level, when a script sources it.
func reliabilityLibrarySideEffects(in *inspector) {
	if !in.on("library-side-effects") || !reliabilityLibrary(in) {
		return
	}
	for _, s := range in.tree.Stmts {
		name := reliabilityOffender(s)
		if name == "" {
			continue
		}
		effect, ok := reliabilityEffects[name]
		if !ok {
			in.add("library-side-effects", s.Pos(), 1, name+" runs when a script sources this library: a library should only define functions and constants; move it into a function")
			continue
		}
		in.add("library-side-effects", s.Pos(), 1, name+" runs when a script sources this library: it "+effect+" of every script that does; a library should only define functions and constants")
	}
}

// reliabilityExitInLibrary reports exit in the functions of a library:
// called from a script that sourced it, exit ends that script, which
// cannot handle the error. In a subshell, ( … ) or $( … ), exit only ends
// the subshell and is fine.
func reliabilityExitInLibrary(in *inspector) {
	if !in.on("exit-in-library") || !reliabilityLibrary(in) {
		return
	}
	for _, fn := range funcDecls(in.tree) {
		walkBody(fn, true, func(n syntax.Node) bool {
			if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
				if name, _ := static(c.Args[0]); name == "exit" {
					in.add("exit-in-library", c.Pos(), 1, "exit in a library function ends the script that sourced it, which cannot handle the error: return a status instead")
				}
			}
			return true
		})
	}
}

// reliabilityPushdWithoutPopd reports, in each function and in the code
// outside functions, the pushd calls that no popd undoes: the caller is
// left in another directory, and its relative paths break. Code in a
// subshell is not counted: its directory dies with it.
func reliabilityPushdWithoutPopd(in *inspector) {
	if !in.on("pushd-without-popd") {
		return
	}
	check := func(root syntax.Node) {
		var pushds []syntax.Pos
		popds := 0
		syntax.Walk(root, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.FuncDecl:
				return n == root
			case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
				return false
			case *syntax.CallExpr:
				switch name, _ := static(reliabilityFirst(c)); name {
				case "pushd":
					pushds = append(pushds, c.Pos())
				case "popd":
					popds++
				}
			}
			return true
		})
		// The pushds left over are the last ones.
		for _, pos := range pushds[min(popds, len(pushds)):] {
			in.add("pushd-without-popd", pos, 1, "pushd with no popd: the caller is left in another directory; popd before returning, or cd in a subshell")
		}
	}
	for _, fn := range funcDecls(in.tree) {
		check(fn)
	}
	check(in.tree)
}

// reliabilityFirst returns the first word of a call, or nil.
func reliabilityFirst(c *syntax.CallExpr) *syntax.Word {
	if len(c.Args) == 0 {
		return nil
	}
	return c.Args[0]
}

// reliabilityMissingArgCheck reports, once per function, the first
// positional parameter it reads without checking that the caller gave it:
// an empty value then goes on silently (rm -rf "$1/" …).
func reliabilityMissingArgCheck(in *inspector) {
	// With nounset, the shell already stops on a missing argument.
	if !in.on("missing-arg-check") || reliabilityShellOptions(in)["nounset"] {
		return
	}
	for _, fn := range funcDecls(in.tree) {
		if fn.Name == nil {
			continue
		}
		var reads []*syntax.ParamExp
		checked := map[string]bool{}
		all := false // $# or shift: the function looks at its arguments
		tested := func(w *syntax.Word) {
			if w == nil {
				return
			}
			syntax.Walk(w, func(n syntax.Node) bool {
				if p, ok := n.(*syntax.ParamExp); ok && p.Param != nil {
					checked[p.Param.Value] = true
				}
				return true
			})
		}
		walkBody(fn, false, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.ParamExp:
				if c.Param == nil {
					return true
				}
				if c.Param.Value == "#" {
					all = true
				}
				if k, err := strconv.Atoi(c.Param.Value); err == nil && k > 0 {
					if c.Exp != nil && reliabilityGuardOps[c.Exp.Op] {
						checked[c.Param.Value] = true
					}
					reads = append(reads, c)
				}
			case *syntax.UnaryTest:
				if c.Op == syntax.TsEmpStr || c.Op == syntax.TsNempStr {
					if w, ok := c.X.(*syntax.Word); ok {
						tested(w)
					}
				}
			case *syntax.TestClause:
				// [[ $1 ]] is [[ -n $1 ]].
				if w, ok := c.X.(*syntax.Word); ok {
					tested(w)
				}
			case *syntax.CallExpr:
				name, _ := static(reliabilityFirst(c))
				if name == "shift" {
					all = true
				}
				if (name == "[" || name == "test") && len(c.Args) >= 3 {
					for i, w := range c.Args[1 : len(c.Args)-1] {
						if v, _ := static(w); v == "-z" || v == "-n" {
							tested(c.Args[i+2])
						}
					}
					// [ "$1" = "" ], [ "x$1" = "x" ]
					for i := 2; i+1 < len(c.Args); i++ {
						op, _ := static(c.Args[i])
						if op != "=" && op != "==" && op != "!=" {
							continue
						}
						if v, ok := static(c.Args[i+1]); ok && (v == "" || v == "x" || v == "X") {
							tested(c.Args[i-1])
						}
						if v, ok := static(c.Args[i-1]); ok && (v == "" || v == "x" || v == "X") {
							tested(c.Args[i+1])
						}
					}
				}
			case *syntax.BinaryTest:
				// [[ $1 == "" ]]
				switch c.Op {
				case syntax.TsMatch, syntax.TsMatchShort, syntax.TsNoMatch:
					x, _ := c.X.(*syntax.Word)
					y, _ := c.Y.(*syntax.Word)
					if v, ok := static(y); ok && v == "" {
						tested(x)
					}
					if v, ok := static(x); ok && v == "" {
						tested(y)
					}
				}
			}
			return true
		})
		if all {
			continue
		}
		for _, p := range reads {
			if checked[p.Param.Value] {
				continue
			}
			in.add("missing-arg-check", p.Pos(), 1, fmt.Sprintf("%s reads $%s without checking that it was given: an empty value goes on silently; use ${%s:?…}, a default ${%s:-…}, or test $#",
				fn.Name.Value, p.Param.Value, p.Param.Value, p.Param.Value))
			break
		}
	}
}

// reliabilityGuardOps are the expansions that handle a missing value:
// ${1:?…} fails, ${1:-…} defaults, ${1:+…} only uses it when set.
var reliabilityGuardOps = map[syntax.ParExpOperator]bool{
	syntax.ErrorUnset: true, syntax.ErrorUnsetOrNull: true,
	syntax.DefaultUnset: true, syntax.DefaultUnsetOrNull: true,
	syntax.AlternateUnset: true, syntax.AlternateUnsetOrNull: true,
}

// reliabilityBashVersion reports the bash features newer than the version
// a project targets (option target, default 3.2: the bash of macOS).
func reliabilityBashVersion(in *inspector) {
	if !in.on("bash-version") {
		return
	}
	target, ok := reliabilityParseVersion(in.option("bash-version", "target"))
	if !ok {
		return
	}
	why := "raise rules.bash-version.options.target if you no longer support bash " + in.option("bash-version", "target")
	if target[0] < 4 {
		why = "macOS still ships bash 3.2; raise rules.bash-version.options.target if you do not support it"
	}
	report := func(pos syntax.Pos, feature, version string) {
		v, _ := reliabilityParseVersion(version)
		if reliabilityNewer(v, target) {
			in.add("bash-version", pos, 1, fmt.Sprintf("%s needs bash %s, newer than the %s targeted: %s", feature, version, in.option("bash-version", "target"), why))
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			if c.Variant.Value == "export" || c.Variant.Value == "readonly" {
				return true // export -n unexports, since bash 2
			}
			for _, flag := range reliabilityDeclFlags(c) {
				if strings.Contains(flag, "A") {
					report(c.Pos(), c.Variant.Value+" -A (associative array)", "4.0")
				}
				if strings.Contains(flag, "g") {
					report(c.Pos(), c.Variant.Value+" -g", "4.2")
				}
				if strings.Contains(flag, "n") {
					report(c.Pos(), c.Variant.Value+" -n (name reference)", "4.3")
				}
			}
		case *syntax.ParamExp:
			if c.Exp != nil {
				switch c.Exp.Op {
				case syntax.UpperFirst, syntax.UpperAll, syntax.LowerFirst, syntax.LowerAll:
					report(c.Pos(), "${var"+c.Exp.Op.String()+"} (case conversion)", "4.0")
				case syntax.OtherParamOps:
					report(c.Pos(), "${var@…} (transformation)", "4.4")
				}
			}
			if c.Slice != nil && reliabilityNegative(c.Slice.Length) {
				report(c.Pos(), "a negative length in ${var:offset:-length}", "4.2")
			}
			if reliabilityNegative(c.Index) {
				report(c.Pos(), "a negative array index ${array[-1]}", "4.3")
			}
			if c.Param != nil {
				switch c.Param.Value {
				case "EPOCHSECONDS", "EPOCHREALTIME", "BASH_ARGV0":
					report(c.Pos(), "$"+c.Param.Value, "5.0")
				case "SRANDOM":
					report(c.Pos(), "$SRANDOM", "5.1")
				}
			}
		case *syntax.UnaryTest:
			if c.Op == syntax.TsVarSet {
				report(c.OpPos, "[[ -v var ]]", "4.2")
			}
		case *syntax.CallExpr:
			name, args := command(c)
			switch name {
			case "mapfile", "readarray":
				report(c.Pos(), name, "4.0")
			case "wait":
				for _, w := range args {
					if v, _ := static(w); strings.HasPrefix(v, "-") && strings.Contains(v, "n") {
						report(c.Pos(), "wait -n", "4.3")
					}
				}
			case "shopt":
				for _, w := range args {
					if v, _ := static(w); v == "globstar" {
						report(c.Pos(), "shopt globstar (**)", "4.0")
					}
				}
			}
		case *syntax.BinaryCmd:
			if c.Op == syntax.PipeAll {
				report(c.OpPos, "|&", "4.0")
			}
		case *syntax.Redirect:
			if c.Op == syntax.AppAll {
				report(c.OpPos, "&>>", "4.0")
			}
		case *syntax.CaseItem:
			if c.Op == syntax.Fallthrough || c.Op == syntax.Resume {
				report(c.OpPos, c.Op.String()+" in a case", "4.0")
			}
		case *syntax.CoprocClause:
			report(c.Pos(), "coproc", "4.0")
		case *syntax.Lit:
			if reliabilityBraceStep.MatchString(c.Value) {
				report(c.Pos(), "a brace expansion with a step ({1..9..2})", "4.0")
			}
		}
		return true
	})
}

// reliabilityNegative reports whether an arithmetic expression is a
// negative constant: -1, - 1.
func reliabilityNegative(x syntax.ArithmExpr) bool {
	switch a := x.(type) {
	case *syntax.UnaryArithm:
		return a.Op == syntax.Minus && !a.Post
	case *syntax.Word:
		return strings.HasPrefix(a.Lit(), "-")
	}
	return false
}

// reliabilityBraceStep matches {from..to..step}.
var reliabilityBraceStep = regexp.MustCompile(`\{[^{}\s]*\.\.[^{}\s]*\.\.[^{}\s]*\}`)

// reliabilityDeclFlags returns the option arguments of a declaration:
// declare -A, local -rn.
func reliabilityDeclFlags(c *syntax.DeclClause) []string {
	var out []string
	for _, a := range c.Args {
		if a.Naked && a.Name == nil {
			if v, ok := static(a.Value); ok && strings.HasPrefix(v, "-") {
				out = append(out, v)
			}
		}
	}
	return out
}

// reliabilityParseVersion parses "major.minor" (or "major").
func reliabilityParseVersion(s string) ([2]int, bool) {
	major, minor, _ := strings.Cut(strings.TrimSpace(s), ".")
	m, err := strconv.Atoi(major)
	if err != nil {
		return [2]int{}, false
	}
	n := 0
	if minor != "" {
		if n, err = strconv.Atoi(minor); err != nil {
			return [2]int{}, false
		}
	}
	return [2]int{m, n}, true
}

// reliabilityNewer reports whether version a is newer than b.
func reliabilityNewer(a, b [2]int) bool {
	return a[0] > b[0] || (a[0] == b[0] && a[1] > b[1])
}

// reliabilityMissingUsage reports a script (a file with a shebang) that
// takes arguments, at its top level or in its main function ($1, $#,
// shift, getopts), and says nowhere how to call it: no usage, no -h or
// --help.
func reliabilityMissingUsage(in *inspector) {
	if !in.on("missing-usage") || len(in.lines) == 0 || !strings.HasPrefix(in.lines[0], "#!") {
		return
	}
	takes, help := false, false
	// getopts 'vh' handles -h. A wrapper that hands "$@" to exec leaves
	// the usage to the program it runs.
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 1 {
			switch name, _ := static(c.Args[0]); name {
			case "getopts":
				if spec, _ := static(c.Args[1]); strings.Contains(spec, "h") {
					help = true
				}
			case "exec":
				for _, w := range c.Args[1:] {
					if strings.Contains(string(in.src[w.Pos().Offset():w.End().Offset()]), "$@") {
						help = true
					}
				}
			}
		}
		return !help
	})
	visit := func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.ParamExp:
			if c.Param != nil {
				if k, err := strconv.Atoi(c.Param.Value); (err == nil && k > 0) || c.Param.Value == "#" {
					takes = true
				}
			}
		case *syntax.CallExpr:
			if name, _ := static(reliabilityFirst(c)); name == "getopts" || name == "shift" {
				takes = true
			}
		}
		return !takes
	}
	for _, s := range in.tree.Stmts {
		syntax.Walk(s, visit)
	}
	for _, fn := range funcDecls(in.tree) {
		if fn.Name != nil && fn.Name.Value == "main" {
			walkBody(fn, false, visit)
		}
	}
	if !takes || help || reliabilityUsage.Match(in.src) {
		return
	}
	in.addFile("missing-usage", 1, "script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments")
}

// reliabilityUsage matches a usage message or help option.
var reliabilityUsage = regexp.MustCompile(`(?i)usage|--help|(^|[\s'"(|])-h([\s'")|]|$)`)

// reliabilityRetryWithoutBackoff reports the sleeps of constant duration in
// retry loops: loops that run until a command succeeds (until cmd, or a
// break inside). Each try then comes as fast as the last, which keeps
// hammering a service that is struggling. A sleep whose duration is an
// expansion ($((attempt * 2)), "$delay") is taken as a backoff. A loop
// with no break and a test as condition (while [[ $i -lt 5 ]]) paces
// work, it does not retry, and is not reported.
func reliabilityRetryWithoutBackoff(in *inspector) {
	if !in.on("retry-without-backoff") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		var cond, body []*syntax.Stmt
		until := false
		switch c := n.(type) {
		case *syntax.WhileClause:
			cond, body, until = c.Cond, c.Do, c.Until
		case *syntax.ForClause:
			body = c.Do
		default:
			return true
		}
		var sleeps []*syntax.CallExpr
		breaks := false
		for _, s := range body {
			syntax.Walk(s, func(n syntax.Node) bool {
				switch c := n.(type) {
				case *syntax.WhileClause, *syntax.ForClause, *syntax.FuncDecl:
					return false // their own loops
				case *syntax.CallExpr:
					switch name, args := command(c); name {
					case "break":
						breaks = true
					case "sleep":
						if len(args) == 1 {
							if v, ok := static(args[0]); ok && reliabilityDuration.MatchString(v) {
								sleeps = append(sleeps, c)
							}
						}
					}
				}
				return true
			})
		}
		retry := breaks || (until && len(cond) == 1 && !reliabilityIsTest(cond[0]))
		if !retry {
			return true
		}
		for _, c := range sleeps {
			v, _ := static(c.Args[len(c.Args)-1])
			in.add("retry-without-backoff", c.Pos(), 1, "retry waits a constant "+v+" between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt))")
		}
		return true
	})
}

// reliabilityIsTest reports whether a statement is a test ([[ ]], (( )),
// [ ], test) rather than a command that does something.
func reliabilityIsTest(s *syntax.Stmt) bool {
	switch c := s.Cmd.(type) {
	case *syntax.TestClause, *syntax.ArithmCmd:
		return true
	case *syntax.CallExpr:
		name, _ := static(reliabilityFirst(c))
		return name == "[" || name == "test"
	}
	return false
}

// reliabilityDuration matches a sleep duration: 2, 0.5, 2s, 1m.
var reliabilityDuration = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?[smhd]?$`)

// reliabilityEffects say what the commands that change the shell do to
// the script that sources a library.
var reliabilityEffects = map[string]string{
	"set":   "changes the shell options",
	"shopt": "changes the shell options",
	"cd":    "changes the directory",
	"trap":  "replaces the traps",
	"exit":  "ends the run",
	"umask": "changes the file mode mask",
}

// reliabilityLibraryOK are the commands a library may run at its top level:
// load other libraries, set defaults (: "${X:=1}"), leave early (an include
// guard's return).
var reliabilityLibraryOK = map[string]bool{"source": true, ".": true, ":": true, "return": true, "true": true}

// reliabilityOffender returns the command a top-level statement of a
// library runs, "" when it only defines: functions, assignments,
// declarations, tests, and the include guard.
func reliabilityOffender(s *syntax.Stmt) string {
	switch c := s.Cmd.(type) {
	case *syntax.FuncDecl, *syntax.DeclClause, *syntax.TestClause, *syntax.ArithmCmd, nil:
		return ""
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			return ""
		}
		name, ok := static(c.Args[0])
		if !ok {
			return "a command"
		}
		if reliabilityLibraryOK[name] || name == "[" || name == "test" {
			return ""
		}
		return name
	case *syntax.BinaryCmd:
		if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
			// Name the command whose effect on the script is known, the
			// exit of command -v jq || exit 0, before a plain command.
			x, y := reliabilityOffender(c.X), reliabilityOffender(c.Y)
			if _, known := reliabilityEffects[x]; x == "" || !known && reliabilityEffects[y] != "" {
				return y
			}
			return x
		}
	case *syntax.IfClause:
		for e := c; e != nil; e = e.Else {
			for _, list := range [][]*syntax.Stmt{e.Cond, e.Then} {
				for _, st := range list {
					if name := reliabilityOffender(st); name != "" {
						return name
					}
				}
			}
		}
		return ""
	case *syntax.Block:
		for _, st := range c.Stmts {
			if name := reliabilityOffender(st); name != "" {
				return name
			}
		}
		return ""
	}
	return "code"
}
