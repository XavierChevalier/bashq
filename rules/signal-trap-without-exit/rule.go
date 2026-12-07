package signaltrapwithoutexit

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "signal-trap-without-exit",
		Summary:        "an INT or TERM trap does not exit: the script goes on after Ctrl-C",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(signalTrapWithoutExit)
}

// signalTrapWithoutExit reports the traps that set a handler on INT or TERM
// when the handler does not end the script. Once a signal has a handler, it
// no longer kills the script: bash runs the handler, then goes on with the
// next command. trap cleanup EXIT INT TERM, with a cleanup that only
// removes files, makes Ctrl-C remove the files, then the script carries on
// without them.
//
// Only a handler bashq can read in full is reported: a string, or functions
// of the file, which it follows into the functions they call. A handler
// that exits, may exit, re-raises or passes the signal on with kill, sets a
// flag the script reads, or only prints a message is not reported; nor is
// a trap in a subshell, or one that the traps right after it replace.
func signalTrapWithoutExit(in *check.Inspector) {
	if !in.On("signal-trap-without-exit") {
		return
	}
	funcs := map[string][]*syntax.FuncDecl{}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name != nil {
			funcs[fn.Name.Value] = append(funcs[fn.Name.Value], fn)
		}
	}
	replaced := signalTrapWithoutExitReplaced(in.Tree)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst, *syntax.CoprocClause:
			// The trap would be the subshell's.
			return false
		case *syntax.Stmt:
			return !x.Background && !x.Coprocess && !x.Disown
		case *syntax.BinaryCmd:
			return x.Op != syntax.Pipe && x.Op != syntax.PipeAll
		case *syntax.CallExpr:
			action, signals, ok := signalTrapWithoutExitParse(x)
			if !ok || action == nil {
				return true
			}
			if v, ok := check.Static(action); ok && (v == "" || v == "-") {
				return true // ignored, or reset
			}
			signal := signalTrapWithoutExitSignal(signals, replaced[x])
			if signal == "" {
				return true
			}
			h := signalTrapWithoutExitHandler{funcs: funcs, seen: map[*syntax.FuncDecl]bool{}}
			if h.reads(in.Src, action); h.acts && !h.stops {
				in.Add("signal-trap-without-exit", x.Pos(), 1, signalTrapWithoutExitMessages[signal])
			}
		}
		return true
	})
}

// signalTrapWithoutExitMessages are the messages of the rule, by the signal
// they name: INT when the trap has it, TERM otherwise. The status suggested
// is the one of a script the signal kills: 128 + its number.
var signalTrapWithoutExitMessages = map[string]string{
	"INT":  "the handler of INT does not exit: after Ctrl-C the script goes on; trap the cleanup on EXIT only, or end the handler with exit 130",
	"TERM": "the handler of TERM does not exit: after kill the script goes on; trap the cleanup on EXIT only, or end the handler with exit 143",
}

// signalTrapWithoutExitNumbers are the signals bash also takes by number.
var signalTrapWithoutExitNumbers = map[string]string{"1": "HUP", "2": "INT", "3": "QUIT", "15": "TERM"}

// signalTrapWithoutExitParse reads a call to trap: its action, nil when it
// resets its signals (trap INT, trap 2 15), and the signals it names, as
// bash reads them: INT for int, SIGINT or 2. A signal in a variable is left
// out. ok is false for anything but a trap that sets or resets: trap -p.
func signalTrapWithoutExitParse(c *syntax.CallExpr) (action *syntax.Word, signals []string, ok bool) {
	if len(c.Args) < 2 {
		return nil, nil, false
	}
	if name, _ := check.Static(c.Args[0]); name != "trap" {
		return nil, nil, false
	}
	args := c.Args[1:]
	if v, ok := check.Static(args[0]); ok && strings.HasPrefix(v, "-") && v != "-" {
		if v != "--" {
			return nil, nil, false // -p, -l, -P
		}
		args = args[1:]
	}
	if len(args) == 0 {
		return nil, nil, false
	}
	if len(args) > 1 {
		action = args[0]
		args = args[1:]
		// A number first resets every operand: trap 2 15.
		if v, ok := check.Static(action); ok && v != "" && strings.Trim(v, "0123456789") == "" {
			action, args = nil, append([]*syntax.Word{action}, args...)
		}
	}
	for _, w := range args {
		v, ok := check.Static(w)
		if !ok {
			continue
		}
		v = strings.TrimPrefix(strings.ToUpper(v), "SIG")
		if name, ok := signalTrapWithoutExitNumbers[v]; ok {
			v = name
		}
		signals = append(signals, v)
	}
	return action, signals, true
}

// signalTrapWithoutExitSignal returns the signal a trap is reported on:
// INT when it names it, else TERM, unless a later trap replaces it. HUP
// alone is not: a long-running script traps it to reload its settings and
// go on, on purpose. QUIT is not either: bash ignores it, and goes on with
// or without a handler.
func signalTrapWithoutExitSignal(signals []string, replaced map[string]bool) string {
	for _, want := range []string{"INT", "TERM"} {
		for _, s := range signals {
			if s == want && !replaced[s] {
				return s
			}
		}
	}
	return ""
}

// signalTrapWithoutExitReplaced returns, for each trap of the tree, the
// signals that the traps right after it, with no other command in between,
// set or reset again: trap cleanup EXIT INT TERM, then trap 'exit 130'
// INT. The handler of the first one never runs, and trap-overwritten is
// about it.
func signalTrapWithoutExitReplaced(tree *syntax.File) map[*syntax.CallExpr]map[string]bool {
	out := map[*syntax.CallExpr]map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		for _, list := range check.ReliabilityStmtLists(n) {
			later := map[string]bool{}
			for i := len(list) - 1; i >= 0; i-- {
				c, ok := list[i].Cmd.(*syntax.CallExpr)
				var signals []string
				if ok {
					_, signals, ok = signalTrapWithoutExitParse(c)
				}
				if !ok {
					later = map[string]bool{}
					continue
				}
				seen := map[string]bool{}
				for s := range later {
					seen[s] = true
				}
				out[c] = seen
				for _, s := range signals {
					later[s] = true
				}
			}
		}
		return true
	})
	return out
}

// signalTrapWithoutExitStops are the commands that end the script, may end
// it, cannot be read, or change what the script does next: exit and exec;
// kill, which re-raises the signal (trap - INT; kill -INT $$) or passes it
// on to the processes the script waits for; return, break and continue;
// and the builtins that set a variable the script may read, a flag.
var signalTrapWithoutExitStops = map[string]bool{
	"exit": true, "logout": true, "exec": true, "kill": true, "pkill": true, "killall": true,
	"return": true, "break": true, "continue": true,
	"eval": true, "source": true, ".": true, "builtin": true, "enable": true, "fc": true, "suspend": true,
	"read": true, "unset": true, "mapfile": true, "readarray": true, "getopts": true, "let": true,
	"export": true, "readonly": true, "declare": true, "typeset": true, "local": true, "alias": true,
}

// signalTrapWithoutExitPrints are the commands that change nothing when
// the script goes on: a handler made of them only, trap 'echo stopped' INT
// or trap : INT, may ignore Ctrl-C on purpose.
var signalTrapWithoutExitPrints = map[string]bool{
	"echo": true, "printf": true, "logger": true, ":": true, "true": true, "false": true,
	"trap": true, "set": true, "shopt": true, "test": true, "[": true, "type": true, "hash": true,
	"jobs": true, "wait": true, "sleep": true, "date": true, "times": true, "caller": true, "shift": true,
}

// signalTrapWithoutExitKnown are the commands that act and cannot end the
// script: builtins, and the programs a cleanup runs. Any other name may be
// a function of another file, die or log::fatal, which exits: a handler
// that calls one is not reported.
var signalTrapWithoutExitKnown = map[string]bool{
	"cd": true, "pushd": true, "popd": true, "dirs": true, "umask": true, "ulimit": true, "disown": true,
	"rm": true, "rmdir": true, "unlink": true, "mv": true, "cp": true, "ln": true, "mkdir": true,
	"touch": true, "cat": true, "tee": true, "chmod": true, "chown": true, "chgrp": true, "find": true,
	"xargs": true, "sed": true, "grep": true, "sort": true, "head": true, "tail": true, "shred": true,
	"stty": true, "tput": true, "mount": true, "umount": true, "fusermount": true, "sync": true,
	"losetup": true, "ip": true, "iptables": true, "systemctl": true, "rsync": true, "tar": true,
	"docker": true, "docker-compose": true, "podman": true, "kubectl": true, "helm": true,
	"git": true, "ssh": true, "scp": true, "curl": true, "wget": true, "make": true,
}

// signalTrapWithoutExitHandler follows the code of a handler: the string
// of the trap, and the functions of the file it calls, each one once.
type signalTrapWithoutExitHandler struct {
	funcs map[string][]*syntax.FuncDecl
	seen  map[*syntax.FuncDecl]bool
	// acts: the handler runs a command that changes something, rm, docker.
	acts bool
	// stops: the handler ends the script, may end it, sets a flag, or
	// cannot be read.
	stops bool
}

// reads parses the action of a trap and follows its code.
func (h *signalTrapWithoutExitHandler) reads(src []byte, action *syntax.Word) {
	code, ok := signalTrapWithoutExitCode(src, action)
	if !ok {
		h.stops = true
		return
	}
	tree, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(code), "")
	if err != nil {
		h.stops = true
		return
	}
	h.walk(tree, nil)
}

// walk follows the code of a handler, in the function fn or in the string
// of the trap (fn nil). Code in a subshell or in the background cannot end
// the script and changes none of its variables: it is skipped.
func (h *signalTrapWithoutExitHandler) walk(root syntax.Node, fn *syntax.FuncDecl) {
	locals := signalTrapWithoutExitLocals(fn)
	syntax.Walk(root, func(n syntax.Node) bool {
		if h.stops {
			return false
		}
		switch x := n.(type) {
		case *syntax.FuncDecl, *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst, *syntax.CoprocClause:
			return false
		case *syntax.Stmt:
			return !x.Background && !x.Coprocess && !x.Disown
		case *syntax.DeclClause:
			if !signalTrapWithoutExitLocal(x, fn != nil) {
				h.stops = true // export, readonly, declare -g: a flag
			}
		case *syntax.LetClause:
			h.stops = true
		case *syntax.BinaryArithm:
			if signalTrapWithoutExitAssigns[x.Op] {
				h.stops = true // (( stop = 1 ))
			}
		case *syntax.UnaryArithm:
			if x.Op == syntax.Inc || x.Op == syntax.Dec {
				h.stops = true
			}
		case *syntax.CallExpr:
			h.call(x, locals)
		}
		return !h.stops
	})
}

// signalTrapWithoutExitAssigns are the arithmetic operators that assign.
var signalTrapWithoutExitAssigns = map[syntax.BinAritOperator]bool{
	syntax.Assgn: true, syntax.AddAssgn: true, syntax.SubAssgn: true, syntax.MulAssgn: true,
	syntax.QuoAssgn: true, syntax.RemAssgn: true, syntax.AndAssgn: true, syntax.OrAssgn: true,
	syntax.XorAssgn: true, syntax.ShlAssgn: true, syntax.ShrAssgn: true, syntax.AndBoolAssgn: true,
	syntax.OrBoolAssgn: true, syntax.XorBoolAssgn: true, syntax.PowAssgn: true,
}

// call classifies one command of a handler.
func (h *signalTrapWithoutExitHandler) call(c *syntax.CallExpr, locals map[string]bool) {
	if len(c.Args) == 0 {
		// stop=1: a flag the script reads, to stop on its own terms.
		for _, a := range c.Assigns {
			if a.Name == nil || !locals[a.Name.Value] {
				h.stops = true
			}
		}
		return
	}
	first, ok := check.Static(c.Args[0])
	if !ok {
		h.stops = true // "$on_exit"
		return
	}
	if first == "exec" {
		// exec cmd replaces the script; exec >&2 only redirects.
		if len(c.Args) > 1 {
			h.stops = true
		}
		return
	}
	name, args := check.Command(c)
	switch {
	case name == "":
		h.stops = true
	case strings.Contains(first, "/"):
		h.acts = true // a program: ./teardown.sh
	case len(h.funcs[name]) > 0:
		for _, fn := range h.funcs[name] {
			if !h.seen[fn] {
				h.seen[fn] = true
				h.walk(fn.Body, fn)
			}
		}
	case signalTrapWithoutExitStops[name]:
		h.stops = true
	case name == "printf" && signalTrapWithoutExitPrintfV(args):
		h.stops = true // printf -v stop 1
	case signalTrapWithoutExitPrints[name]:
	case signalTrapWithoutExitKnown[name]:
		h.acts = true
	default:
		h.stops = true // die, log::fatal: may be a function that exits
	}
}

// signalTrapWithoutExitPrintfV reports whether printf assigns a variable.
func signalTrapWithoutExitPrintfV(args []*syntax.Word) bool {
	for _, w := range args {
		if strings.HasPrefix(check.Prefix(w), "-v") {
			return true
		}
	}
	return false
}

// signalTrapWithoutExitLocals returns the variables a function declares
// local: assigning them sets no flag.
func signalTrapWithoutExitLocals(fn *syntax.FuncDecl) map[string]bool {
	locals := map[string]bool{}
	if fn == nil {
		return locals
	}
	check.WalkBody(fn, false, func(n syntax.Node) bool {
		if d, ok := n.(*syntax.DeclClause); ok && signalTrapWithoutExitLocal(d, true) {
			for _, a := range d.Args {
				if a.Name != nil {
					locals[a.Name.Value] = true
				}
			}
		}
		return true
	})
	return locals
}

// signalTrapWithoutExitLocal reports whether a declaration makes local
// variables: local, or declare and typeset without -g in a function.
func signalTrapWithoutExitLocal(d *syntax.DeclClause, inFunction bool) bool {
	switch d.Variant.Value {
	case "local":
		return true
	case "declare", "typeset":
		if !inFunction {
			return false
		}
		for _, a := range d.Args {
			if v := check.Prefix(a.Value); a.Name == nil && a.Value != nil && strings.HasPrefix(v, "-") && strings.Contains(v, "g") {
				return false
			}
		}
		return true
	}
	return false
}

// signalTrapWithoutExitCode returns the code of a trap's action, as bash
// reads it when the signal comes: the text of the string, unquoted, with
// its expansions written back as they are ("rm -f $tmp" gives rm -f $tmp,
// a variable in place of a command cannot be read). A command
// substitution, whose output is code bashq cannot see, gives ok false.
func signalTrapWithoutExitCode(src []byte, w *syntax.Word) (string, bool) {
	var b strings.Builder
	text := func(n syntax.Node) string { return string(src[n.Pos().Offset():n.End().Offset()]) }
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.ParamExp:
			b.WriteString(text(p))
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				switch q := inner.(type) {
				case *syntax.Lit:
					b.WriteString(signalTrapWithoutExitUnescape.Replace(q.Value))
				case *syntax.ParamExp, *syntax.ArithmExp:
					b.WriteString(text(q))
				default:
					return "", false
				}
			}
		default:
			return "", false
		}
	}
	return b.String(), true
}

// signalTrapWithoutExitUnescape removes the backslashes of a double-quoted
// string.
var signalTrapWithoutExitUnescape = strings.NewReplacer(`\"`, `"`, `\\`, `\`, `\$`, `$`, "\\`", "`", "\\\n", "")
