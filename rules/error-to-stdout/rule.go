package errortostdout

import (
	"regexp"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "error-to-stdout",
		Summary:        "an error message is written to standard output",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicErrorToStdout)
}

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
// or piped; any other redirection, which sends it elsewhere on purpose; a
// text right before return 0 or exit 0: the function succeeds, and the text is
// its result.
func logicErrorToStdout(in *check.Inspector) {
	if !in.On("error-to-stdout") {
		return
	}
	var visit func(stmts []*syntax.Stmt)
	visitStmt := func(s *syntax.Stmt) {
		visit([]*syntax.Stmt{s})
	}
	visit = func(stmts []*syntax.Stmt) {
		for i, s := range stmts {
			if check.LogicRedirectsStdout(s) {
				continue // its output, and all of it inside, goes elsewhere
			}
			switch c := s.Cmd.(type) {
			case *syntax.CallExpr:
				if text, ok := logicMessage(c); ok {
					status, ends := "", false
					if i+1 < len(stmts) {
						status, ends = logicExitStatus(stmts[i+1])
					}
					if failing := ends && status != ""; failing || (!ends && logicErrorWords.MatchString(text)) {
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

// logicMessage returns the text of an echo or printf, up to its first
// expansion.
func logicMessage(c *syntax.CallExpr) (string, bool) {
	if len(c.Args) < 2 {
		return "", false
	}
	name, _ := check.Static(c.Args[0])
	if name != "echo" && name != "printf" {
		return "", false
	}
	for _, w := range c.Args[1:] {
		if v, ok := check.Static(w); ok && strings.HasPrefix(v, "-") && len(v) > 1 {
			continue // echo -e, printf --
		}
		return check.Prefix(w), true
	}
	return "", false
}

// logicExitStatus returns the literal status of an exit or a return, without
// its leading zeros: "" for 0.
func logicExitStatus(s *syntax.Stmt) (string, bool) {
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Args) != 2 {
		return "", false
	}
	name, _ := check.Static(c.Args[0])
	status, ok := check.Static(c.Args[1])
	return strings.TrimLeft(status, "0"), (name == "exit" || name == "return") && ok && status != "" && strings.Trim(status, "0123456789") == ""
}
