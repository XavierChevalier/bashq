package exitinsubshell

import (
	"slices"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "exit-in-subshell",
		Summary:        "exit or return in a pipeline, ( … ) or $( … ) only leaves the subshell",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(exitInSubshell)
}

// exitInSubshellKind is the kind of subshell an exit or a return ends.
type exitInSubshellKind int

const (
	exitInSubshellStage     exitInSubshellKind = iota // a stage of a pipeline
	exitInSubshellParens                              // ( … )
	exitInSubshellCmdSubst                            // $( … )
	exitInSubshellProcSubst                           // <( … ), >( … )
)

// exitInSubshellBoundary is a subshell: its kind, and the node that runs
// it (the stage's *syntax.Stmt, or the *Subshell, *CmdSubst, *ProcSubst).
type exitInSubshellBoundary struct {
	kind exitInSubshellKind
	node syntax.Node
}

// exitInSubshellFile holds what the rule reads once per file.
type exitInSubshellFile struct {
	in     *check.Inspector
	parent map[syntax.Node]syntax.Node
	// calls are the calls of each function name, for an exit at the end
	// of a function: its status becomes the function's.
	calls map[string][]*syntax.CallExpr
	// The options set anywhere in the file: when in doubt, they are on.
	errexit, pipefail, lastpipe, inheritErrexit bool
}

// exitInSubshell reports an exit or a return that only ends the subshell
// it runs in, a stage of a pipeline, ( … ), $( … ) or <( … ), when the
// script, or the function, goes on after it: the status is neither
// carried out (the end of the script or of the function, set -e, a
// plain assignment) nor tested (if, ||, &&, !, $? on the next line).
func exitInSubshell(in *check.Inspector) {
	if !in.On("exit-in-subshell") {
		return
	}
	f := exitInSubshellRead(in)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		name, _ := check.Static(c.Args[0])
		if name != "exit" && name != "return" {
			return true
		}
		if msg := f.check(c, name); msg != "" {
			in.Add("exit-in-subshell", c.Pos(), 1, msg)
		}
		return true
	})
}

// exitInSubshellRead builds the parent of every node, the calls of every
// function name and the shell options of the file.
func exitInSubshellRead(in *check.Inspector) *exitInSubshellFile {
	f := &exitInSubshellFile{in: in, parent: map[syntax.Node]syntax.Node{}, calls: map[string][]*syntax.CallExpr{}}
	opts := check.ReliabilityShellOptions(in)
	f.errexit, f.pipefail = opts["errexit"], opts["pipefail"]
	var stack []syntax.Node
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			f.parent[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
			f.record(c)
		}
		return true
	})
	return f
}

// record notes a call: of a function, or a set or shopt that turns on an
// option the rule reads.
func (f *exitInSubshellFile) record(c *syntax.CallExpr) {
	name, ok := check.Static(c.Args[0])
	if !ok {
		return
	}
	f.calls[name] = append(f.calls[name], c)
	var args []string
	for _, w := range c.Args[1:] {
		v, _ := check.Static(w)
		args = append(args, v)
	}
	switch name {
	case "set":
		on := map[string]bool{}
		check.SetOptions(args, on)
		f.errexit = f.errexit || on["errexit"]
		f.pipefail = f.pipefail || on["pipefail"]
	case "shopt":
		set := false
		for _, a := range args {
			if strings.HasPrefix(a, "-") {
				set = set || strings.Contains(a, "s")
				continue
			}
			f.lastpipe = f.lastpipe || (set && a == "lastpipe")
			f.inheritErrexit = f.inheritErrexit || (set && a == "inherit_errexit")
		}
	}
}

// check returns the message for an exit or a return, "" when it is fine.
func (f *exitInSubshellFile) check(c *syntax.CallExpr, name string) string {
	st, ok := f.parent[c].(*syntax.Stmt)
	if !ok || f.async(st) {
		return ""
	}
	// ( exit 3 ) alone sets $? on purpose.
	if sub, ok := f.parent[st].(*syntax.Subshell); ok && len(sub.Stmts) == 1 {
		return ""
	}
	b, ok := f.boundary(st)
	if !ok {
		return ""
	}
	// The author wrote ( … ), $( … ) and <( … ) as subshells: an exit
	// that skips the rest of one, ( cd "$dir" || exit; make ), does what it
	// says. One with nothing left to skip only sets the status, and must be
	// meant for the script. A pipe makes its stages subshells unwritten.
	if sub := f.explicit(b); name == "exit" && sub != nil && !f.terminal(st, sub) {
		return ""
	}
	var fn *syntax.FuncDecl
	if name == "return" {
		// At the top level, (return 0 2>/dev/null) tells whether the file is
		// sourced: only a return in a function is checked.
		if fn = f.function(b.node); fn == nil || fn.Name == nil {
			return ""
		}
	}
	zero := false
	if len(c.Args) > 1 {
		v, _ := check.Static(c.Args[1])
		zero = v == "0"
	}
	if f.ends(b, zero, false, name == "exit", 0) {
		return ""
	}
	return f.message(b, name, fn)
}

// terminal reports whether a statement is the last one its subshell runs:
// the last of the subshell, through the ends of blocks, branches and the
// right of && and ||, not in a loop.
func (f *exitInSubshellFile) terminal(st *syntax.Stmt, sub syntax.Node) bool {
	for {
		switch p := f.parent[st].(type) {
		case *syntax.Subshell:
			return p == sub && exitInSubshellLast(p.Stmts, st)
		case *syntax.CmdSubst:
			return p == sub && exitInSubshellLast(p.Stmts, st)
		case *syntax.ProcSubst:
			return p == sub && exitInSubshellLast(p.Stmts, st)
		case *syntax.Block:
			if !exitInSubshellLast(p.Stmts, st) {
				return false
			}
			st = f.parent[p].(*syntax.Stmt)
		case *syntax.IfClause:
			if !exitInSubshellLast(p.Then, st) {
				return false
			}
			st = f.stmt(p)
		case *syntax.CaseItem:
			if !exitInSubshellLast(p.Stmts, st) {
				return false
			}
			st = f.stmt(p)
		case *syntax.BinaryCmd:
			if (p.Op != syntax.AndStmt && p.Op != syntax.OrStmt) || st != p.Y {
				return false
			}
			st = f.parent[p].(*syntax.Stmt)
		case *syntax.TimeClause:
			st = f.parent[p].(*syntax.Stmt)
		default:
			return false
		}
	}
}

// async reports whether a statement runs in the background, where its
// status is only seen by wait: cmd &, coproc.
func (f *exitInSubshellFile) async(n syntax.Node) bool {
	for ; n != nil; n = f.parent[n] {
		switch x := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.CoprocClause:
			return true
		case *syntax.Stmt:
			if x.Background {
				return true
			}
		}
	}
	return false
}

// boundary returns the innermost subshell a node runs in, short of the
// function that holds it: false when it runs in the shell of the script.
// With lastpipe, the last stage of a pipeline runs in the shell itself.
func (f *exitInSubshellFile) boundary(n syntax.Node) (exitInSubshellBoundary, bool) {
	for {
		p := f.parent[n]
		switch x := p.(type) {
		case nil, *syntax.FuncDecl:
			return exitInSubshellBoundary{}, false
		case *syntax.Subshell:
			if st, ok := f.parent[x].(*syntax.Stmt); ok && f.stage(st) {
				return exitInSubshellBoundary{exitInSubshellStage, st}, true
			}
			return exitInSubshellBoundary{exitInSubshellParens, x}, true
		case *syntax.CmdSubst:
			// mksh's ${ …;} runs in the shell itself.
			if !x.TempFile && !x.ReplyVar {
				return exitInSubshellBoundary{exitInSubshellCmdSubst, x}, true
			}
		case *syntax.ProcSubst:
			return exitInSubshellBoundary{exitInSubshellProcSubst, x}, true
		case *syntax.BinaryCmd:
			if st := n.(*syntax.Stmt); exitInSubshellPipe(x) && !(f.lastpipe && f.lastStage(st)) {
				return exitInSubshellBoundary{exitInSubshellStage, st}, true
			}
		}
		n = p
	}
}

// function returns the function a node is in, nil at the top level.
func (f *exitInSubshellFile) function(n syntax.Node) *syntax.FuncDecl {
	for ; n != nil; n = f.parent[n] {
		if fn, ok := n.(*syntax.FuncDecl); ok {
			return fn
		}
	}
	return nil
}

// ends reports whether the script (exit) or the function (return) ends,
// or tests the status, when the subshell b ends: zero is a status of 0,
// lost a status that is not the one of the exit.
func (f *exitInSubshellFile) ends(b exitInSubshellBoundary, zero, lost, isExit bool, depth int) bool {
	// exit 0 in ( … ), $( … ) or <( … ) leaves it early, on success.
	if zero && isExit && f.explicit(b) != nil {
		return true
	}
	var st *syntax.Stmt
	switch b.kind {
	case exitInSubshellStage:
		st = b.node.(*syntax.Stmt)
	case exitInSubshellParens:
		st = f.parent[b.node].(*syntax.Stmt)
	case exitInSubshellCmdSubst:
		st = f.stmt(b.node)
		lost = lost || !f.assignedAlone(b.node.(*syntax.CmdSubst), st)
	case exitInSubshellProcSubst:
		st, lost = f.stmt(b.node), true
	}
	return f.stops(st, zero, lost, isExit, depth)
}

// explicit returns the node of a subshell written as one: ( … ), $( … ),
// <( … ), a stage written ( … ); nil for a stage made a subshell by the
// pipe alone.
func (f *exitInSubshellFile) explicit(b exitInSubshellBoundary) syntax.Node {
	if b.kind != exitInSubshellStage {
		return b.node
	}
	if sub, ok := b.node.(*syntax.Stmt).Cmd.(*syntax.Subshell); ok {
		return sub
	}
	return nil
}

// stops follows the status of a statement up to where it is tested, or
// to the end of the script or the function. It reports whether the
// target ends with it, or the status is tested.
func (f *exitInSubshellFile) stops(st *syntax.Stmt, zero, lost, isExit bool, depth int) bool {
	for {
		if st.Background {
			return true
		}
		if st.Negated && !lost {
			return true
		}
		switch p := f.parent[st].(type) {
		case *syntax.BinaryCmd:
			switch {
			case exitInSubshellPipe(p):
				// Without pipefail, the status of a pipeline is its last stage's.
				if !f.lastStage(st) && (zero || !f.pipefail) {
					lost = true
				}
				st = f.pipeline(p)
				continue
			case st == p.X && !lost && !(zero && p.Op == syntax.OrStmt):
				return true
			}
			st = f.parent[p].(*syntax.Stmt)
		case *syntax.Block:
			if !exitInSubshellLast(p.Stmts, st) {
				return f.mid(st, p.Stmts, zero, lost, isExit, depth)
			}
			st = f.parent[p].(*syntax.Stmt)
		case *syntax.IfClause:
			if slices.Contains(p.Cond, st) {
				return !lost || f.mid(st, p.Cond, zero, lost, isExit, depth)
			}
			if !exitInSubshellLast(p.Then, st) {
				return f.mid(st, p.Then, zero, lost, isExit, depth)
			}
			st = f.stmt(p)
		case *syntax.WhileClause:
			if slices.Contains(p.Cond, st) {
				return !lost || f.mid(st, p.Cond, zero, lost, isExit, depth)
			}
			return f.mid(st, p.Do, zero, lost, isExit, depth)
		case *syntax.ForClause:
			return f.mid(st, p.Do, zero, lost, isExit, depth)
		case *syntax.CaseItem:
			if !exitInSubshellLast(p.Stmts, st) {
				return f.mid(st, p.Stmts, zero, lost, isExit, depth)
			}
			st = f.stmt(p)
		case *syntax.Subshell:
			if !exitInSubshellLast(p.Stmts, st) {
				return f.mid(st, p.Stmts, zero, lost, isExit, depth)
			}
			b, _ := f.boundary(st)
			return f.ends(b, zero, lost, isExit, depth)
		case *syntax.CmdSubst:
			if !exitInSubshellLast(p.Stmts, st) {
				return f.mid(st, p.Stmts, zero, lost, isExit, depth)
			}
			if p.TempFile || p.ReplyVar {
				st = f.stmt(p)
				continue
			}
			return f.ends(exitInSubshellBoundary{exitInSubshellCmdSubst, p}, zero, lost, isExit, depth)
		case *syntax.ProcSubst:
			if !exitInSubshellLast(p.Stmts, st) {
				return f.mid(st, p.Stmts, zero, lost, isExit, depth)
			}
			return f.ends(exitInSubshellBoundary{exitInSubshellProcSubst, p}, zero, lost, isExit, depth)
		case *syntax.File:
			if !exitInSubshellLast(p.Stmts, st) {
				return f.mid(st, p.Stmts, zero, lost, isExit, depth)
			}
			return isExit
		case *syntax.FuncDecl:
			// The function returns the status: for a return, done.
			return !isExit || f.called(p, zero, lost, depth)
		case *syntax.TimeClause:
			st = f.parent[p].(*syntax.Stmt)
		default:
			return true
		}
	}
}

// mid reports whether the status of a statement that other commands
// follow stops the script or is read: $? or PIPESTATUS on the next line,
// or set -e for an exit with a status that may not be 0.
func (f *exitInSubshellFile) mid(st *syntax.Stmt, list []*syntax.Stmt, zero, lost, isExit bool, depth int) bool {
	if lost {
		return false
	}
	for i, s := range list[:max(len(list)-1, 0)] {
		if s != st {
			continue
		}
		next := list[i+1]
		text := string(f.in.Src[next.Pos().Offset():next.End().Offset()])
		if strings.Contains(text, "$?") || strings.Contains(text, "${?}") || strings.Contains(text, "PIPESTATUS") {
			return true
		}
	}
	if !isExit || zero || !f.errexit || f.errexitIgnored(st) {
		return false
	}
	// set -e ends the shell that runs the statement: the script, or a
	// subshell whose own status goes on up.
	b, ok := f.boundary(st)
	return !ok || f.ends(b, false, false, isExit, depth)
}

// called reports whether every call of a function, which ends with the
// status, stops the script or tests the status. A function that the file
// never calls is called from another one: given the benefit of the doubt.
func (f *exitInSubshellFile) called(fn *syntax.FuncDecl, zero, lost bool, depth int) bool {
	if fn.Name == nil || depth >= 4 {
		return true
	}
	for _, c := range f.calls[fn.Name.Value] {
		if f.function(c) == fn {
			continue
		}
		if !f.stops(f.parent[c].(*syntax.Stmt), zero, lost, true, depth+1) {
			return false
		}
	}
	return true
}

// errexitIgnored reports whether set -e is off where a statement runs: in
// a condition (if, while, until), left of && or ||, after !, or in a
// command substitution without shopt -s inherit_errexit.
func (f *exitInSubshellFile) errexitIgnored(n syntax.Node) bool {
	for ; n != nil; n = f.parent[n] {
		switch x := n.(type) {
		case *syntax.CmdSubst:
			if !f.inheritErrexit {
				return true
			}
		case *syntax.Stmt:
			if x.Negated {
				return true
			}
			switch p := f.parent[x].(type) {
			case *syntax.BinaryCmd:
				if (p.Op == syntax.AndStmt || p.Op == syntax.OrStmt) && p.X == x {
					return true
				}
			case *syntax.IfClause:
				if slices.Contains(p.Cond, x) {
					return true
				}
			case *syntax.WhileClause:
				if slices.Contains(p.Cond, x) {
					return true
				}
			}
		}
	}
	return false
}

// stmt returns the statement a node is part of.
func (f *exitInSubshellFile) stmt(n syntax.Node) *syntax.Stmt {
	for n = f.parent[n]; n != nil; n = f.parent[n] {
		if st, ok := n.(*syntax.Stmt); ok {
			return st
		}
	}
	return nil
}

// assignedAlone reports whether a command substitution is the value of an
// assignment with no command, x=$(…): its status is the statement's.
// local, declare, export and readonly return their own.
func (f *exitInSubshellFile) assignedAlone(cs *syntax.CmdSubst, st *syntax.Stmt) bool {
	c, ok := st.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Args) > 0 {
		return false
	}
	for _, a := range c.Assigns {
		if a.Pos().Offset() <= cs.Pos().Offset() && cs.End().Offset() <= a.End().Offset() {
			return true
		}
	}
	return false
}

// stage reports whether a statement is a stage of a pipeline.
func (f *exitInSubshellFile) stage(st *syntax.Stmt) bool {
	p, ok := f.parent[st].(*syntax.BinaryCmd)
	return ok && exitInSubshellPipe(p)
}

// lastStage reports whether a stage is the last one of its pipeline:
// a | b | c is (a | b) | c.
func (f *exitInSubshellFile) lastStage(st *syntax.Stmt) bool {
	for {
		p, ok := f.parent[st].(*syntax.BinaryCmd)
		if !ok || !exitInSubshellPipe(p) {
			return true
		}
		if p.Y != st {
			return false
		}
		st = f.parent[p].(*syntax.Stmt)
	}
}

// pipeline returns the statement of the whole pipeline a pipe is part of.
func (f *exitInSubshellFile) pipeline(p *syntax.BinaryCmd) *syntax.Stmt {
	st := f.parent[p].(*syntax.Stmt)
	for {
		q, ok := f.parent[st].(*syntax.BinaryCmd)
		if !ok || !exitInSubshellPipe(q) {
			return st
		}
		st = f.parent[q].(*syntax.Stmt)
	}
}

// message says which subshell the exit or return ends, and how to fix it.
func (f *exitInSubshellFile) message(b exitInSubshellBoundary, name string, fn *syntax.FuncDecl) string {
	who := "the script"
	if fn != nil {
		who = fn.Name.Value
	}
	switch b.kind {
	case exitInSubshellStage:
		st := b.node.(*syntax.Stmt)
		fix := "set -o pipefail and test the pipeline's status: … || " + name
		if f.lastStage(st) {
			fix = "test the pipeline's status: … || " + name
			switch st.Cmd.(type) {
			case *syntax.WhileClause, *syntax.ForClause:
				fix = "run the loop in this shell: done < <(…) instead of a pipe"
			}
		}
		return name + " in a pipeline only ends the subshell of this stage: " + who + " goes on; " + fix
	case exitInSubshellParens:
		return name + " in ( … ) only ends the subshell: " + who + " goes on; group with { …; } instead, or test its status: ( … ) || " + name
	case exitInSubshellCmdSubst:
		return name + " in $( … ) only ends the command substitution: " + who + " goes on; assign it alone and test it: x=$(…) || " + name
	}
	op := "<( … )"
	if b.node.(*syntax.ProcSubst).Op == syntax.CmdOut {
		op = ">( … )"
	}
	return name + " in " + op + " only ends the process substitution, whose status is lost: " + who + " goes on; run the command first and test its status"
}

// exitInSubshellPipe reports whether a binary command is a pipe: | or |&.
func exitInSubshellPipe(p *syntax.BinaryCmd) bool {
	return p.Op == syntax.Pipe || p.Op == syntax.PipeAll
}

// exitInSubshellLast reports whether a statement is the last of a list.
func exitInSubshellLast(list []*syntax.Stmt, st *syntax.Stmt) bool {
	return len(list) > 0 && list[len(list)-1] == st
}
