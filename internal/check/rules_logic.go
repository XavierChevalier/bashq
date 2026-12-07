package check

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	RegisterFileCheck(logicIdenticalBranches)
	RegisterFileCheck(logicDuplicateCondition)
	RegisterFileCheck(logicIdenticalOperands)
	RegisterFileCheck(logicCollapsibleIf)
	RegisterFileCheck(logicCaseWithoutDefault)
	RegisterFileCheck(logicSelfAssignment)
	RegisterFileCheck(logicBooleanLiteral)
	RegisterFileCheck(logicInvertedCondition)
	RegisterFileCheck(logicConstantCondition)
	RegisterFileCheck(logicInfiniteRecursion)
	RegisterFileCheck(logicShadowedVariable)
}

// logicScope is what one function does with variables.
type logicScope struct {
	locals map[string]syntax.Pos // declared local, where
	used   map[string]bool       // read or assigned
	calls  map[string]bool       // functions it calls
}

// logicShadowedVariable reports a local that hides a global from the
// functions its function calls. Bash scopes are dynamic: while run, which
// declares local count, calls bump, bump's count is run's local, not the
// global count it means to change or read.
//
// A local named like a global is not reported on its own: that is what
// local is for. It is reported when a function called from there (directly
// or not, in the same file) uses the global without declaring it local.
func logicShadowedVariable(in *Inspector) {
	if !in.On("shadowed-variable") {
		return
	}
	globals := logicTopLevelAssigned(in.Tree)
	scopes := map[string]*logicScope{}
	var order []string
	for _, fn := range FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		scopes[fn.Name.Value] = logicScopeOf(fn)
		order = append(order, fn.Name.Value)
	}
	for _, name := range order {
		f := scopes[name]
		var locals []string
		for x := range f.locals {
			locals = append(locals, x)
		}
		sort.Slice(locals, func(i, j int) bool { return f.locals[locals[i]].Offset() < f.locals[locals[j]].Offset() })
		for _, x := range locals {
			if !globals[x] {
				continue
			}
			if user := logicGlobalUser(scopes, name, x); user != "" {
				in.Add("shadowed-variable", f.locals[x], 1, fmt.Sprintf("local %s in %s hides the global %s that %s uses: rename one of them", x, name, x, user))
			}
		}
	}
}

// logicGlobalUser returns a function called from caller, directly or not,
// that uses the variable x without declaring it local, or "". The search
// does not go past a function that declares x local itself.
func logicGlobalUser(scopes map[string]*logicScope, caller, x string) string {
	seen := map[string]bool{caller: true}
	queue := []string{caller}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		var callees []string
		for c := range scopes[cur].calls {
			callees = append(callees, c)
		}
		sort.Strings(callees)
		for _, g := range callees {
			sc, ok := scopes[g]
			if !ok || seen[g] {
				continue
			}
			seen[g] = true
			if _, local := sc.locals[x]; local {
				continue
			}
			if sc.used[x] {
				return g
			}
			queue = append(queue, g)
		}
	}
	return ""
}

// logicScopeOf collects the locals, the variables used and the calls of a
// function, without its nested functions.
func logicScopeOf(fn *syntax.FuncDecl) *logicScope {
	sc := &logicScope{locals: map[string]syntax.Pos{}, used: map[string]bool{}, calls: map[string]bool{}}
	WalkBody(fn, false, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			global := false
			for _, a := range c.Args {
				if a.Name == nil {
					if v, _ := Static(a.Value); strings.HasPrefix(v, "-") && strings.Contains(v, "g") {
						global = true
					}
				}
			}
			switch c.Variant.Value {
			case "local", "declare", "typeset":
				if !global {
					for _, a := range c.Args {
						if a.Name != nil {
							if _, ok := sc.locals[a.Name.Value]; !ok {
								sc.locals[a.Name.Value] = a.Pos()
							}
						}
					}
				}
			}
		case *syntax.Assign:
			if c.Name != nil {
				sc.used[c.Name.Value] = true
			}
		case *syntax.ParamExp:
			if c.Param != nil {
				sc.used[c.Param.Value] = true
			}
		case *syntax.ForClause:
			if it, ok := c.Loop.(*syntax.WordIter); ok {
				sc.used[it.Name.Value] = true
			}
		case *syntax.Word:
			// Arithmetic names: (( count++ ))
			if v := c.Lit(); Identifier.MatchString(v) {
				sc.used[v] = true
			}
		case *syntax.CallExpr:
			if len(c.Args) > 0 {
				if name, ok := Static(c.Args[0]); ok {
					sc.calls[name] = true
				}
			}
		}
		return true
	})
	return sc
}

// logicTopLevelAssigned returns the variables assigned outside functions.
func logicTopLevelAssigned(tree *syntax.File) map[string]bool {
	out := map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.Assign:
			if c.Name != nil {
				out[c.Name.Value] = true
			}
		case *syntax.ForClause:
			if it, ok := c.Loop.(*syntax.WordIter); ok {
				out[it.Name.Value] = true
			}
		}
		return true
	})
	return out
}

// logicInfiniteRecursion reports a function that calls itself as a
// statement of its body, not inside an if, a case, a loop or a list, with
// no return, exit or exec in the statements before: every call makes
// another one, until bash runs out of stack.
func logicInfiniteRecursion(in *Inspector) {
	if !in.On("infinite-recursion") {
		return
	}
	for _, fn := range FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		var body []*syntax.Stmt
		switch b := fn.Body.Cmd.(type) {
		case *syntax.Block:
			body = b.Stmts
		case *syntax.Subshell:
			body = b.Stmts
		}
		for _, s := range body {
			if call, ok := s.Cmd.(*syntax.CallExpr); ok && !s.Background && len(call.Args) > 0 {
				if name, _ := Static(call.Args[0]); name == fn.Name.Value {
					in.Add("infinite-recursion", s.Pos(), 1, fn.Name.Value+" calls itself on every path: it never stops; return before the call when the work is done")
					break
				}
			}
			if logicMayLeave(s) {
				break
			}
		}
	}
}

// logicMayLeave reports whether a statement holds a return, an exit or an
// exec, which may end the function before what follows.
func logicMayLeave(s *syntax.Stmt) bool {
	leaves := false
	syntax.Walk(s, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.CallExpr:
			if len(c.Args) > 0 {
				switch name, _ := Static(c.Args[0]); name {
				case "return", "exit", "exec":
					leaves = true
				}
			}
		}
		return !leaves
	})
	return leaves
}

// logicConstantCondition reports a test whose operands are all literals,
// so its answer never changes: [[ yes ]], [[ -n x ]], [[ 1 -eq 1 ]],
// [ a = b ], (( 2 > 1 )), and if or while on the commands true or false.
// The words true and false alone in a test are boolean-literal's; while
// true and until false are unbounded-loop's; a literal next to an
// expansion ([[ -n "$x " ]]) is ShellCheck's SC2157.
func logicConstantCondition(in *Inspector) {
	if !in.On("constant-condition") {
		return
	}
	report := func(pos syntax.Pos) {
		in.Add("constant-condition", pos, 1, "this condition is made of literals: its answer never changes")
	}
	isBoolWord := func(w *syntax.Word) bool {
		v, ok := Static(w)
		return ok && (v == "true" || v == "false")
	}
	handled := map[syntax.Node]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.TestClause:
			if w, ok := c.X.(*syntax.Word); ok && isBoolWord(w) {
				return true
			}
			if logicLiteralTest(c.X) {
				report(c.Left)
			}
		case *syntax.CallExpr:
			if len(c.Args) < 2 {
				return true
			}
			name, _ := Static(c.Args[0])
			args := c.Args[1:]
			if name == "[" {
				args = args[:len(args)-1]
			} else if name != "test" {
				return true
			}
			if len(args) == 0 || (len(args) == 1 && isBoolWord(args[0])) {
				return true
			}
			for _, w := range args {
				v, ok := Static(w)
				if !ok || (len(v) == 2 && v[0] == '-' && !logicStringTestOperators[v]) {
					return true // an expansion, or a file test (-f, -d…)
				}
			}
			report(c.Pos())
		case *syntax.IfClause:
			if _, constant := logicConstantStatus(c.Cond); constant {
				handled[c.Cond[0].Cmd] = true
				report(c.Cond[0].Pos())
			}
		case *syntax.WhileClause:
			succeeds, constant := logicConstantStatus(c.Cond)
			if !constant {
				return true
			}
			handled[c.Cond[0].Cmd] = true
			// A loop that never ends is unbounded-loop's; one that never
			// runs is this rule's.
			if succeeds == c.Until {
				report(c.Cond[0].Pos())
			}
		case *syntax.ArithmCmd:
			if !handled[c] && logicLiteralArithm(c.X) {
				report(c.Left)
			}
		}
		return true
	})
}

// logicConstantStatus tells whether a condition is one constant command
// (true, false, or an arithmetic test of literals) and whether it succeeds.
func logicConstantStatus(cond []*syntax.Stmt) (succeeds, constant bool) {
	if len(cond) != 1 || cond[0].Background || len(cond[0].Redirs) > 0 {
		return false, false
	}
	switch c := cond[0].Cmd.(type) {
	case *syntax.CallExpr:
		if len(c.Args) != 1 || len(c.Assigns) > 0 {
			return false, false
		}
		switch v, _ := Static(c.Args[0]); v {
		case "true", ":":
			succeeds = true
		case "false":
		default:
			return false, false
		}
	case *syntax.ArithmCmd:
		w, ok := c.X.(*syntax.Word)
		if !ok || !logicLiteralArithm(c.X) {
			return false, false
		}
		succeeds = strings.Trim(w.Lit(), "0") != ""
	default:
		return false, false
	}
	return succeeds != cond[0].Negated, true
}

// logicLiteralTest reports whether a [[ ]] expression has only literal
// operands.
func logicLiteralTest(x syntax.TestExpr) bool {
	switch t := x.(type) {
	case *syntax.Word:
		_, ok := Static(t)
		return ok
	case *syntax.UnaryTest:
		switch t.Op {
		case syntax.TsNempStr, syntax.TsEmpStr, syntax.TsNot:
			return logicLiteralTest(t.X)
		}
		return false // file tests read the disk
	case *syntax.BinaryTest:
		switch t.Op {
		case syntax.TsNewer, syntax.TsOlder, syntax.TsDevIno:
			return false
		}
		return logicLiteralTest(t.X) && logicLiteralTest(t.Y)
	case *syntax.ParenTest:
		return logicLiteralTest(t.X)
	}
	return false
}

// logicLiteralArithm reports whether an arithmetic expression only holds
// numbers.
func logicLiteralArithm(x syntax.ArithmExpr) bool {
	switch a := x.(type) {
	case *syntax.Word:
		v, ok := Static(a)
		return ok && v != "" && strings.Trim(v, "0123456789") == ""
	case *syntax.BinaryArithm:
		if isArithmAssign(a.Op) {
			return false
		}
		return logicLiteralArithm(a.X) && logicLiteralArithm(a.Y)
	case *syntax.UnaryArithm:
		if a.Op == syntax.Inc || a.Op == syntax.Dec {
			return false
		}
		return logicLiteralArithm(a.X)
	case *syntax.ParenArithm:
		return logicLiteralArithm(a.X)
	}
	return false
}

// logicOppositeTests are the [[ ]] operators that have an opposite.
var logicOppositeTests = map[syntax.BinTestOperator]string{
	syntax.TsMatch: "!=", syntax.TsMatchShort: "!=", syntax.TsNoMatch: "==",
	syntax.TsEql: "-ne", syntax.TsNeq: "-eq", syntax.TsLss: "-ge", syntax.TsGeq: "-lt",
	syntax.TsLeq: "-gt", syntax.TsGtr: "-le",
}

// logicOppositeArithm are the arithmetic comparisons and their opposite.
var logicOppositeArithm = map[syntax.BinAritOperator]string{
	syntax.Eql: "!=", syntax.Neq: "==", syntax.Lss: ">=", syntax.Geq: "<", syntax.Leq: ">", syntax.Gtr: "<=",
}

// logicInvertedCondition reports a negated comparison that has an opposite
// operator: ! [[ a != b ]] is [[ a == b ]], ! (( a < b )) is (( a >= b )).
func logicInvertedCondition(in *Inspector) {
	if !in.On("inverted-condition") {
		return
	}
	report := func(pos syntax.Pos, op string) {
		in.Add("inverted-condition", pos, 1, "negated comparison: use "+op+" instead of the !")
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Stmt:
			if !c.Negated {
				return true
			}
			switch x := c.Cmd.(type) {
			case *syntax.TestClause:
				if b, ok := x.X.(*syntax.BinaryTest); ok {
					if op, ok := logicOppositeTests[b.Op]; ok {
						report(c.Position, op)
					}
				}
			case *syntax.ArithmCmd:
				if b, ok := logicUnparen(x.X).(*syntax.BinaryArithm); ok {
					if op, ok := logicOppositeArithm[b.Op]; ok {
						report(c.Position, op)
					}
				}
			}
		case *syntax.UnaryTest:
			if c.Op != syntax.TsNot {
				return true
			}
			x := c.X
			for {
				p, ok := x.(*syntax.ParenTest)
				if !ok {
					break
				}
				x = p.X
			}
			if b, ok := x.(*syntax.BinaryTest); ok {
				if op, ok := logicOppositeTests[b.Op]; ok {
					report(c.OpPos, op)
				}
			}
		case *syntax.UnaryArithm:
			if c.Op != syntax.Not {
				return true
			}
			if b, ok := logicUnparen(c.X).(*syntax.BinaryArithm); ok {
				if op, ok := logicOppositeArithm[b.Op]; ok {
					report(c.OpPos, op)
				}
			}
		}
		return true
	})
}

func logicUnparen(x syntax.ArithmExpr) syntax.ArithmExpr {
	for {
		p, ok := x.(*syntax.ParenArithm)
		if !ok {
			return x
		}
		x = p.X
	}
}

// logicBooleanLiteral reports the two traps of true and false in bash:
//
//   - the word alone in a test, [[ false ]], [ false ], test false: a
//     non-empty string, always true;
//   - a variable that only ever holds true or false, run as a condition,
//     if $flag: its value runs as a command, whatever it holds.
//
// [[ $flag == true ]] is the safe idiom, and is not reported.
func logicBooleanLiteral(in *Inspector) {
	if !in.On("boolean-literal") {
		return
	}
	isBool := func(w *syntax.Word) bool {
		v, ok := Static(w)
		return ok && (v == "true" || v == "false")
	}
	flags := logicBooleanVariables(in.Tree)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.TestClause:
			if w, ok := c.X.(*syntax.Word); ok && isBool(w) {
				in.Add("boolean-literal", w.Pos(), 1, "[[ "+w.Lit()+" ]] is always true: a non-empty string; run the command, or compare a variable with == "+w.Lit())
			}
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				return true
			}
			name, _ := Static(c.Args[0])
			if (name == "[" && len(c.Args) == 3 || name == "test" && len(c.Args) == 2) && isBool(c.Args[1]) {
				v, _ := Static(c.Args[1])
				test := "[ " + v + " ]"
				if name == "test" {
					test = "test " + v
				}
				in.Add("boolean-literal", c.Args[1].Pos(), 1, test+" is always true: a non-empty string; run the command, or compare a variable with = "+v)
			}
			if len(c.Assigns) == 0 && len(c.Args) == 1 {
				if v := logicPlainExpansionOf(c.Args[0]); v != "" && flags[v] {
					in.Add("boolean-literal", c.Pos(), 1, "$"+v+" runs its value as a command: test it with [[ $"+v+" == true ]]")
				}
			}
		}
		return true
	})
}

// logicBooleanVariables returns the variables that are only ever assigned
// the words true or false in a file.
func logicBooleanVariables(tree *syntax.File) map[string]bool {
	flags := map[string]bool{}
	other := map[string]bool{}
	note := func(a *syntax.Assign) {
		if a.Name == nil {
			return
		}
		if v, ok := Static(a.Value); ok && (v == "true" || v == "false") && a.Index == nil && !a.Append {
			flags[a.Name.Value] = true
		} else if !a.Naked {
			other[a.Name.Value] = true
		}
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CallExpr:
			for _, a := range c.Assigns {
				note(a)
			}
		case *syntax.DeclClause:
			for _, a := range c.Args {
				note(a)
			}
		case *syntax.ForClause:
			if it, ok := c.Loop.(*syntax.WordIter); ok {
				other[it.Name.Value] = true
			}
		}
		return true
	})
	for name := range other {
		delete(flags, name)
	}
	return flags
}

// logicSelfAssignment reports x=$x, x="${x}": the assignment changes
// nothing. local x=$x and export X=$X are not reported: they copy the value
// into a new scope, or export it.
func logicSelfAssignment(in *Inspector) {
	if !in.On("self-assignment") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) > 0 {
			return true
		}
		for _, a := range c.Assigns {
			if a.Name == nil || a.Append || a.Index != nil || a.Array != nil || a.Value == nil {
				continue
			}
			if logicPlainExpansionOf(a.Value) == a.Name.Value {
				in.Add("self-assignment", a.Pos(), 1, a.Name.Value+" is assigned its own value: the line does nothing")
			}
		}
		return true
	})
}

// logicPlainExpansionOf returns the name of the variable a word expands, if
// it is only that: $x, ${x}, "$x", "${x}". Otherwise "".
func logicPlainExpansionOf(w *syntax.Word) string {
	if len(w.Parts) != 1 {
		return ""
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok {
		if len(dq.Parts) != 1 {
			return ""
		}
		part = dq.Parts[0]
	}
	p, ok := part.(*syntax.ParamExp)
	if !ok || p.Param == nil || p.Excl || p.Length || p.Width || p.Index != nil || p.Slice != nil || p.Repl != nil || p.Exp != nil {
		return ""
	}
	return p.Param.Value
}

// logicCaseWithoutDefault reports a case on an argument ($1, ${2}, "$@"…)
// with no catch-all item: an unexpected argument falls through silently.
// A pattern * anywhere in the case counts as the catch-all.
func logicCaseWithoutDefault(in *Inspector) {
	if !in.On("case-without-default") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CaseClause)
		if !ok || !logicHoldsArgument(c.Word) {
			return true
		}
		for _, item := range c.Items {
			if logicCatchAll(item) {
				return true
			}
		}
		in.Add("case-without-default", c.Case, 1, "case on an argument with no *) branch: an unexpected value passes silently; add *) with an error")
		return true
	})
}

// logicCatchAll reports whether a case item matches anything: *).
func logicCatchAll(item *syntax.CaseItem) bool {
	for _, p := range item.Patterns {
		if v, ok := Static(p); ok && v == "*" && p.Lit() == "*" {
			return true
		}
	}
	return false
}

// logicHoldsArgument reports whether a word expands a positional parameter.
func logicHoldsArgument(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.CmdSubst, *syntax.ProcSubst:
			return false // the case is on the command's output
		}
		if p, ok := n.(*syntax.ParamExp); ok && p.Param != nil {
			v := p.Param.Value
			if v == "@" || v == "*" || (v != "0" && strings.Trim(v, "0123456789") == "") {
				found = true
			}
		}
		return !found
	})
	return found
}

// logicCollapsibleIf reports an if with no elif or else whose body is only
// another if with no elif or else: if a && b says the same with one level
// of nesting less.
func logicCollapsibleIf(in *Inspector) {
	if !in.On("collapsible-if") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.IfClause)
		if !ok || c.Else != nil || logicIsElse(in.Src, c) || len(c.Then) != 1 {
			return true
		}
		inner, ok := c.Then[0].Cmd.(*syntax.IfClause)
		if ok && inner.Else == nil && !c.Then[0].Negated && !c.Then[0].Background && len(c.Then[0].Redirs) == 0 {
			in.Add("collapsible-if", c.Position, 1, "this if only holds another if: join their conditions with &&")
		}
		return true
	})
}

// logicIdenticalOperands reports an operator whose two sides are the same:
// [[ $a == $a ]] is always true, (( n - n )) always 0, a test && the same
// test is the test. A side with a command substitution or $RANDOM may
// differ and is not reported; two literals (test yes = yes) are
// constant-condition's.
func logicIdenticalOperands(in *Inspector) {
	if !in.On("identical-operands") {
		return
	}
	report := func(pos syntax.Pos, op string) {
		in.Add("identical-operands", pos, 1, "both sides of "+op+" are the same: one of them is probably a typo")
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.BinaryTest:
			if c.Op != syntax.TsReMatch && !logicLiteralTest(c.X) && logicStable(c.X) && logicPrint(c.X) == logicPrint(c.Y) {
				report(c.OpPos, c.Op.String())
			}
		case *syntax.BinaryArithm:
			switch c.Op {
			case syntax.Sub, syntax.Quo, syntax.Rem, syntax.Eql, syntax.Neq, syntax.Lss, syntax.Gtr,
				syntax.Leq, syntax.Geq, syntax.AndArit, syntax.OrArit, syntax.Xor, syntax.And, syntax.Or:
				if !logicLiteralArithm(c.X) && logicStable(c.X) && logicPrint(c.X) == logicPrint(c.Y) {
					report(c.OpPos, c.Op.String())
				}
			}
		case *syntax.CallExpr:
			// [ x op y ] and test x op y
			args := c.Args
			if len(args) == 0 {
				return true
			}
			name, _ := Static(args[0])
			switch {
			case name == "[" && len(args) == 5:
				args = args[1:4]
			case name == "test" && len(args) == 4:
				args = args[1:4]
			default:
				return true
			}
			op, _ := Static(args[1])
			if _, literal := Static(args[0]); literal {
				return true // constant-condition's
			}
			if logicTestOperators[op] && logicStable(args[0]) && logicPrint(args[0]) == logicPrint(args[2]) {
				report(args[1].Pos(), op)
			}
		case *syntax.BinaryCmd:
			if (c.Op == syntax.AndStmt || c.Op == syntax.OrStmt) && logicPureStmt(c.X) && logicPureStmt(c.Y) &&
				logicPrint(c.X) == logicPrint(c.Y) {
				report(c.OpPos, c.Op.String())
			}
		}
		return true
	})
}

// logicTestOperators are the binary operators of [ and test.
var logicTestOperators = map[string]bool{
	"=": true, "==": true, "!=": true, "-eq": true, "-ne": true, "-lt": true, "-le": true,
	"-gt": true, "-ge": true, "-nt": true, "-ot": true, "-ef": true, "-a": true, "-o": true,
}

// logicStringTestOperators are the operators of [ and test that read no
// file.
var logicStringTestOperators = map[string]bool{
	"-n": true, "-z": true, "-eq": true, "-ne": true, "-lt": true, "-le": true,
	"-gt": true, "-ge": true, "-a": true, "-o": true,
}

// logicStable reports whether evaluating a node twice gives the same value:
// no command substitution, no $RANDOM, no assignment or increment.
func logicStable(node syntax.Node) bool {
	stable := true
	syntax.Walk(node, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.CmdSubst, *syntax.ProcSubst:
			stable = false
		case *syntax.UnaryArithm:
			if x.Op == syntax.Inc || x.Op == syntax.Dec {
				stable = false
			}
		case *syntax.BinaryArithm:
			if isArithmAssign(x.Op) {
				stable = false
			}
		case *syntax.ParamExp:
			if x.Param != nil && (x.Param.Value == "RANDOM" || x.Param.Value == "SRANDOM" || x.Param.Value == "SECONDS") {
				stable = false
			}
		case *syntax.Word:
			if x.Lit() == "RANDOM" || x.Lit() == "SRANDOM" {
				stable = false // (( RANDOM - RANDOM ))
			}
		}
		return stable
	})
	return stable
}

// logicDuplicateCondition reports an elif whose condition is the same as an
// earlier one of its chain: its branch never runs. Only conditions made of
// tests count: a command (read, shift, a function) may answer differently
// the second time.
func logicDuplicateCondition(in *Inspector) {
	if !in.On("duplicate-condition") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.IfClause)
		if !ok || logicIsElse(in.Src, c) {
			return true
		}
		seen := map[string]bool{}
		for e := c; e != nil; e = e.Else {
			if len(e.Cond) == 0 || !logicPureCondition(e.Cond) {
				continue
			}
			cond := logicPrintStmts(e.Cond)
			if seen[cond] {
				in.Add("duplicate-condition", e.Position, 1, "this condition was already tested earlier in the chain: its branch never runs")
			}
			seen[cond] = true
		}
		return true
	})
}

// logicPureCondition reports whether a condition is made of tests only
// ([[ ]], [ ], test, (( ))), joined with &&, || and !, with no command
// substitution: evaluating it twice gives the same answer.
func logicPureCondition(stmts []*syntax.Stmt) bool {
	for _, s := range stmts {
		if !logicPureStmt(s) {
			return false
		}
	}
	return true
}

func logicPureStmt(s *syntax.Stmt) bool {
	if s.Background || len(s.Redirs) > 0 {
		return false
	}
	switch c := s.Cmd.(type) {
	case *syntax.BinaryCmd:
		if c.Op != syntax.AndStmt && c.Op != syntax.OrStmt {
			return false
		}
		return logicPureStmt(c.X) && logicPureStmt(c.Y)
	case *syntax.TestClause, *syntax.ArithmCmd:
	case *syntax.CallExpr:
		if len(c.Args) == 0 || len(c.Assigns) > 0 {
			return false
		}
		if name, _ := Static(c.Args[0]); name != "[" && name != "test" {
			return false
		}
	default:
		return false
	}
	// No $( … ), increment, assignment or $RANDOM, also bare in (( )).
	return logicStable(s)
}

// logicPrint prints nodes canonically, comments aside: two pieces of code
// that print alike do the same thing, whatever their layout.
func logicPrint(nodes ...syntax.Node) string {
	var b bytes.Buffer
	printer := syntax.NewPrinter()
	for _, n := range nodes {
		switch x := n.(type) {
		case *syntax.Stmt:
			copied := *x
			copied.Comments = nil
			n = &copied
		case syntax.TestExpr:
			n = &syntax.TestClause{X: x} // the printer prints no bare test
		case syntax.ArithmExpr:
			if _, word := x.(*syntax.Word); !word {
				n = &syntax.ArithmCmd{X: x} // nor a bare arithmetic expression
			}
		}
		printer.Print(&b, n)
		b.WriteByte('\n')
	}
	return b.String()
}

func logicPrintStmts(stmts []*syntax.Stmt) string {
	nodes := make([]syntax.Node, len(stmts))
	for i, s := range stmts {
		nodes[i] = s
	}
	return logicPrint(nodes...)
}

// logicIdenticalBranches reports a branch of an if chain or a case whose
// body is the same as an earlier branch's.
func logicIdenticalBranches(in *Inspector) {
	if !in.On("identical-branches") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			if c.Position.IsValid() && logicIsElse(in.Src, c) {
				return true // visited from its chain head
			}
			seen := map[string]bool{}
			for e := c; e != nil; e = e.Else {
				if len(e.Then) == 0 {
					continue
				}
				body := logicPrintStmts(e.Then)
				if seen[body] {
					in.Add("identical-branches", e.Position, 1, "this branch does the same as an earlier one: merge their conditions")
				}
				seen[body] = true
			}
		case *syntax.CaseClause:
			seen := map[string]bool{}
			for _, item := range c.Items {
				if len(item.Stmts) == 0 || item.Op != syntax.Break {
					continue // ;& and ;;& fall through: the body is not the branch
				}
				body := logicPrintStmts(item.Stmts)
				if seen[body] {
					in.Add("identical-branches", item.Patterns[0].Pos(), 1, "this branch does the same as an earlier one: join their patterns (a|b)")
				}
				seen[body] = true
			}
		}
		return true
	})
}

// lineIsElse reports whether an if clause is the elif or else of a chain:
// its keyword is not "if".
func logicIsElse(src []byte, c *syntax.IfClause) bool {
	off := int(c.Position.Offset())
	return off < len(src) && !strings.HasPrefix(string(src[off:]), "if")
}

func init() { RegisterFileCheck(logicLoopVariableModified) }

// logicLoopVariableModified reports an assignment, in the body of a for
// loop, to the loop's own variable: the next iteration overwrites it, and a
// reader no longer knows which value the body works on.
func logicLoopVariableModified(in *Inspector) {
	if !in.On("loop-variable-modified") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		loop, ok := n.(*syntax.ForClause)
		if !ok {
			return true
		}
		iter, ok := loop.Loop.(*syntax.WordIter)
		if !ok {
			return true
		}
		name := iter.Name.Value
		report := func(pos syntax.Pos) {
			in.Add("loop-variable-modified", pos, 1, name+" is the loop variable and is assigned in the loop: use another variable")
		}
		for _, s := range loop.Do {
			syntax.Walk(s, func(n syntax.Node) bool {
				switch c := n.(type) {
				case *syntax.FuncDecl, *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
					return false
				case *syntax.DeclClause:
					// local f=…: the loop assigns that same local on the
					// next iteration, and a bare local f empties f the
					// first time. export and readonly keep the value.
					switch c.Variant.Value {
					case "local", "declare", "typeset":
					default:
						return false
					}
					for _, a := range c.Args {
						if a.Name == nil {
							if v, _ := Static(a.Value); strings.HasPrefix(v, "-") && strings.ContainsAny(v, "pfF") {
								return false // declare -p f, -f: no assignment
							}
						}
					}
					for _, a := range c.Args {
						if a.Name != nil && a.Name.Value == name {
							report(a.Pos())
						}
					}
					return false
				case *syntax.CallExpr:
					if len(c.Args) == 0 {
						for _, a := range c.Assigns {
							if a.Name != nil && a.Name.Value == name {
								report(a.Pos())
							}
						}
						return true
					}
					builtin, _ := Static(c.Args[0])
					for _, w := range assignedBy(builtin, c.Args[1:]) {
						if v, _ := Static(w); v == name {
							report(w.Pos())
						}
					}
				case *syntax.ForClause:
					if it, ok := c.Loop.(*syntax.WordIter); ok && it.Name.Value == name {
						report(it.Name.Pos())
					}
				case *syntax.BinaryArithm:
					if w, ok := c.X.(*syntax.Word); ok && isArithmAssign(c.Op) && w.Lit() == name {
						report(w.Pos())
					}
				case *syntax.UnaryArithm:
					if w, ok := c.X.(*syntax.Word); ok && (c.Op == syntax.Inc || c.Op == syntax.Dec) && w.Lit() == name {
						report(w.Pos())
					}
				}
				return true
			})
		}
		return true
	})
}

func init() { RegisterFileCheck(logicArithmeticErrexit) }

// logicErrexit reports whether a script turns errexit on: in its shebang
// (#!/bin/bash -e) or with a set at its top level.
func logicErrexit(in *Inspector) bool {
	on := map[string]bool{}
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		setOptions(strings.Fields(strings.TrimPrefix(in.Lines[0], "#!")), on)
	}
	for _, s := range in.Tree.Stmts {
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			continue
		}
		if name, _ := Static(c.Args[0]); name != "set" {
			continue
		}
		var args []string
		for _, w := range c.Args[1:] {
			v, _ := Static(w)
			args = append(args, v)
		}
		setOptions(args, on)
	}
	return on["errexit"]
}

// logicArithmeticErrexit reports, in a script with set -e, an arithmetic
// command whose value can be 0: (( i++ )) when i is 0, (( n = 0 )),
// (( a - b )), let i++. A value of 0 is a status of 1, and set -e stops the
// script there. Comparisons ((( a < b ))) and logical tests are left alone:
// written as statements they are asserts, stopping is what they mean. So
// are commands in a condition or a list (|| true), and pre-increments
// ((( ++i )), 0 only when i was -1).
func logicArithmeticErrexit(in *Inspector) {
	if !in.On("arithmetic-errexit") || !logicErrexit(in) {
		return
	}
	report := func(pos syntax.Pos) {
		in.Add("arithmetic-errexit", pos, 1, "this arithmetic command fails when its value is 0, and set -e stops the script: write i=$((i + 1)), or add || true")
	}
	var visit func(stmts []*syntax.Stmt)
	visit = func(stmts []*syntax.Stmt) {
		for _, s := range stmts {
			if !s.Negated {
				switch c := s.Cmd.(type) {
				case *syntax.ArithmCmd:
					if logicMayBeZero(c.X) {
						report(c.Left)
					}
				case *syntax.LetClause:
					if len(c.Exprs) > 0 && logicMayBeZero(c.Exprs[len(c.Exprs)-1]) {
						report(c.Let)
					}
				}
			}
			// Bodies run under set -e; conditions and lists do not stop it.
			switch c := s.Cmd.(type) {
			case *syntax.Block:
				visit(c.Stmts)
			case *syntax.Subshell:
				visit(c.Stmts)
			case *syntax.IfClause:
				for e := c; e != nil; e = e.Else {
					visit(e.Then)
				}
			case *syntax.WhileClause:
				visit(c.Do)
			case *syntax.ForClause:
				visit(c.Do)
			case *syntax.CaseClause:
				for _, item := range c.Items {
					visit(item.Stmts)
				}
			case *syntax.FuncDecl:
				visit([]*syntax.Stmt{c.Body})
			}
		}
	}
	visit(in.Tree.Stmts)
}

// logicMayBeZero reports whether an arithmetic expression, used as a
// command, can be 0: an assignment, a post-increment, a computation. Not a
// comparison or a logical test (an assert), nor a non-zero number.
func logicMayBeZero(x syntax.ArithmExpr) bool {
	switch a := logicUnparen(x).(type) {
	case *syntax.BinaryArithm:
		switch a.Op {
		case syntax.Eql, syntax.Neq, syntax.Lss, syntax.Gtr, syntax.Leq, syntax.Geq, syntax.AndArit, syntax.OrArit:
			return false
		case syntax.Comma:
			return logicMayBeZero(a.Y)
		}
		return true
	case *syntax.UnaryArithm:
		switch a.Op {
		case syntax.Not:
			return false
		case syntax.Inc, syntax.Dec:
			return a.Post
		}
		return true
	case *syntax.Word:
		v, ok := Static(a)
		return !ok || strings.Trim(v, "0") == ""
	}
	return true
}

func init() { RegisterFileCheck(logicMissingDoubleDash) }

// logicDashCommands take file operands; the value is how many operands
// come before the files (chmod's mode, chown's owner).
var logicDashCommands = map[string]int{
	"rm": 0, "cp": 0, "mv": 0, "ln": 0, "touch": 0, "mkdir": 0, "rmdir": 0, "cat": 0, "ls": 0,
	"chmod": 1, "chown": 1, "chgrp": 1, "grep": 0,
}

// logicGrepValueOptions are grep's options followed by a value.
var logicGrepValueOptions = map[string]bool{"-e": true, "-f": true, "-m": true, "-A": true, "-B": true, "-C": true, "-d": true, "-D": true}

// logicMissingDoubleDash reports a file command (rm, cp, mv, ln, chmod…,
// and grep's pattern) whose first operand starts with an expansion and is
// not preceded by --: a value starting with - is read as an option.
// rm "$f" removes the wrong thing when f is -rf. A word that starts with a
// literal ("./$f", "/srv/$f") is safe, and so are grep -e and grep -f.
// So is a word that starts with a variable that, in the whole file, is only
// ever assigned a path starting with /, ./ or ~, or the output of mktemp,
// pwd, realpath, readlink -f or dirname of such a path or of the script's
// own, or loops over such paths.
func logicMissingDoubleDash(in *Inspector) {
	if !in.On("missing-double-dash") {
		return
	}
	safe := logicSafePathVariables(in.Tree)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := Command(c)
		skip, ok := logicDashCommands[name]
		if !ok {
			return true
		}
		for i := 0; i < len(args); i++ {
			w := args[i]
			v, isStatic := Static(w)
			if isStatic {
				if v == "--" {
					return true
				}
				if strings.HasPrefix(v, "-") && len(v) > 1 {
					if name == "grep" && (v == "-e" || v == "-f" || strings.HasPrefix(v, "--regexp") || strings.HasPrefix(v, "--file")) {
						skip = -1 // the pattern is given: the operands are files
					}
					if name == "grep" && logicGrepValueOptions[v] {
						i++
					}
					continue
				}
			}
			if skip > 0 {
				skip--
				continue
			}
			if lead := logicLeadingVariable(w); lead == "@" || lead == "*" {
				return true // a wrapper passing its own arguments, options included
			}
			if Prefix(w) == "" && !isStatic && !safe[logicLeadingVariable(w)] {
				what := "a file"
				if name == "grep" && skip == 0 {
					what = "the pattern"
				}
				in.Add("missing-double-dash", w.Pos(), 1, fmt.Sprintf("%s takes %s from an expansion: a value starting with - is read as an option; put -- before it", name, what))
				return true
			}
			if name == "grep" && skip == 0 {
				skip = -1 // after the pattern, files
			}
		}
		return true
	})
}

func init() { RegisterFileCheck(logicGlobWithoutNullglob) }

// logicGlobWithoutNullglob reports a for loop over a glob (for f in *.log)
// in a file that never sets nullglob or failglob, when the body does not
// start by checking the file exists: with no match, bash runs the body once
// with the pattern itself, *.log, as the file name.
func logicGlobWithoutNullglob(in *Inspector) {
	if !in.On("glob-without-nullglob") || logicSetsNullglob(in.Tree) {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		loop, ok := n.(*syntax.ForClause)
		if !ok {
			return true
		}
		iter, ok := loop.Loop.(*syntax.WordIter)
		if !ok {
			return true
		}
		for _, w := range iter.Items {
			if !logicHasGlob(w) {
				continue
			}
			if len(loop.Do) > 0 && logicChecksExists(loop.Do[0], iter.Name.Value) {
				return true
			}
			in.Add("glob-without-nullglob", loop.ForPos, 1, "with no match, the loop runs once on the pattern itself: shopt -s nullglob, or start the body with [[ -e $"+iter.Name.Value+" ]] || continue")
			return true
		}
		return true
	})
}

// logicSetsNullglob reports whether a file runs shopt -s nullglob or
// failglob anywhere.
func logicSetsNullglob(tree *syntax.File) bool {
	found := false
	syntax.Walk(tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) < 3 {
			return !found
		}
		if name, _ := Static(c.Args[0]); name != "shopt" {
			return !found
		}
		set := false
		for _, w := range c.Args[1:] {
			switch v, _ := Static(w); v {
			case "-s":
				set = true
			case "nullglob", "failglob":
				found = found || set
			}
		}
		return !found
	})
	return found
}

// logicHasGlob reports whether a word holds an unquoted glob: *, ?, [ or
// an extended glob.
func logicHasGlob(w *syntax.Word) bool {
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			if strings.ContainsAny(p.Value, "*?[") {
				return true
			}
		case *syntax.ExtGlob:
			return true
		}
	}
	return false
}

// logicFileTests are the unary operators of [[ ]], [ and test that check
// a path.
var logicFileTests = map[string]bool{
	"-e": true, "-f": true, "-d": true, "-r": true, "-w": true, "-x": true, "-s": true, "-L": true,
	"-h": true, "-a": true, "-b": true, "-c": true, "-p": true, "-S": true,
}

// logicChecksExists reports whether a statement tests a path built from
// the variable name: [[ -e $f ]] || continue, if [ -f "$f" ]; then.
func logicChecksExists(s *syntax.Stmt, name string) bool {
	found := false
	mentions := func(node syntax.Node) bool {
		m := false
		syntax.Walk(node, func(n syntax.Node) bool {
			if p, ok := n.(*syntax.ParamExp); ok && p.Param != nil && p.Param.Value == name {
				m = true
			}
			return !m
		})
		return m
	}
	syntax.Walk(s, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.UnaryTest:
			if logicFileTests[c.Op.String()] && mentions(c.X) {
				found = true
			}
		case *syntax.CallExpr:
			if len(c.Args) >= 3 {
				if name, _ := Static(c.Args[0]); name == "[" || name == "test" {
					for i, w := range c.Args[1 : len(c.Args)-1] {
						if v, _ := Static(w); logicFileTests[v] && mentions(c.Args[i+2]) {
							found = true
						}
					}
				}
			}
		}
		return !found
	})
	return found
}

func init() { RegisterFileCheck(logicReadWithoutIFS) }

// logicReadWithoutIFS reports while read into one variable without IFS=:
// read trims the blanks at both ends of every line (and with no -r, eats
// backslashes). With several variables, splitting on IFS is the point and
// nothing is reported; nor is read -a.
func logicReadWithoutIFS(in *Inspector) {
	if !in.On("read-without-ifs") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		loop, ok := n.(*syntax.WhileClause)
		if !ok {
			return true
		}
		for _, s := range loop.Cond {
			syntax.Walk(s, func(n syntax.Node) bool {
				c, ok := n.(*syntax.CallExpr)
				if !ok || len(c.Args) == 0 {
					return true
				}
				if name, _ := Static(c.Args[0]); name != "read" {
					return true
				}
				for _, a := range c.Assigns {
					if a.Name != nil && a.Name.Value == "IFS" {
						return true
					}
				}
				for _, w := range c.Args[1:] {
					if v, _ := Static(w); strings.HasPrefix(v, "-") && strings.Contains(v, "a") {
						return true // read -a: an array, split on purpose
					}
				}
				if names := assignedBy("read", c.Args[1:]); len(names) == 1 {
					v, _ := Static(names[0])
					in.Add("read-without-ifs", c.Pos(), 1, "read trims the blanks around each line: write while IFS= read -r "+v)
				}
				return true
			})
		}
		return true
	})
}

func init() { RegisterFileCheck(logicErrorToStdout) }

// logicErrorWords start or mark an error message.
var logicErrorWords = regexp.MustCompile(`(?i)^\s*(error|fatal|failed|failure|cannot|can't|could not|couldn't|unable to)\b|(?i)\berror:`)

// logicErrorToStdout reports an error message written to standard output,
// where it mixes with the data a caller reads, instead of standard error:
//
//   - echo or printf of a text that reads as an error (error…, fatal…,
//     failed…, cannot…, unable to…, or with error: in it);
//   - echo or printf right before an exit or a return with a non-zero
//     status, in the same block: the message of a failure.
//
// Not reported: output redirected to stderr (>&2, 1>&2, >/dev/stderr),
// itself or around its block, function or loop; output captured by $( … )
// or piped; any other redirection, which sends it elsewhere on purpose.
func logicErrorToStdout(in *Inspector) {
	if !in.On("error-to-stdout") {
		return
	}
	var visit func(stmts []*syntax.Stmt)
	visitStmt := func(s *syntax.Stmt) {
		visit([]*syntax.Stmt{s})
	}
	visit = func(stmts []*syntax.Stmt) {
		for i, s := range stmts {
			if logicRedirectsStdout(s) {
				continue // its output, and all of it inside, goes elsewhere
			}
			switch c := s.Cmd.(type) {
			case *syntax.CallExpr:
				if text, ok := logicMessage(c); ok {
					failing := i+1 < len(stmts) && logicFailingExit(stmts[i+1])
					if failing || logicErrorWords.MatchString(text) {
						in.Add("error-to-stdout", s.Pos(), 1, "error message written to standard output: add >&2")
					}
				}
			case *syntax.Block:
				visit(c.Stmts)
			case *syntax.IfClause:
				for e := c; e != nil; e = e.Else {
					visit(e.Then)
				}
			case *syntax.WhileClause:
				visit(c.Do)
			case *syntax.ForClause:
				visit(c.Do)
			case *syntax.CaseClause:
				for _, item := range c.Items {
					visit(item.Stmts)
				}
			case *syntax.Subshell:
				visit(c.Stmts)
			case *syntax.FuncDecl:
				visitStmt(c.Body)
			case *syntax.BinaryCmd:
				if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
					visitStmt(c.X)
					visitStmt(c.Y)
				}
			}
		}
	}
	visit(in.Tree.Stmts)
}

// logicRedirectsStdout reports whether a statement sends its standard
// output elsewhere: to stderr, a file, or /dev/null.
func logicRedirectsStdout(s *syntax.Stmt) bool {
	for _, r := range s.Redirs {
		fd := "1"
		if r.N != nil {
			fd = r.N.Value
		}
		switch r.Op {
		case syntax.RdrOut, syntax.AppOut, syntax.DplOut, syntax.RdrAll, syntax.AppAll, syntax.RdrClob:
			if fd == "1" || r.Op == syntax.RdrAll || r.Op == syntax.AppAll {
				return true
			}
		}
	}
	return false
}

// logicMessage returns the text of an echo or printf, up to its first
// expansion.
func logicMessage(c *syntax.CallExpr) (string, bool) {
	if len(c.Args) < 2 {
		return "", false
	}
	name, _ := Static(c.Args[0])
	if name != "echo" && name != "printf" {
		return "", false
	}
	for _, w := range c.Args[1:] {
		if v, ok := Static(w); ok && strings.HasPrefix(v, "-") && len(v) > 1 {
			continue // echo -e, printf --
		}
		return Prefix(w), true
	}
	return "", false
}

// logicFailingExit reports whether a statement is exit or return with a
// non-zero literal status.
func logicFailingExit(s *syntax.Stmt) bool {
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Args) != 2 {
		return false
	}
	name, _ := Static(c.Args[0])
	status, ok := Static(c.Args[1])
	return (name == "exit" || name == "return") && ok && strings.Trim(status, "0") != "" && strings.Trim(status, "0123456789") == ""
}

func init() { RegisterFileCheck(logicIFSNotRestored) }

// logicIFSNotRestored reports IFS changed for the rest of a script or of
// a function's callers: at the top level, or in a function without local
// IFS, with no restore after it in the same scope (IFS=$old, unset IFS,
// IFS=$' \t\n'). Every later unquoted expansion and read splits on the
// new IFS. Not reported: a prefix assignment (IFS=, read …), which lasts
// one command; a subshell; and the strict-mode IFS=$'\n\t' at the top
// level, set for the whole script on purpose.
func logicIFSNotRestored(in *Inspector) {
	if !in.On("ifs-not-restored") {
		return
	}
	check := func(assigns []*syntax.Assign, restores []syntax.Pos, topLevel bool) {
		for _, a := range assigns {
			if topLevel && logicIsStrictIFS(a.Value) {
				continue
			}
			restored := false
			for _, r := range restores {
				if r.Offset() > a.Pos().Offset() {
					restored = true
				}
			}
			if !restored {
				in.Add("ifs-not-restored", a.Pos(), 1, "IFS is changed for everything that follows: use local IFS, a prefix (IFS=, read …), or restore it")
			}
		}
	}
	collect := func(root syntax.Node) (assigns []*syntax.Assign, restores []syntax.Pos, local bool) {
		syntax.Walk(root, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.FuncDecl:
				return false // a scope of its own
			case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
				return false
			case *syntax.DeclClause:
				for _, a := range c.Args {
					if a.Name != nil && a.Name.Value == "IFS" && c.Variant.Value != "export" {
						local = true
					}
				}
				return false
			case *syntax.CallExpr:
				if len(c.Args) > 0 {
					if name, _ := Static(c.Args[0]); name == "unset" {
						for _, w := range c.Args[1:] {
							if v, _ := Static(w); v == "IFS" {
								restores = append(restores, c.Pos())
							}
						}
					}
					return true // prefix assignments last one command
				}
				for _, a := range c.Assigns {
					if a.Name == nil || a.Name.Value != "IFS" {
						continue
					}
					if logicIsRestoreIFS(a.Value) {
						restores = append(restores, a.Pos())
					} else {
						assigns = append(assigns, a)
					}
				}
			}
			return true
		})
		return assigns, restores, local
	}
	assigns, restores, _ := collect(in.Tree)
	check(assigns, restores, true)
	for _, fn := range FuncDecls(in.Tree) {
		assigns, restores, local := collect(fn.Body)
		if !local {
			check(assigns, restores, false)
		}
	}
}

// logicIsRestoreIFS reports whether a value puts back an IFS: a variable
// ($old_ifs, "$OIFS") or the default, $' \t\n'.
func logicIsRestoreIFS(w *syntax.Word) bool {
	if w == nil {
		return false
	}
	if logicPlainExpansionOf(w) != "" {
		return true
	}
	return logicAnsiValue(w) == " \\t\\n"
}

// logicIsStrictIFS reports whether a value is the strict mode's $'\n\t'.
func logicIsStrictIFS(w *syntax.Word) bool {
	return w != nil && logicAnsiValue(w) == "\\n\\t"
}

// logicAnsiValue returns the raw text of a word that is one $'…' string.
func logicAnsiValue(w *syntax.Word) string {
	if len(w.Parts) != 1 {
		return ""
	}
	if q, ok := w.Parts[0].(*syntax.SglQuoted); ok && q.Dollar {
		return q.Value
	}
	return ""
}

func init() { RegisterFileCheck(logicCurlWithoutFail) }

// logicCurlValueOptions are curl's short options followed by a value.
const logicCurlValueOptions = "AbcCdDeEHKmoOQrTuUwXxyYzP"

// logicCurlWithoutFail reports curl without --fail when its output is
// used: piped, captured by $( … ), or written with -o, -O or a redirection.
// Without --fail, an HTTP error (404, 500) still exits 0 and its error page
// is the output: the script carries on with it. Not reported: curl whose
// status is checked by hand with -w '%{http_code}', and curl printing to
// the terminal.
func logicCurlWithoutFail(in *Inspector) {
	if !in.On("curl-without-fail") {
		return
	}
	replaced := ReplacedCommands(in.Tree)
	used := map[*syntax.CallExpr]bool{}
	markAll := func(node syntax.Node) {
		syntax.Walk(node, func(n syntax.Node) bool {
			if c, ok := n.(*syntax.CallExpr); ok {
				used[c] = true
			}
			return true
		})
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CmdSubst:
			for _, s := range c.Stmts {
				markAll(s)
			}
		case *syntax.BinaryCmd:
			if c.Op == syntax.Pipe || c.Op == syntax.PipeAll {
				markAll(c.X)
			}
		case *syntax.Stmt:
			if call, ok := c.Cmd.(*syntax.CallExpr); ok && logicRedirectsStdout(c) {
				used[call] = true
			}
		}
		return true
	})
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := Command(c)
		if name != "curl" || replaced["curl"] {
			return true
		}
		fail, output, statusChecked := logicCurlOptions(args)
		if !fail && !statusChecked && (used[c] || output) {
			in.Add("curl-without-fail", c.Pos(), 1, "curl exits 0 on an HTTP error and its error page becomes the output: add --fail (-f)")
		}
		return true
	})
}

// logicCurlOptions reads the options of a curl call: --fail, an output
// file, and a -w that prints the HTTP status.
func logicCurlOptions(args []*syntax.Word) (fail, output, statusChecked bool) {
	for i := 0; i < len(args); i++ {
		v, _ := Static(args[i])
		switch {
		case v == "--fail" || v == "--fail-with-body":
			// --fail-early is not one: it only stops a run of several
			// transfers at the first that fails, and without --fail an
			// HTTP error is not a failed transfer.
			fail = true
		case v == "--output" || v == "--remote-name" || v == "--remote-name-all" || strings.HasPrefix(v, "--output="):
			output = true
		case v == "--write-out" || strings.HasPrefix(v, "--write-out="):
			if i+1 < len(args) && strings.Contains(Prefix(args[i+1])+v, "http_code") {
				statusChecked = true
			}
		case strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "--"):
			for j := 1; j < len(v); j++ {
				letter := v[j]
				switch letter {
				case 'f':
					fail = true
				case 'o', 'O':
					output = true
				}
				if strings.IndexByte(logicCurlValueOptions, letter) >= 0 {
					value := v[j+1:]
					if value == "" && i+1 < len(args) {
						value = Prefix(args[i+1])
						i++
					}
					if letter == 'w' && strings.Contains(value, "http_code") {
						statusChecked = true
					}
					break
				}
			}
		}
	}
	return fail, output, statusChecked
}

// logicSafeCommands print a path that never starts with -. Not readlink
// and dirname on their own: readlink prints a link's target as it is
// stored (-rf), and dirname -- -rf/x prints -rf. See logicSafeCommand.
var logicSafeCommands = map[string]bool{"mktemp": true, "pwd": true, "realpath": true}

// logicSafeCommand reports whether a command prints a path that never
// starts with -: mktemp, pwd, realpath; readlink -f, -e or -m, which print
// an absolute path; dirname of words that cannot start with -, or of the
// script's own path ($0, $BASH_SOURCE).
func logicSafeCommand(name string, args []*syntax.Word) bool {
	switch name {
	case "readlink":
		for _, w := range args {
			v, _ := Static(w)
			if strings.HasPrefix(v, "--canonicalize") || (strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "--") && strings.ContainsAny(v, "fem")) {
				return true
			}
		}
		return false
	case "dirname":
		operands := 0
		for _, w := range args {
			if v, ok := Static(w); ok && strings.HasPrefix(v, "-") {
				continue
			}
			operands++
			if logicIsScriptPath(w) {
				continue
			}
			if !logicSafePathWord(w) {
				return false
			}
		}
		return operands > 0
	}
	return logicSafeCommands[name]
}

// logicIsScriptPath reports whether a word is the script's own path: "$0",
// "${BASH_SOURCE[0]}", "$BASH_SOURCE".
func logicIsScriptPath(w *syntax.Word) bool {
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
	if !ok || p.Param == nil || p.Excl || p.Length || p.Slice != nil || p.Repl != nil || p.Exp != nil {
		return false
	}
	switch p.Param.Value {
	case "0":
		return p.Index == nil
	case "BASH_SOURCE":
		if p.Index == nil {
			return true
		}
		v, ok := p.Index.(*syntax.Word)
		return ok && v.Lit() == "0"
	}
	return false
}

// logicSafePathVariables returns the variables of a file that only ever
// hold a value that cannot start with -: every assignment, and every word
// a for loop iterates over, starts with /, ./, ../ or ~, or is the output
// of a command that prints such a path (logicSafeCommand).
func logicSafePathVariables(tree *syntax.File) map[string]bool {
	safe := map[string]bool{}
	unsafe := map[string]bool{}
	note := func(name string, w *syntax.Word) {
		if logicSafePathWord(w) {
			safe[name] = true
		} else {
			unsafe[name] = true
		}
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Assign:
			if c.Name != nil && !c.Naked {
				if c.Value == nil || c.Index != nil || c.Array != nil {
					unsafe[c.Name.Value] = true
				} else {
					note(c.Name.Value, c.Value)
				}
			}
		case *syntax.ForClause:
			if it, ok := c.Loop.(*syntax.WordIter); ok {
				if len(it.Items) == 0 {
					unsafe[it.Name.Value] = true // "$@"
				}
				for _, w := range it.Items {
					note(it.Name.Value, w)
				}
			}
		case *syntax.CallExpr:
			if len(c.Args) > 0 {
				name, _ := Static(c.Args[0])
				for _, w := range assignedBy(name, c.Args[1:]) {
					v, _ := Static(w)
					unsafe[v] = true
				}
			}
		}
		return true
	})
	for name := range unsafe {
		delete(safe, name)
	}
	return safe
}

// logicSafePathWord reports whether a word cannot start with -.
func logicSafePathWord(w *syntax.Word) bool {
	p := Prefix(w)
	for _, start := range []string{"/", "./", "../", "~"} {
		if strings.HasPrefix(p, start) {
			return true
		}
	}
	if p != "" || len(w.Parts) == 0 {
		return false
	}
	// "$(mktemp -d)", $(pwd)
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok && len(dq.Parts) == 1 {
		part = dq.Parts[0]
	}
	cs, ok := part.(*syntax.CmdSubst)
	if !ok || len(cs.Stmts) != 1 {
		return false
	}
	call, ok := cs.Stmts[0].Cmd.(*syntax.CallExpr)
	if !ok {
		return false
	}
	return logicSafeCommand(Command(call))
}

// logicLeadingVariable returns the variable a word starts with: $f, "$f",
// ${f}/x, "${f}.log". Otherwise "".
func logicLeadingVariable(w *syntax.Word) string {
	if len(w.Parts) == 0 {
		return ""
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok {
		if len(dq.Parts) == 0 {
			return ""
		}
		part = dq.Parts[0]
	}
	p, ok := part.(*syntax.ParamExp)
	if !ok || p.Param == nil || p.Excl || p.Length || p.Index != nil || p.Slice != nil || p.Repl != nil || p.Exp != nil {
		return ""
	}
	return p.Param.Value
}
