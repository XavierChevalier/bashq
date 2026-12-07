package pollingwithouttimeout

import (
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "polling-without-timeout",
		Summary:        "a loop waits for a condition with no count and no deadline",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(pollingWithoutTimeout)
}

// pollingWithoutTimeout reports the while and until loops that wait for
// the world outside the script (a command, a file) and have nothing to end
// them when it never comes: no counter or clock in their condition, no
// break, return or exit in their body, no timeout around them. Such a loop
// hangs the script, and the CI job that runs it, with no message.
//
// A loop is a wait when its body runs sleep and does nothing else than
// wait: print, count, test. A loop that does other work between its sleeps
// (a monitor, a worker) is not reported, nor a loop whose condition reads
// the script's own state (a variable, read, its own background job).
func pollingWithoutTimeout(in *check.Inspector) {
	if !in.On("polling-without-timeout") {
		return
	}
	p := pollingWithoutTimeoutNew(in)
	p.walk(in.Tree, pollingWithoutTimeoutContext{})
}

// pollingWithoutTimeoutCheck holds what the rule reads once per file: its
// functions, the process ids of its background jobs, and the functions it
// runs under timeout or in the background.
type pollingWithoutTimeoutCheck struct {
	in    *check.Inspector
	funcs map[string][]*syntax.FuncDecl
	facts map[string]*pollingWithoutTimeoutFacts
	// ownPIDs are the variables that hold the pid of a background job of
	// the script: pid=$!.
	ownPIDs map[string]bool
	// detached are the words of the commands run under timeout (timeout 60
	// bash -c wait_ready) and the functions run in the background: a loop
	// in them has a bound, or does not block the script.
	detached map[string]bool
}

// pollingWithoutTimeoutFacts are what a loop body, or a function it calls,
// does.
type pollingWithoutTimeoutFacts struct {
	waits  bool // runs nothing but sleep, output, counters and tests
	sleeps bool // runs sleep
	exits  bool // runs exit
	checks bool // tests a number: a counter, a clock
	calls  []string
}

// pollingWithoutTimeoutContext is where the walk is: the functions that
// hold it, the loops around it in its function or subshell, and whether it
// runs in the background.
type pollingWithoutTimeoutContext struct {
	funcs      []string
	loops      int
	background bool
}

func pollingWithoutTimeoutNew(in *check.Inspector) *pollingWithoutTimeoutCheck {
	p := &pollingWithoutTimeoutCheck{
		in: in, funcs: map[string][]*syntax.FuncDecl{}, facts: map[string]*pollingWithoutTimeoutFacts{},
		ownPIDs: map[string]bool{}, detached: map[string]bool{},
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name != nil {
			p.funcs[fn.Name.Value] = append(p.funcs[fn.Name.Value], fn)
		}
	}
	for name, decls := range p.funcs {
		f := &pollingWithoutTimeoutFacts{waits: true}
		for _, fn := range decls {
			g := p.scan([]*syntax.Stmt{fn.Body})
			f.waits = f.waits && g.waits
			f.sleeps, f.exits, f.checks = f.sleeps || g.sleeps, f.exits || g.exits, f.checks || g.checks
			f.calls = append(f.calls, g.calls...)
		}
		p.facts[name] = f
	}
	// A function waits, sleeps, exits or checks when one it calls does.
	for changed := true; changed; {
		changed = false
		for _, f := range p.facts {
			for _, name := range f.calls {
				if g := p.facts[name]; pollingWithoutTimeoutMerge(f, g) {
					changed = true
				}
			}
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Assign:
			if c.Name == nil {
				return true
			}
			if pollingWithoutTimeoutHasPID(c.Value) {
				p.ownPIDs[c.Name.Value] = true
			}
			if c.Array != nil {
				for _, e := range c.Array.Elems {
					if pollingWithoutTimeoutHasPID(e.Value) {
						p.ownPIDs[c.Name.Value] = true
					}
				}
			}
		case *syntax.Stmt:
			if call, ok := c.Cmd.(*syntax.CallExpr); ok && (c.Background || c.Coprocess) {
				if name, _ := check.Command(call); name != "" {
					p.detached[name] = true
				}
			}
		case *syntax.CallExpr:
			if name, args := check.Command(c); name == "timeout" {
				for _, w := range args {
					for _, word := range pollingWithoutTimeoutWords(w) {
						p.detached[word] = true
					}
				}
			}
		}
		return true
	})
	return p
}

// pollingWithoutTimeoutMerge adds to f what g does, and reports whether f
// changed.
func pollingWithoutTimeoutMerge(f, g *pollingWithoutTimeoutFacts) bool {
	before := *f
	f.waits = f.waits && g.waits
	f.sleeps, f.exits, f.checks = f.sleeps || g.sleeps, f.exits || g.exits, f.checks || g.checks
	return before.waits != f.waits || before.sleeps != f.sleeps || before.exits != f.exits || before.checks != f.checks
}

// walk visits the loops of node, knowing the functions, loops and
// background statements around them.
func (p *pollingWithoutTimeoutCheck) walk(node syntax.Node, ctx pollingWithoutTimeoutContext) {
	syntax.Walk(node, func(n syntax.Node) bool {
		if n == node {
			return true
		}
		inner := ctx
		switch c := n.(type) {
		case *syntax.FuncDecl:
			if c.Name != nil {
				inner.funcs = append(append([]string(nil), ctx.funcs...), c.Name.Value)
			}
			inner.loops = 0
			p.walk(c.Body, inner)
			return false
		case *syntax.Stmt:
			if (c.Background || c.Coprocess) && !ctx.background {
				inner.background = true
				p.walk(c, inner)
				return false
			}
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			// A subshell does not see the loops around it: a break
			// inside does not leave them.
			inner.loops = 0
			p.walk(c, inner)
			return false
		case *syntax.WhileClause:
			p.loop(c, ctx)
			inner.loops++
			p.walk(c, inner)
			return false
		case *syntax.ForClause:
			inner.loops++
			p.walk(c, inner)
			return false
		}
		return true
	})
}

// loop reports a while or until loop that waits with no bound.
func (p *pollingWithoutTimeoutCheck) loop(c *syntax.WhileClause, ctx pollingWithoutTimeoutContext) {
	if ctx.background || len(c.Cond) == 0 {
		return
	}
	for _, name := range ctx.funcs {
		if p.detached[name] {
			return
		}
	}
	what := p.polls(c.Cond[len(c.Cond)-1], map[string]bool{})
	if what == "" || p.condBound(c.Cond) {
		return
	}
	body := p.scan(c.Do)
	for _, name := range body.calls {
		pollingWithoutTimeoutMerge(body, p.facts[name])
	}
	if !body.waits || !body.sleeps || body.exits || body.checks {
		return
	}
	for _, s := range c.Do {
		if p.leaves(s, 0, false, ctx.loops > 0) {
			return
		}
	}
	if p.reassigned(c.Cond, c.Do) {
		return
	}
	p.in.Add("polling-without-timeout", c.WhilePos, 1, "this loop waits for "+what+" with no count and no deadline: it hangs forever when the condition never holds; count the tries, or check a deadline with $SECONDS")
}

// pollingWithoutTimeoutWaiting are the commands a loop that waits runs
// besides sleep: output, the clock, tests, declarations, and the commands
// that leave the loop.
var pollingWithoutTimeoutWaiting = map[string]bool{
	"echo": true, "printf": true, ":": true, "true": true, "date": true, "logger": true,
	"[": true, "test": true, "local": true, "declare": true, "typeset": true, "let": true,
	"break": true, "continue": true, "return": true, "exit": true,
}

// pollingWithoutTimeoutLogWords are the words of a function name that says
// it prints a message: log, log_info, ui::warn. bashq cannot read a
// function of another file, but these only print.
var pollingWithoutTimeoutLogWords = map[string]bool{
	"log": true, "logger": true, "info": true, "warn": true, "warning": true, "debug": true,
	"notice": true, "note": true, "msg": true, "message": true, "say": true, "echo": true,
	"print": true, "printf": true, "trace": true, "verbose": true, "progress": true, "spinner": true,
}

// pollingWithoutTimeoutLogger reports whether a function name says it
// prints a message.
func pollingWithoutTimeoutLogger(name string) bool {
	for _, word := range strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return r == '_' || r == ':' || r == '.' || r == '-'
	}) {
		if pollingWithoutTimeoutLogWords[word] {
			return true
		}
	}
	return false
}

// scan returns what a list of statements does, without the functions it
// declares; the facts of the functions it calls are left to the caller.
func (p *pollingWithoutTimeoutCheck) scan(stmts []*syntax.Stmt) *pollingWithoutTimeoutFacts {
	f := &pollingWithoutTimeoutFacts{waits: true}
	// status holds the commands whose status is tested: an arithmetic
	// command there is a check, even (( --tries )).
	status := map[syntax.Command]bool{}
	for _, s := range stmts {
		syntax.Walk(s, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.FuncDecl:
				return false
			case *syntax.Stmt:
				if c.Background || c.Coprocess {
					f.waits = false // a job started, not waited for
					return false
				}
				if c.Negated {
					status[c.Cmd] = true
				}
			case *syntax.IfClause:
				for _, s := range c.Cond {
					status[s.Cmd] = true
				}
			case *syntax.WhileClause:
				for _, s := range c.Cond {
					status[s.Cmd] = true
				}
			case *syntax.BinaryCmd:
				if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
					status[c.Y.Cmd] = true
					// (( tries++ )) || true only counts.
					if c.Op != syntax.OrStmt || !pollingWithoutTimeoutNoop(c.Y) {
						status[c.X.Cmd] = true
					}
				}
			case *syntax.ArithmCmd:
				if status[c] || !pollingWithoutTimeoutAssigns(c.X) {
					f.checks = true
				}
			case *syntax.LetClause:
				for _, x := range c.Exprs {
					if status[c] || !pollingWithoutTimeoutAssigns(x) {
						f.checks = true
					}
				}
			case *syntax.BinaryTest:
				if pollingWithoutTimeoutNumeric[c.Op.String()] {
					f.checks = true
				}
			case *syntax.CallExpr:
				p.scanCall(c, f)
			}
			return true
		})
	}
	return f
}

// scanCall adds to f what a command does.
func (p *pollingWithoutTimeoutCheck) scanCall(c *syntax.CallExpr, f *pollingWithoutTimeoutFacts) {
	if len(c.Args) == 0 {
		return // assignments: their values are walked
	}
	name, args := check.Command(c)
	switch {
	case name == "sleep":
		f.sleeps = true
	case name == "exit":
		f.exits = true
	case name == "[" || name == "test":
		if pollingWithoutTimeoutNumericArg(args) {
			f.checks = true
		}
	case pollingWithoutTimeoutWaiting[name]:
	case p.funcs[name] != nil:
		f.calls = append(f.calls, name)
	case name != "" && pollingWithoutTimeoutLogger(name):
	default:
		f.waits = false
	}
}

// pollingWithoutTimeoutNoop reports whether a statement is true or :.
func pollingWithoutTimeoutNoop(s *syntax.Stmt) bool {
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Args) != 1 {
		return false
	}
	v, _ := check.Static(c.Args[0])
	return v == "true" || v == ":"
}

// pollingWithoutTimeoutAssigns reports whether an arithmetic expression
// only assigns: tries++, i += 1, a = 1, b = 2. It counts; it tests nothing.
func pollingWithoutTimeoutAssigns(x syntax.ArithmExpr) bool {
	switch e := x.(type) {
	case *syntax.UnaryArithm:
		return e.Op == syntax.Inc || e.Op == syntax.Dec
	case *syntax.BinaryArithm:
		if e.Op == syntax.Comma {
			return pollingWithoutTimeoutAssigns(e.X) && pollingWithoutTimeoutAssigns(e.Y)
		}
		switch e.Op {
		case syntax.Assgn, syntax.AddAssgn, syntax.SubAssgn, syntax.MulAssgn, syntax.QuoAssgn, syntax.RemAssgn,
			syntax.AndAssgn, syntax.OrAssgn, syntax.XorAssgn, syntax.ShlAssgn, syntax.ShrAssgn, syntax.PowAssgn:
			return true
		}
	case *syntax.ParenArithm:
		return pollingWithoutTimeoutAssigns(e.X)
	}
	return false
}

// pollingWithoutTimeoutNumeric are the operators of a test on numbers.
var pollingWithoutTimeoutNumeric = map[string]bool{"-eq": true, "-ne": true, "-lt": true, "-le": true, "-gt": true, "-ge": true}

// pollingWithoutTimeoutNumericArg reports whether the arguments of [ or
// test compare numbers.
func pollingWithoutTimeoutNumericArg(args []*syntax.Word) bool {
	for _, w := range args {
		if v, ok := check.Static(w); ok && pollingWithoutTimeoutNumeric[v] {
			return true
		}
	}
	return false
}

// pollingWithoutTimeoutClocks are the variables that read the clock.
var pollingWithoutTimeoutClocks = map[string]bool{"SECONDS": true, "EPOCHSECONDS": true, "EPOCHREALTIME": true}

// condBound reports whether a condition holds a bound: arithmetic, a test
// on numbers, the clock, a way out, or a function of the file that counts
// or exits.
func (p *pollingWithoutTimeoutCheck) condBound(cond []*syntax.Stmt) bool {
	bound := false
	for _, s := range cond {
		syntax.Walk(s, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.FuncDecl:
				return false
			case *syntax.ArithmCmd, *syntax.ArithmExp, *syntax.LetClause:
				bound = true
			case *syntax.BinaryTest:
				bound = bound || pollingWithoutTimeoutNumeric[c.Op.String()]
			case *syntax.ParamExp:
				bound = bound || (c.Param != nil && pollingWithoutTimeoutClocks[c.Param.Value])
			case *syntax.CallExpr:
				name, args := check.Command(c)
				switch name {
				case "let", "date", "exit", "return", "break":
					bound = true
				case "[", "test":
					bound = bound || pollingWithoutTimeoutNumericArg(args)
				case "printf":
					for _, w := range args {
						bound = bound || strings.Contains(check.Prefix(w), "%(")
					}
				default:
					if f := p.facts[name]; f != nil && (f.exits || f.checks) {
						bound = true
					}
				}
			}
			return !bound
		})
	}
	return bound
}

// pollingWithoutTimeoutLocal are the commands that read the script's own
// state or input rather than the world: a loop on them does not wait for
// something to happen outside.
var pollingWithoutTimeoutLocal = map[string]bool{
	"read": true, "mapfile": true, "readarray": true, "getopts": true, "shift": true,
	"wait": true, "jobs": true, "echo": true, "printf": true, "eval": true, "let": true,
	"cd": true, "pushd": true, "popd": true, "return": true, "exit": true, "break": true,
	"continue": true, "sleep": true, "trap": true, "true": true, "false": true, ":": true,
	"date": true, "source": true, ".": true, "set": true, "shopt": true, "unset": true,
	"export": true, "readonly": true, "local": true, "declare": true, "typeset": true,
}

// polls returns what a condition statement waits for, outside the script:
// a command's name, a file, or "" when it reads the script's own state.
// Every branch of a && or || list must poll: a variable next to a command
// may be a flag that ends the loop.
func (p *pollingWithoutTimeoutCheck) polls(s *syntax.Stmt, seen map[string]bool) string {
	if s == nil || s.Background || s.Coprocess {
		return ""
	}
	for _, r := range s.Redirs { // echo >/dev/tcp/host/port
		if path := check.Prefix(r.Word); strings.HasPrefix(path, "/dev/tcp/") || strings.HasPrefix(path, "/dev/udp/") {
			return path[:len("/dev/tcp")]
		}
	}
	if s.Cmd == nil { // $(<file)
		for _, r := range s.Redirs {
			if r.Op == syntax.RdrIn {
				return pollingWithoutTimeoutFile(r.Word)
			}
		}
		return ""
	}
	switch c := s.Cmd.(type) {
	case *syntax.CallExpr:
		return p.pollsCall(c, seen)
	case *syntax.BinaryCmd:
		switch c.Op {
		case syntax.AndStmt, syntax.OrStmt:
			what := p.polls(c.X, seen)
			if what == "" || p.polls(c.Y, seen) == "" {
				return ""
			}
			return what
		default: // a pipeline reads what its first command reads
			first := c.X
			for {
				b, ok := first.Cmd.(*syntax.BinaryCmd)
				if !ok || (b.Op != syntax.Pipe && b.Op != syntax.PipeAll) {
					break
				}
				first = b.X
			}
			return p.polls(first, seen)
		}
	case *syntax.Block:
		return p.pollsLast(c.Stmts, seen)
	case *syntax.Subshell:
		return p.pollsLast(c.Stmts, seen)
	case *syntax.TestClause:
		return p.pollsTest(c.X, seen)
	case *syntax.TimeClause:
		return p.polls(c.Stmt, seen)
	}
	return ""
}

// pollsLast returns what the last statement of a list polls: its status is
// the list's.
func (p *pollingWithoutTimeoutCheck) pollsLast(stmts []*syntax.Stmt, seen map[string]bool) string {
	if len(stmts) == 0 {
		return ""
	}
	return p.polls(stmts[len(stmts)-1], seen)
}

// pollsCall returns what a command polls.
func (p *pollingWithoutTimeoutCheck) pollsCall(c *syntax.CallExpr, seen map[string]bool) string {
	if len(c.Args) == 0 {
		// out=$(curl …) has the status of its command substitution.
		for _, a := range c.Assigns {
			if what := p.pollsSubst(a, seen); what != "" {
				return what
			}
		}
		return ""
	}
	name, args := check.Command(c)
	switch {
	case name == "":
		return "a command"
	case name == "[":
		if n := len(args); n > 0 {
			if v, _ := check.Static(args[n-1]); v == "]" {
				args = args[:n-1]
			}
		}
		return p.pollsBracket(args, seen)
	case name == "test":
		return p.pollsBracket(args, seen)
	case name == "kill" || name == "ps":
		if p.ownJob(name, args) {
			return ""
		}
		return "a process"
	case name == "timeout":
		return pollingWithoutTimeoutTimed(args)
	case pollingWithoutTimeoutLocal[name]:
		for _, w := range args {
			if what := p.pollsSubst(w, seen); what != "" {
				return what
			}
		}
		return ""
	case p.funcs[name] != nil:
		if seen[name] {
			return ""
		}
		seen[name] = true
		decls := p.funcs[name]
		if p.polls(decls[len(decls)-1].Body, seen) != "" {
			return name
		}
		return ""
	}
	return name
}

// pollingWithoutTimeoutTimed returns the command that timeout runs:
// timeout -k 5 30 curl … is curl.
func pollingWithoutTimeoutTimed(args []*syntax.Word) string {
	duration := false
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		switch {
		case !ok:
			return "timeout"
		case !duration && (v == "-k" || v == "-s" || v == "--kill-after" || v == "--signal"):
			i++
		case !duration && strings.HasPrefix(v, "-"):
		case !duration:
			duration = true
		default:
			return v
		}
	}
	return "timeout"
}

// pollsTest returns what a [[ ]] expression polls: a file test, or a
// command substitution. A test on numbers is a bound, on a variable the
// script's own state.
func (p *pollingWithoutTimeoutCheck) pollsTest(x syntax.TestExpr, seen map[string]bool) string {
	switch e := x.(type) {
	case *syntax.BinaryTest:
		switch e.Op {
		case syntax.AndTest, syntax.OrTest:
			what := p.pollsTest(e.X, seen)
			if what == "" || p.pollsTest(e.Y, seen) == "" {
				return ""
			}
			return what
		case syntax.TsNewer, syntax.TsOlder, syntax.TsDevIno:
			if w, ok := e.X.(*syntax.Word); ok {
				return pollingWithoutTimeoutFile(w)
			}
			return "a file"
		case syntax.TsEql, syntax.TsNeq, syntax.TsLeq, syntax.TsGeq, syntax.TsLss, syntax.TsGtr:
			return ""
		}
		if what := p.pollsSubst(e.X, seen); what != "" {
			return what
		}
		return p.pollsSubst(e.Y, seen)
	case *syntax.UnaryTest:
		switch e.Op {
		case syntax.TsNot, syntax.TsParen:
			return p.pollsTest(e.X, seen)
		case syntax.TsEmpStr, syntax.TsNempStr:
			return p.pollsSubst(e.X, seen)
		case syntax.TsFdTerm, syntax.TsOptSet, syntax.TsVarSet, syntax.TsRefVar:
			return ""
		}
		if w, ok := e.X.(*syntax.Word); ok {
			return pollingWithoutTimeoutFile(w)
		}
		return "a file"
	case *syntax.ParenTest:
		return p.pollsTest(e.X, seen)
	case *syntax.Word:
		return p.pollsSubst(e, seen)
	}
	return ""
}

// pollingWithoutTimeoutFileOps are the file tests of [ and test.
var pollingWithoutTimeoutFileOps = map[string]bool{
	"-e": true, "-a": true, "-f": true, "-d": true, "-c": true, "-b": true, "-p": true, "-S": true,
	"-L": true, "-h": true, "-k": true, "-g": true, "-u": true, "-G": true, "-O": true, "-N": true,
	"-r": true, "-w": true, "-x": true, "-s": true,
}

// pollingWithoutTimeoutBinaryOps are the binary operators of [ and test.
var pollingWithoutTimeoutBinaryOps = map[string]bool{
	"=": true, "==": true, "!=": true, "<": true, ">": true, "-nt": true, "-ot": true, "-ef": true,
	"-eq": true, "-ne": true, "-lt": true, "-le": true, "-gt": true, "-ge": true,
}

// pollsBracket returns what the arguments of [ or test poll, when every
// one of their tests joined by -a and -o polls.
func (p *pollingWithoutTimeoutCheck) pollsBracket(args []*syntax.Word, seen map[string]bool) string {
	what := ""
	primary := true
	for i := 0; i < len(args); {
		v, _ := check.Static(args[i])
		if !primary {
			if v != "-a" && v != "-o" && v != ")" {
				return ""
			}
			primary = v != ")"
			i++
			continue
		}
		var got string
		switch {
		case v == "!" || v == "(":
			i++
			continue
		case i+2 < len(args) && pollingWithoutTimeoutBinaryOp(args[i+1]):
			op, _ := check.Static(args[i+1])
			switch {
			case op == "-nt" || op == "-ot" || op == "-ef":
				got = pollingWithoutTimeoutFile(args[i])
			case pollingWithoutTimeoutNumeric[op]:
			default:
				if got = p.pollsSubst(args[i], seen); got == "" {
					got = p.pollsSubst(args[i+2], seen)
				}
			}
			i += 3
		case pollingWithoutTimeoutFileOps[v] && i+1 < len(args):
			got = pollingWithoutTimeoutFile(args[i+1])
			i += 2
		case (v == "-n" || v == "-z") && i+1 < len(args):
			got = p.pollsSubst(args[i+1], seen)
			i += 2
		default:
			got = p.pollsSubst(args[i], seen)
			i++
		}
		if got == "" {
			return ""
		}
		if what == "" {
			what = got
		}
		primary = false
	}
	return what
}

// pollingWithoutTimeoutBinaryOp reports whether a word is a binary
// operator of [ and test.
func pollingWithoutTimeoutBinaryOp(w *syntax.Word) bool {
	v, ok := check.Static(w)
	return ok && pollingWithoutTimeoutBinaryOps[v]
}

// pollsSubst returns what the command substitutions of a node poll:
// [[ $(docker inspect …) == healthy ]] waits for docker.
func (p *pollingWithoutTimeoutCheck) pollsSubst(n syntax.Node, seen map[string]bool) string {
	what := ""
	syntax.Walk(n, func(n syntax.Node) bool {
		if what != "" {
			return false
		}
		if c, ok := n.(*syntax.CmdSubst); ok {
			for _, s := range c.Stmts {
				if what = p.polls(s, seen); what != "" {
					break
				}
			}
			return false
		}
		return true
	})
	return what
}

// pollingWithoutTimeoutFile names the file a test waits for: its path when
// it is a literal.
func pollingWithoutTimeoutFile(w *syntax.Word) string {
	if v, ok := check.Static(w); ok && v != "" {
		return v
	}
	return "a file"
}

// ownJob reports whether kill -0 or ps -p checks a background job of the
// script, $! or a variable set from it: the loop then waits no longer than
// wait would, as long as the job.
func (p *pollingWithoutTimeoutCheck) ownJob(name string, args []*syntax.Word) bool {
	probe := false
	var pids []*syntax.Word
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		switch {
		case name == "kill" && ok && v == "-0":
			probe = true
		case name == "kill" && ok && (v == "-s" || v == "-n") && i+1 < len(args):
			if sig, _ := check.Static(args[i+1]); sig == "0" {
				probe = true
			}
			i++
		case name == "ps" && ok && (v == "-p" || v == "--pid") && i+1 < len(args):
			probe = true
			pids = append(pids, args[i+1])
			i++
		case ok && strings.HasPrefix(v, "-"):
		case name == "kill":
			pids = append(pids, args[i])
		}
	}
	if !probe || len(pids) == 0 {
		return false
	}
	for _, w := range pids {
		if !p.ownPID(w) {
			return false
		}
	}
	return true
}

// ownPID reports whether a word is the pid of a background job of the
// script: $!, "$pid", "${pids[@]}" with pid=$! or pids+=($!).
func (p *pollingWithoutTimeoutCheck) ownPID(w *syntax.Word) bool {
	parts := w.Parts
	if len(parts) == 1 {
		if q, ok := parts[0].(*syntax.DblQuoted); ok {
			parts = q.Parts
		}
	}
	if len(parts) != 1 {
		return false
	}
	pe, ok := parts[0].(*syntax.ParamExp)
	return ok && pe.Param != nil && (pe.Param.Value == "!" || p.ownPIDs[pe.Param.Value])
}

// pollingWithoutTimeoutHasPID reports whether a word holds $!.
func pollingWithoutTimeoutHasPID(w *syntax.Word) bool {
	found := false
	if w == nil {
		return false
	}
	syntax.Walk(w, func(n syntax.Node) bool {
		if pe, ok := n.(*syntax.ParamExp); ok && pe.Param != nil && pe.Param.Value == "!" {
			found = true
		}
		return !found
	})
	return found
}

// pollingWithoutTimeoutWords returns the words of the literal text of an
// argument: bash -c "wait_ready $x" holds wait_ready.
func pollingWithoutTimeoutWords(w *syntax.Word) []string {
	var b strings.Builder
	syntax.Walk(w, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Lit:
			b.WriteString(c.Value)
		case *syntax.SglQuoted:
			b.WriteString(c.Value)
		}
		b.WriteByte(' ')
		return true
	})
	return strings.FieldsFunc(b.String(), func(r rune) bool {
		return strings.ContainsRune(" \t\n;&|()'\"$`{}<>", r)
	})
}

// leaves reports whether a statement of a loop body gets out of the loop:
// exit, return, a break or continue that reaches it, or a function of the
// file that exits. A break in a nested loop leaves that loop; in a
// subshell or a pipeline, it leaves nothing (bash goes on, after "only
// meaningful in a loop" in a subshell, silently in a pipeline). depth counts the loops between the statement and the body, outer
// whether loops hold the one checked, which continue 2 goes back to.
func (p *pollingWithoutTimeoutCheck) leaves(node syntax.Node, depth int, sub, outer bool) bool {
	found := false
	syntax.Walk(node, func(n syntax.Node) bool {
		if found {
			return false
		}
		if n == node {
			return true
		}
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.WhileClause, *syntax.ForClause:
			found = p.leaves(c, depth+1, sub, outer)
			return false
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			found = p.leaves(c, depth, true, outer)
			return false
		case *syntax.BinaryCmd:
			if c.Op == syntax.Pipe || c.Op == syntax.PipeAll {
				found = p.leaves(c.X, depth, true, outer) || p.leaves(c.Y, depth, true, outer)
				return false
			}
		case *syntax.CallExpr:
			name, args := check.Command(c)
			switch name {
			case "exit", "return":
				// Even in a subshell, where it only leaves the
				// subshell: exit-in-subshell reports that.
				found = true
			case "break":
				found = !sub && pollingWithoutTimeoutLevel(args) > depth
			case "continue":
				found = !sub && outer && pollingWithoutTimeoutLevel(args) > depth+1
			default:
				if f := p.facts[name]; f != nil && f.exits {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

// pollingWithoutTimeoutLevel returns the number of loops a break or
// continue leaves: 1, or its argument; a large number when bashq cannot
// read it.
func pollingWithoutTimeoutLevel(args []*syntax.Word) int {
	if len(args) == 0 {
		return 1
	}
	v, ok := check.Static(args[0])
	if !ok {
		return 1 << 30
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 1 << 30
	}
	return max(n, 1)
}

// reassigned reports whether the body sets a variable the condition reads:
// until [[ -f part$i ]] with i=$((i + 1)) goes through files, it does not
// wait for one.
func (p *pollingWithoutTimeoutCheck) reassigned(cond, body []*syntax.Stmt) bool {
	read := map[string]bool{}
	for _, s := range cond {
		syntax.Walk(s, func(n syntax.Node) bool {
			if pe, ok := n.(*syntax.ParamExp); ok && pe.Param != nil {
				read[pe.Param.Value] = true
			}
			return true
		})
	}
	set := false
	mark := func(x syntax.ArithmExpr) {
		if w, ok := x.(*syntax.Word); ok && read[w.Lit()] {
			set = true
		}
	}
	for _, s := range body {
		syntax.Walk(s, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.Assign:
				set = set || (c.Name != nil && read[c.Name.Value])
			case *syntax.UnaryArithm:
				if c.Op == syntax.Inc || c.Op == syntax.Dec {
					mark(c.X)
				}
			case *syntax.BinaryArithm:
				if pollingWithoutTimeoutAssigns(c) && c.Op != syntax.Comma {
					mark(c.X)
				}
			case *syntax.CallExpr:
				if name, args := check.Command(c); name == "printf" && len(args) > 1 {
					if v, _ := check.Static(args[0]); v == "-v" {
						name, _ := check.Static(args[1])
						set = set || read[name]
					}
				}
			}
			return !set
		})
	}
	return set
}
