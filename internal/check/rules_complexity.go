package check

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	RegisterFileCheck(complexityReturns)
	RegisterFileCheck(complexityCases)
	RegisterFileCheck(complexityCaseBranches)
	RegisterFileCheck(complexityNestedCases)
	RegisterFileCheck(complexityNestedTernaries)
	RegisterFileCheck(complexityPipelines)
	RegisterFileCheck(complexitySubstitutions)
	RegisterFileCheck(complexityEmbeddedPrograms)
	RegisterFileCheck(complexityHeredocs)
	RegisterFileCheck(complexityFile)
	RegisterFileCheck(complexityGlobals)
}

// complexityGlobals counts the global variables of a file
// (global-variables): the names assigned outside functions (plain
// assignments, declare, typeset, export, for loops), and those declared
// with declare -g in a function, each name once. Names made readonly are
// constants, not state, and do not count; nor does code in a subshell.
func complexityGlobals(in *Inspector) {
	if !in.On("global-variables") {
		return
	}
	globals := map[string]bool{}
	constants := map[string]bool{}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		switch c := node.(type) {
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			return false
		case *syntax.FuncDecl:
			// readonly in a function makes the global constant, unless the
			// function declared the name local.
			locals := map[string]bool{}
			var readonly []*syntax.DeclClause
			syntax.Walk(c.Body, func(n syntax.Node) bool {
				d, ok := n.(*syntax.DeclClause)
				switch {
				case !ok:
				case complexityDeclHas(d, 'g'):
					complexityDeclNames(d, globals, constants)
				case d.Variant.Value == "readonly":
					readonly = append(readonly, d)
				default: // local, and declare or typeset without -g
					complexityDeclNames(d, locals, map[string]bool{})
				}
				return true
			})
			for _, d := range readonly {
				for _, a := range d.Args {
					if a.Name != nil && !locals[a.Name.Value] {
						constants[a.Name.Value] = true
					}
				}
			}
			return false
		case *syntax.DeclClause:
			if c.Variant.Value != "local" {
				complexityDeclNames(c, globals, constants)
			}
			return false
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				for _, a := range c.Assigns {
					globals[a.Name.Value] = true
				}
			}
		case *syntax.ForClause:
			if iter, ok := c.Loop.(*syntax.WordIter); ok {
				globals[iter.Name.Value] = true
			}
		}
		return true
	})
	n := 0
	for name := range globals {
		if !constants[name] {
			n++
		}
	}
	in.AddFile("global-variables", n, fmt.Sprintf("file has %d global variables: pass values as arguments, or make the constants readonly", n))
}

// complexityDeclHas reports whether a declare clause has an option letter
// (declare -g, declare -rx).
func complexityDeclHas(d *syntax.DeclClause, letter byte) bool {
	for _, a := range d.Args {
		if a.Name != nil || !a.Naked {
			continue
		}
		if v, ok := Static(a.Value); ok && strings.HasPrefix(v, "-") && strings.IndexByte(v, letter) > 0 {
			return true
		}
	}
	return false
}

// complexityDeclNames adds the names a declare clause declares to globals,
// and to constants too when it makes them readonly.
func complexityDeclNames(d *syntax.DeclClause, globals, constants map[string]bool) {
	readonly := d.Variant.Value == "readonly" || complexityDeclHas(d, 'r')
	for _, a := range d.Args {
		if a.Name == nil {
			continue
		}
		globals[a.Name.Value] = true
		if readonly {
			constants[a.Name.Value] = true
		}
	}
}

// complexityFile reports the cognitive complexity of a whole file, its
// functions and its top level added up (file-complexity): many simple
// functions can make a file that is hard to hold in mind.
func complexityFile(in *Inspector) {
	if !in.On("file-complexity") {
		return
	}
	n := in.File.Cognitive
	in.AddFile("file-complexity", n, fmt.Sprintf("file has a cognitive complexity of %d in total: split it into libraries", n))
}

// complexityHeredocs measures the body of every heredoc (heredoc-length),
// in lines, at the redirection. A heredoc an interpreter reads as its
// program is embedded-program-length's.
func complexityHeredocs(in *Inspector) {
	if !in.On("heredoc-length") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		s, ok := node.(*syntax.Stmt)
		if !ok {
			return true
		}
		if call, ok := s.Cmd.(*syntax.CallExpr); ok && complexityStdinInterpreter(call) != "" {
			return true
		}
		for _, r := range s.Redirs {
			if r.Hdoc != nil {
				n := complexityHeredocLines(in, r)
				in.Add("heredoc-length", r.OpPos, n, fmt.Sprintf("heredoc is %d lines long: move it to a template file", n))
			}
		}
		return true
	})
}

// complexityValueOptions are, per language, the options followed by a
// value, which is not the program.
var complexityValueOptions = map[string]map[string]int{
	"awk": {"-F": 1, "-v": 1},
	"sed": {"-l": 1},
	"jq":  {"--arg": 2, "--argjson": 2, "--slurpfile": 2, "--rawfile": 2, "--indent": 1, "-L": 1},
}

// complexityLanguages maps the commands that run a program in another
// language to that language, and the option that introduces the program
// ("" when it is the first operand).
var complexityLanguages = map[string][2]string{
	"awk": {"awk", ""}, "gawk": {"awk", ""}, "mawk": {"awk", ""}, "nawk": {"awk", ""},
	"sed": {"sed", ""}, "jq": {"jq", ""},
	"perl": {"perl", "-e"}, "python": {"python", "-c"}, "python3": {"python", "-c"},
	"ruby": {"ruby", "-e"}, "node": {"node", "-e"}, "php": {"php", "-r"},
}

// complexityProgram returns the language and the program word of a call to
// awk, sed, jq, perl -e, python -c…, or nil when the program comes from a
// file (-f) or the call is to something else.
func complexityProgram(c *syntax.CallExpr) (string, *syntax.Word) {
	name, args := Command(c)
	lang, ok := complexityLanguages[name]
	if !ok {
		return "", nil
	}
	values := complexityValueOptions[lang[0]]
	for i := 0; i < len(args); i++ {
		v, isStatic := Static(args[i])
		switch {
		case !isStatic:
			if lang[1] == "" {
				return lang[0], args[i]
			}
		case v == "-f" || v == "--from-file" || strings.HasPrefix(v, "--file"):
			return "", nil
		case lang[1] != "" && (v == lang[1] || (lang[0] == "perl" && v == "-E")):
			if i+1 < len(args) {
				return lang[0], args[i+1]
			}
			return "", nil
		case lang[0] == "sed" && (v == "-e" || v == "--expression"):
			if i+1 < len(args) {
				return lang[0], args[i+1]
			}
		case strings.HasPrefix(v, "-") && v != "-":
			i += values[v]
		case lang[1] == "":
			return lang[0], args[i]
		default:
			return "", nil // python script.py: a file
		}
	}
	return "", nil
}

// complexityEmbeddedPrograms measures the programs in another language
// that a script holds (embedded-program-length), in lines: the program of
// awk, sed and jq, of perl -e, python -c, ruby -e, node -e, php -r, and the
// heredoc an interpreter reads on its standard input.
func complexityEmbeddedPrograms(in *Inspector) {
	if !in.On("embedded-program-length") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		switch c := node.(type) {
		case *syntax.CallExpr:
			if lang, w := complexityProgram(c); w != nil {
				n := int(w.End().Line()) - int(w.Pos().Line()) + 1
				in.Add("embedded-program-length", c.Pos(), n, fmt.Sprintf("%s program is %d lines long: move it to a file of its own", lang, n))
			}
		case *syntax.Stmt:
			call, ok := c.Cmd.(*syntax.CallExpr)
			if !ok {
				return true
			}
			lang := complexityStdinInterpreter(call)
			if lang == "" {
				return true
			}
			for _, r := range c.Redirs {
				if r.Hdoc != nil {
					n := complexityHeredocLines(in, r)
					in.Add("embedded-program-length", call.Pos(), n, fmt.Sprintf("%s program is %d lines long: move it to a file of its own", lang, n))
				}
			}
		}
		return true
	})
}

// complexityStdinInterpreter returns the language of a call to an
// interpreter that reads its program on its standard input (python3 -,
// node, perl with no file), or "".
func complexityStdinInterpreter(c *syntax.CallExpr) string {
	name, args := Command(c)
	lang, ok := complexityLanguages[name]
	if !ok || lang[1] == "" {
		return ""
	}
	for _, w := range args {
		v, isStatic := Static(w)
		if !isStatic || v == lang[1] || v == "-m" || (v != "-" && !strings.HasPrefix(v, "-")) {
			return "" // a program in an argument, a module, a file
		}
	}
	return lang[0]
}

// complexityHeredocLines returns the number of lines of a heredoc body.
func complexityHeredocLines(in *Inspector, r *syntax.Redirect) int {
	body := string(in.Src[r.Hdoc.Pos().Offset():r.Hdoc.End().Offset()])
	return strings.Count(body, "\n")
}

// complexitySubstitutions measures how deep command and process
// substitutions nest (substitution-depth): once per outermost one, at its
// position, with the depth of its deepest branch.
func complexitySubstitutions(in *Inspector) {
	if !in.On("substitution-depth") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		if stmts, ok := complexitySubstStmts(node); ok {
			n := 1 + complexityDepthIn(stmts)
			in.Add("substitution-depth", node.Pos(), n, fmt.Sprintf("command substitutions nested %d deep: give the inner results a name", n))
			return false
		}
		return true
	})
}

// complexitySubstStmts returns the statements of a $( … ), ` … ` or <( … ).
func complexitySubstStmts(node syntax.Node) ([]*syntax.Stmt, bool) {
	switch c := node.(type) {
	case *syntax.CmdSubst:
		return c.Stmts, true
	case *syntax.ProcSubst:
		return c.Stmts, true
	}
	return nil, false
}

// complexityDepthIn returns how deep substitutions nest in stmts.
func complexityDepthIn(stmts []*syntax.Stmt) int {
	deepest := 0
	for _, s := range stmts {
		syntax.Walk(s, func(node syntax.Node) bool {
			if inner, ok := complexitySubstStmts(node); ok {
				deepest = max(deepest, 1+complexityDepthIn(inner))
				return false
			}
			return true
		})
	}
	return deepest
}

// complexityPipelines measures every pipeline: its number of stages
// (pipeline-length), |& included.
func complexityPipelines(in *Inspector) {
	if !in.On("pipeline-length") {
		return
	}
	inner := map[*syntax.BinaryCmd]bool{}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		c, ok := node.(*syntax.BinaryCmd)
		if !ok || (c.Op != syntax.Pipe && c.Op != syntax.PipeAll) || inner[c] {
			return true
		}
		n := len(pipeline(c, inner))
		in.Add("pipeline-length", c.Pos(), n, fmt.Sprintf("pipeline has %d stages: name the steps with functions, or do the work in one awk", n))
		return true
	})
}

// complexityNestedTernaries reports a ?: inside another one, in its
// condition or in either of its values (nested-ternary), once.
func complexityNestedTernaries(in *Inspector) {
	if !in.On("nested-ternary") {
		return
	}
	reported := map[*syntax.BinaryArithm]bool{}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		outer, ok := node.(*syntax.BinaryArithm)
		if !ok || outer.Op != syntax.TernQuest {
			return true
		}
		for _, side := range []syntax.ArithmExpr{outer.X, outer.Y} {
			syntax.Walk(side, func(n syntax.Node) bool {
				if inner, ok := n.(*syntax.BinaryArithm); ok && inner.Op == syntax.TernQuest && !reported[inner] {
					reported[inner] = true
					in.Add("nested-ternary", inner.OpPos, 1, "nested ?: operators: use an if")
				}
				return true
			})
		}
		return true
	})
}

// complexityNestedCases reports a case in a branch of another case
// (nested-case), once, unless a function declared in between makes it the
// function's own.
func complexityNestedCases(in *Inspector) {
	if !in.On("nested-case") {
		return
	}
	reported := map[*syntax.CaseClause]bool{}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		outer, ok := node.(*syntax.CaseClause)
		if !ok {
			return true
		}
		for _, item := range outer.Items {
			for _, s := range item.Stmts {
				syntax.Walk(s, func(n syntax.Node) bool {
					switch inner := n.(type) {
					case *syntax.FuncDecl:
						return false
					case *syntax.CaseClause:
						if !reported[inner] {
							reported[inner] = true
							in.Add("nested-case", inner.Case, 1, "case inside a case: move the inner one to a function")
						}
						return false
					}
					return true
				})
			}
		}
		return true
	})
}

// complexityCaseBranches measures the length of every case branch
// (case-branch-length), in lines, from its pattern to its ;; (or to its last
// command when it has none).
func complexityCaseBranches(in *Inspector) {
	if !in.On("case-branch-length") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		c, ok := node.(*syntax.CaseClause)
		if !ok {
			return true
		}
		for _, item := range c.Items {
			if len(item.Patterns) == 0 {
				continue
			}
			start := item.Patterns[0].Pos()
			end := item.End()
			if item.OpPos.IsValid() {
				end = item.OpPos
			}
			n := int(end.Line()) - int(start.Line()) + 1
			in.Add("case-branch-length", start, n, fmt.Sprintf("case branch %s) is %d lines long", complexityPatterns(in, item), n))
		}
		return true
	})
}

// complexityPatterns returns the patterns of a case branch as written.
func complexityPatterns(in *Inspector, item *syntax.CaseItem) string {
	first, last := item.Patterns[0], item.Patterns[len(item.Patterns)-1]
	return string(in.Src[first.Pos().Offset():last.End().Offset()])
}

// complexityCases measures every case: its number of branches
// (case-too-many-branches). A branch is one pattern list, a|b) included.
func complexityCases(in *Inspector) {
	if !in.On("case-too-many-branches") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		if c, ok := node.(*syntax.CaseClause); ok {
			in.Add("case-too-many-branches", c.Case, len(c.Items), fmt.Sprintf("case has %d branches", len(c.Items)))
		}
		return true
	})
}

// complexityAddFunc records a candidate about a whole function declaration.
func complexityAddFunc(in *Inspector, rule string, fn *syntax.FuncDecl, value int, msg string) {
	in.found = append(in.found, Finding{
		Rule:     rule,
		Location: Location{Path: in.File.Path, Line: int(fn.Pos().Line()), EndLine: int(fn.End().Line())},
		Function: fn.Name.Value, Value: value, Message: msg,
	})
}

// complexityReturns counts the return and exit of every function
// (too-many-returns): each is a way out a reader has to keep in mind.
func complexityReturns(in *Inspector) {
	if !in.On("too-many-returns") {
		return
	}
	for _, fn := range FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		n := 0
		WalkBody(fn, false, func(node syntax.Node) bool {
			if c, ok := node.(*syntax.CallExpr); ok && len(c.Args) > 0 {
				if name, _ := Static(c.Args[0]); name == "return" || name == "exit" {
					n++
				}
			}
			return true
		})
		complexityAddFunc(in, "too-many-returns", fn, n, fmt.Sprintf("%s has %d return and exit statements", fn.Name.Value, n))
	}
}
