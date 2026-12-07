package getoptswithoutshift

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "getopts-without-shift",
		Summary:        "the operands are read after getopts without shift $((OPTIND - 1))",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(getoptsWithoutShift)
}

// getoptsWithoutShift reports, in each function and in the code outside
// functions, the first read of the positional parameters after a
// while getopts loop when no shift $((OPTIND - 1)) comes between: getopts
// reads the options but does not remove them, so $1 is still the first
// option, $# still counts the options.
func getoptsWithoutShift(in *check.Inspector) {
	if !in.On("getopts-without-shift") {
		return
	}
	funcs := map[string]*syntax.FuncDecl{}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name != nil {
			funcs[fn.Name.Value] = fn
		}
	}
	reported := map[uint]bool{}
	for _, fn := range check.FuncDecls(in.Tree) {
		getoptsWithoutShiftScope(in, fn.Body, funcs, reported)
	}
	getoptsWithoutShiftScope(in, in.Tree, funcs, reported)
}

// getoptsWithoutShiftRead is a read of the positional parameters: $1, $#,
// "$@", for x; do, a shift that counts from $1.
type getoptsWithoutShiftRead struct {
	pos   syntax.Pos
	msg   string
	shift bool // a shift: inside a getopts loop, the loop moves the parameters itself
}

// getoptsWithoutShiftLoop is a while getopts loop, and where the code that
// can run after it ends: at limit, the end of the subshell that holds it.
// The ranges in other cannot run after it either: the else of an if, the
// next items of a case, whose other branch holds the loop.
type getoptsWithoutShiftLoop struct {
	loop  *syntax.WhileClause
	limit uint
	other [][2]uint
}

// getoptsWithoutShiftScope checks the loops of one scope, the body of a
// function or the top level, without the functions it declares: they have
// positional parameters of their own.
func getoptsWithoutShiftScope(in *check.Inspector, root syntax.Node, funcs map[string]*syntax.FuncDecl, reported map[uint]bool) {
	var (
		stack []syntax.Node
		loops []getoptsWithoutShiftLoop
		reads []getoptsWithoutShiftRead
		moves []uint // where a shift or set -- moves the parameters
	)
	read := func(pos syntax.Pos, what, why string, shift bool) {
		reads = append(reads, getoptsWithoutShiftRead{pos: pos, shift: shift,
			msg: what + " after getopts without shift $((OPTIND - 1)): " + why + "; shift the options away after the loop"})
	}
	syntax.Walk(root, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		descend := true
		switch c := n.(type) {
		case *syntax.FuncDecl:
			descend = false
		case *syntax.WhileClause:
			if l, ok := getoptsWithoutShiftNewLoop(c, stack); ok && !getoptsWithoutShiftEndsEveryOption(in, c, funcs) {
				loops = append(loops, l)
			}
		case *syntax.ForClause:
			// for f; do iterates over "$@", and so does select.
			if it, ok := c.Loop.(*syntax.WordIter); ok && !it.InPos.IsValid() {
				keyword := "for "
				if c.Select {
					keyword = "select "
				}
				read(c.Pos(), keyword+it.Name.Value+"; do loops over $@", "it still holds the options", false)
			}
		case *syntax.CallExpr:
			descend = getoptsWithoutShiftCall(in, c, read, &moves)
		case *syntax.ParamExp:
			descend = getoptsWithoutShiftParam(in, c, stack, read)
		}
		if descend {
			stack = append(stack, n)
		}
		return descend
	})
	for _, l := range loops {
		if r, ok := getoptsWithoutShiftFirstRead(l, reads, moves); ok && !reported[r.pos.Offset()] {
			reported[r.pos.Offset()] = true
			in.Add("getopts-without-shift", r.pos, 1, r.msg)
		}
	}
}

// getoptsWithoutShiftNewLoop returns the loop of a while getopts …, and
// what runs after it, from its ancestors. A loop that parses other
// arguments than the script's (getopts spec opt "${args[@]}"), or that runs
// in a pipeline, where its OPTIND is lost, is not one.
func getoptsWithoutShiftNewLoop(w *syntax.WhileClause, stack []syntax.Node) (getoptsWithoutShiftLoop, bool) {
	l := getoptsWithoutShiftLoop{loop: w, limit: ^uint(0)}
	if w.Until || len(w.Cond) == 0 {
		return l, false
	}
	c, ok := w.Cond[len(w.Cond)-1].Cmd.(*syntax.CallExpr)
	if !ok {
		return l, false
	}
	if name, args := check.Command(c); name != "getopts" || len(args) < 2 || (len(args) > 2 && !(len(args) == 3 && getoptsWithoutShiftAllArgs(args[2]))) {
		return l, false
	}
	at := w.Pos().Offset()
	for _, a := range stack {
		switch a := a.(type) {
		case *syntax.IfClause:
			if a.Else != nil && a.ThenPos.IsValid() && at > a.ThenPos.Offset() && at < a.Else.Position.Offset() {
				l.other = append(l.other, [2]uint{a.Else.Pos().Offset(), a.Else.End().Offset()})
			}
		case *syntax.CaseClause:
			for i, item := range a.Items {
				if at < item.Pos().Offset() || at >= item.End().Offset() {
					continue
				}
				if item.Op == syntax.Break {
					for _, next := range a.Items[i+1:] {
						l.other = append(l.other, [2]uint{next.Pos().Offset(), next.End().Offset()})
					}
				}
				break
			}
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			l.limit = a.End().Offset()
		case *syntax.BinaryCmd:
			if a.Op == syntax.Pipe || a.Op == syntax.PipeAll {
				return l, false
			}
		}
	}
	return l, true
}

// getoptsWithoutShiftAllArgs reports whether a word is "$@": getopts spec
// opt "$@" parses the script's arguments, as with no word at all.
func getoptsWithoutShiftAllArgs(w *syntax.Word) bool {
	parts := w.Parts
	if len(parts) == 1 {
		if dq, ok := parts[0].(*syntax.DblQuoted); ok {
			parts = dq.Parts
		}
	}
	if len(parts) != 1 {
		return false
	}
	p, ok := parts[0].(*syntax.ParamExp)
	return ok && p.Param != nil && (p.Param.Value == "@" || p.Param.Value == "*") && !p.Excl && !p.Length && p.Slice == nil && p.Exp == nil && p.Repl == nil && p.Index == nil
}

// getoptsWithoutShiftCall records what a command does to the positional
// parameters: shift with a number reads them, shift $((OPTIND - 1)) (or
// any shift by an expansion) and set -- move them. It returns whether to
// walk its words: those of getopts are its own input, not a read.
func getoptsWithoutShiftCall(in *check.Inspector, c *syntax.CallExpr, read func(syntax.Pos, string, string, bool), moves *[]uint) bool {
	name, args := check.Command(c)
	switch name {
	case "getopts":
		return false
	case "shift":
		if len(args) == 0 {
			read(c.Pos(), "shift runs", "it drops the first option, not the first operand", true)
			return true
		}
		v, _ := check.Static(args[0])
		if k, err := strconv.Atoi(v); err == nil {
			if k > 0 {
				read(c.Pos(), "shift "+v+" runs", "it drops options, not operands", true)
			}
			return true
		}
		*moves = append(*moves, c.Pos().Offset())
	case "set":
		if getoptsWithoutShiftSets(args) {
			*moves = append(*moves, c.End().Offset())
		}
	case "eval":
		for _, w := range args {
			if text := getoptsWithoutShiftText(in, w); strings.Contains(text, "shift") || strings.Contains(text, "set") {
				*moves = append(*moves, c.End().Offset())
				break
			}
		}
	}
	return true
}

// getoptsWithoutShiftSets reports whether the arguments of set replace
// the positional parameters: set -- a b, set -e -- "$@", set a b. The
// options and the name after -o or +o do not.
func getoptsWithoutShiftSets(args []*syntax.Word) bool {
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		switch {
		case !ok, v == "--", v == "-":
			return true
		case strings.HasPrefix(v, "-") || strings.HasPrefix(v, "+"):
			if strings.HasSuffix(v, "o") {
				i++ // set -o pipefail, set -eo pipefail
			}
		default:
			return true
		}
	}
	return false
}

// getoptsWithoutShiftParam records a read of the positional parameters:
// $1…$9, ${10}, $#, $@, $*, and their forms ${1:-x}, ${#1}, ${@:2}. A read
// that uses OPTIND (${@:OPTIND}, [ $# -ge "$OPTIND" ], $(( $# - OPTIND )))
// knows where the operands start and is not one. Indirection (${!1},
// ${!#}) and a slice from a computed offset (${@: -1}, ${@:$i}) are given
// the benefit of the doubt. It returns whether to walk its parts.
func getoptsWithoutShiftParam(in *check.Inspector, p *syntax.ParamExp, stack []syntax.Node, read func(syntax.Pos, string, string, bool)) bool {
	if p.Param == nil {
		return true
	}
	if p.Excl {
		return false
	}
	name := p.Param.Value
	k, err := strconv.Atoi(name)
	positional := err == nil && k > 0
	all := name == "@" || name == "*"
	if !positional && !all && name != "#" {
		return true
	}
	if getoptsWithoutShiftOptind.MatchString(getoptsWithoutShiftText(in, p)) {
		return false
	}
	if all && p.Slice != nil {
		if v, ok := p.Slice.Offset.(*syntax.Word); !ok || !getoptsWithoutShiftNumber(v) {
			return false
		}
	}
	holder := getoptsWithoutShiftText(in, getoptsWithoutShiftHolder(stack))
	if getoptsWithoutShiftOptind.MatchString(holder) {
		return true
	}
	// The whole command line, on purpose: in a message ("args: $*"), or
	// to run the script again (exec sudo "$0" "$@").
	if all && (!getoptsWithoutShiftAlone(stack) || getoptsWithoutShiftSelf.MatchString(holder)) {
		return true
	}
	switch {
	case k == 1:
		read(p.Pos(), "$1 is read", "it is still the first option, not the first operand", false)
	case positional && k <= 9:
		read(p.Pos(), "$"+name+" is read", "it counts from the first option, not from the first operand", false)
	case positional:
		read(p.Pos(), "${"+name+"} is read", "it counts from the first option, not from the first operand", false)
	case name == "#":
		read(p.Pos(), "$# is read", "it still counts the options", false)
	case p.Slice != nil:
		read(p.Pos(), getoptsWithoutShiftText(in, p)+" is read", "it counts from the first option, not from the first operand", false)
	default:
		read(p.Pos(), "$"+name+" is read", "it still holds the options", false)
	}
	return true
}

// getoptsWithoutShiftAlone reports whether an expansion is a whole word,
// quoted or not: "$@", $*, not "args: $*".
func getoptsWithoutShiftAlone(stack []syntax.Node) bool {
	for i := len(stack) - 1; i >= 0; i-- {
		switch n := stack[i].(type) {
		case *syntax.DblQuoted:
			if len(n.Parts) != 1 {
				return false
			}
		case *syntax.Word:
			return len(n.Parts) == 1
		default:
			return false
		}
	}
	return false
}

// getoptsWithoutShiftSelf matches a command that runs the script itself:
// $0, ${0}, $BASH_SOURCE.
var getoptsWithoutShiftSelf = regexp.MustCompile(`\$\{?0([^0-9]|$)|BASH_SOURCE`)

// getoptsWithoutShiftHolder returns the innermost command, test or
// arithmetic among the ancestors of a read, or nil.
func getoptsWithoutShiftHolder(stack []syntax.Node) syntax.Node {
	for i := len(stack) - 1; i >= 0; i-- {
		switch stack[i].(type) {
		case *syntax.CallExpr, *syntax.ArithmCmd, *syntax.ArithmExp, *syntax.TestClause, *syntax.LetClause, *syntax.DeclClause, *syntax.CStyleLoop:
			return stack[i]
		}
	}
	return nil
}

// getoptsWithoutShiftText returns the source of a node, "" for nil.
func getoptsWithoutShiftText(in *check.Inspector, n syntax.Node) string {
	if n == nil {
		return ""
	}
	return string(in.Src[n.Pos().Offset():n.End().Offset()])
}

// getoptsWithoutShiftOptind matches a mention of OPTIND.
var getoptsWithoutShiftOptind = regexp.MustCompile(`(^|[^A-Za-z0-9_])OPTIND([^A-Za-z0-9_]|$)`)

// getoptsWithoutShiftNumber reports whether a word is a literal number,
// not negative: the offset of ${@:2}.
func getoptsWithoutShiftNumber(w *syntax.Word) bool {
	v, ok := check.Static(w)
	if !ok {
		return false
	}
	_, err := strconv.ParseUint(strings.TrimSpace(v), 10, 0)
	return err == nil
}

// getoptsWithoutShiftFirstRead returns the first read after a loop that
// can run after it, when nothing moves the parameters between the loop and
// the read. A loop that shifts or sets the parameters in its body handles
// them itself.
func getoptsWithoutShiftFirstRead(l getoptsWithoutShiftLoop, reads []getoptsWithoutShiftRead, moves []uint) (getoptsWithoutShiftRead, bool) {
	start, end := l.loop.Pos().Offset(), l.loop.End().Offset()
	for _, m := range moves {
		if m >= start && m < end {
			return getoptsWithoutShiftRead{}, false
		}
	}
	var first *getoptsWithoutShiftRead
	for i, r := range reads {
		at := r.pos.Offset()
		if at >= start && at < end && r.shift {
			return getoptsWithoutShiftRead{}, false
		}
		if at < end || at >= l.limit || getoptsWithoutShiftIn(at, l.other) {
			continue
		}
		if first == nil || at < first.pos.Offset() {
			first = &reads[i]
		}
	}
	if first == nil {
		return getoptsWithoutShiftRead{}, false
	}
	for _, m := range moves {
		if m >= end && m <= first.pos.Offset() {
			return getoptsWithoutShiftRead{}, false
		}
	}
	return *first, true
}

// getoptsWithoutShiftIn reports whether an offset falls in one of the
// ranges.
func getoptsWithoutShiftIn(at uint, ranges [][2]uint) bool {
	for _, r := range ranges {
		if at >= r[0] && at < r[1] {
			return true
		}
	}
	return false
}

// getoptsWithoutShiftEndsEveryOption reports whether every option a loop
// reads ends the script: its body is a case whose every item, a catch-all
// among them, ends with exit, return, or a function of the file that does
// (h) usage; exit 0 ;; *) usage >&2; exit 1 ;;). The loop then only ends
// when there was no option to read, and the parameters are the operands
// already.
func getoptsWithoutShiftEndsEveryOption(in *check.Inspector, w *syntax.WhileClause, funcs map[string]*syntax.FuncDecl) bool {
	if len(w.Do) != 1 {
		return false
	}
	cc, ok := w.Do[0].Cmd.(*syntax.CaseClause)
	if !ok {
		return false
	}
	catchAll := false
	for _, item := range cc.Items {
		if len(item.Stmts) == 0 || item.Op != syntax.Break || !getoptsWithoutShiftEnds(item.Stmts[len(item.Stmts)-1], funcs, 0) {
			return false
		}
		for _, p := range item.Patterns {
			switch getoptsWithoutShiftText(in, p) {
			case "*", "?", `\?`:
				catchAll = true
			}
		}
	}
	return catchAll
}

// getoptsWithoutShiftEnds reports whether a statement ends the script or
// the function: exit, return, a block that ends with one, or a call to a
// function of the file that does.
func getoptsWithoutShiftEnds(s *syntax.Stmt, funcs map[string]*syntax.FuncDecl, depth int) bool {
	if s == nil || depth > 3 {
		return false
	}
	switch c := s.Cmd.(type) {
	case *syntax.Block:
		return len(c.Stmts) > 0 && getoptsWithoutShiftEnds(c.Stmts[len(c.Stmts)-1], funcs, depth+1)
	case *syntax.CallExpr:
		name, _ := check.Static(check.ReliabilityFirst(c))
		if name == "exit" || name == "return" {
			return true
		}
		if fn := funcs[name]; fn != nil {
			return getoptsWithoutShiftEnds(fn.Body, funcs, depth+1)
		}
	}
	return false
}
