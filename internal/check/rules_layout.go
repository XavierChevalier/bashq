package check

import (
	"bytes"
	"fmt"
	"path"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	registerFileCheck(layoutFinalNewline)
	registerFileCheck(layoutTrailingWhitespace)
	registerFileCheck(layoutThenDoSameLine)
	registerFileCheck(layoutTestBrackets)
	registerFileCheck(layoutBracedVariables)
	registerFileCheck(layoutOneStatementPerLine)
	registerFileCheck(layoutIndentation)
	registerFileCheck(layoutFormatting)
}

// layoutFormatting prints the syntax tree the way shfmt does, with the
// configured indent, and reports a file whose text differs: once, on the
// first line that differs, with the size of the differing range (from the
// first to the last differing line, after the common start and end).
func layoutFormatting(in *inspector) {
	if !in.on("formatting") {
		return
	}
	value := in.option("formatting", "indent")
	width, _, ok := layoutIndentUnit(value)
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := syntax.NewPrinter(syntax.Indent(uint(width))).Print(&buf, in.tree); err != nil {
		return
	}
	if len(in.src) == 0 {
		return // nothing to format; the printer writes a lone line feed
	}
	got, want := in.lines, lines(buf.Bytes())
	start := 0
	for start < len(got) && start < len(want) && strings.TrimSuffix(got[start], "\r") == want[start] {
		start++
	}
	if start == len(got) && start == len(want) {
		return
	}
	end := 0
	for end < len(got)-start && end < len(want)-start &&
		strings.TrimSuffix(got[len(got)-1-end], "\r") == want[len(want)-1-end] {
		end++
	}
	differ := max(len(got)-start-end, len(want)-start-end)
	shfmt := "shfmt -w"
	if width > 0 {
		shfmt = fmt.Sprintf("shfmt -i %d -w", width)
	}
	noun := "lines differ"
	if differ == 1 {
		noun = "line differs"
	}
	in.addAt("formatting", min(start+1, max(len(got), 1)), 0, differ,
		fmt.Sprintf("file is not formatted like shfmt formats it (%d %s from here): run %s %s", differ, noun, shfmt, in.file.Path))
}

// layoutIndentUnit parses the indent option: a number of spaces, or "tab"
// (also "0", as in shfmt -i 0) for tabs. ok is false for any other value.
func layoutIndentUnit(value string) (spaces int, tabs, ok bool) {
	if value == "tab" || value == "0" {
		return 0, true, true
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > 16 {
		return 0, false, false
	}
	return n, false, true
}

// layoutContinues reports whether a line goes on on the next one: it ends
// with \, |, && or ||. The next line is then aligned, not indented.
func layoutContinues(line string) bool {
	t := strings.TrimRight(line, " \t\r")
	return strings.HasSuffix(t, "\\") || strings.HasSuffix(t, "|") || strings.HasSuffix(t, "&&")
}

// layoutIndentation reports, per function and for the code outside
// functions, the lines whose indentation is not made of the configured
// unit: spaces in a multiple of the width, or tabs only. Blank lines, data
// (heredoc bodies, multi-line strings) and continuation lines are skipped.
// One finding per function, on its first wrong line, with the count.
func layoutIndentation(in *inspector) {
	if !in.on("indentation") {
		return
	}
	width, tabs, ok := layoutIndentUnit(in.option("indentation", "indent"))
	if !ok {
		return
	}
	unit := fmt.Sprintf("%d spaces", width)
	if tabs {
		unit = "tabs"
	}
	data := layoutDataLines(in)
	type bad struct{ first, count int }
	byFunc := map[string]*bad{}
	var order []string
	for i, line := range in.lines {
		n := i + 1
		if strings.TrimSpace(line) == "" || data.startIn[n] || (i > 0 && layoutContinues(in.lines[i-1])) {
			continue
		}
		lead := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		wrong := strings.Contains(lead, " ")
		if !tabs {
			wrong = strings.Contains(lead, "\t") || len(lead)%width != 0
		}
		if !wrong {
			continue
		}
		fn := in.file.FunctionAt(n).Name
		if b, seen := byFunc[fn]; seen {
			b.count++
			continue
		}
		byFunc[fn] = &bad{first: n, count: 1}
		order = append(order, fn)
	}
	for _, fn := range order {
		b := byFunc[fn]
		msg := fmt.Sprintf("%d line is not indented with %s", b.count, unit)
		if b.count > 1 {
			msg = fmt.Sprintf("%d lines are not indented with %s", b.count, unit)
		}
		in.addAt("indentation", b.first, 1, b.count, msg)
	}
}

// layoutOneStatementPerLine reports two statements of one list on the same
// line: `cd build; make`, a loop body `do a; b; done`. A group that fits on
// one line is one unit and is not reported: a function body
// (`die() { echo "$*" >&2; exit 1; }`), a `{ …; }` or `( …; )`, a case
// branch (`-h) usage; exit 0 ;;`), a command substitution. One finding per
// line.
func layoutOneStatementPerLine(in *inspector) {
	if !in.on("one-statement-per-line") {
		return
	}
	reported := map[uint]bool{}
	check := func(stmts []*syntax.Stmt) {
		for i := 1; i < len(stmts); i++ {
			line := stmts[i].Pos().Line()
			if line == stmts[i-1].End().Line() && !reported[line] {
				reported[line] = true
				in.add("one-statement-per-line", stmts[i].Pos(), 1, "several commands on one line: put each on its own line")
			}
		}
	}
	oneLine := func(n syntax.Node) bool { return n.Pos().Line() == n.End().Line() }
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.File:
			check(c.Stmts)
		case *syntax.Block:
			if !oneLine(c) {
				check(c.Stmts)
			}
		case *syntax.Subshell:
			if !oneLine(c) {
				check(c.Stmts)
			}
		case *syntax.IfClause:
			check(c.Then)
		case *syntax.WhileClause:
			check(c.Do)
		case *syntax.ForClause:
			check(c.Do)
		}
		return true
	})
}

// layoutBracedVariables reports expansions of named variables without
// braces, $var instead of ${var}, as Google's shell style guide asks:
// "${var}_suffix" cannot be misread as $var_suffix. Positional and special
// parameters ($1, $@, $#, $?, $$, $!) stay unbraced, and so does
// arithmetic, where variables need no $ at all. One finding per line, at
// its first unbraced expansion.
func layoutBracedVariables(in *inspector) {
	if !in.on("braced-variables") {
		return
	}
	reported := map[uint]bool{}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ArithmExp, *syntax.ArithmCmd, *syntax.LetClause, *syntax.CStyleLoop:
			return false
		case *syntax.ParamExp:
			if !c.Short || c.Param == nil || !identifier.MatchString(c.Param.Value) || reported[c.Pos().Line()] {
				return true
			}
			reported[c.Pos().Line()] = true
			in.add("braced-variables", c.Pos(), 1, "$"+c.Param.Value+" has no braces: write ${"+c.Param.Value+"}")
		}
		return true
	})
}

// layoutHasDoubleBrackets reports whether a script runs in a shell that has
// [[ … ]]: its shebang names bash, ksh or zsh, or, without a shebang, its
// name ends in .bash. A .sh file without a shebang may be a POSIX library.
func layoutHasDoubleBrackets(in *inspector) bool {
	if len(in.lines) > 0 && strings.HasPrefix(in.lines[0], "#!") {
		for _, f := range strings.Fields(strings.TrimPrefix(in.lines[0], "#!")) {
			switch path.Base(strings.TrimSuffix(f, "\r")) {
			case "bash", "ksh", "zsh", "mksh":
				return true
			}
		}
		return false
	}
	return strings.HasSuffix(in.file.Path, ".bash")
}

// layoutTestBrackets reports [ … ] and test in a script whose shell has
// [[ … ]], which neither splits words nor expands globs, and knows &&, ||,
// == patterns and =~.
func layoutTestBrackets(in *inspector) {
	if !in.on("test-brackets") || !layoutHasDoubleBrackets(in) {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		switch name, _ := static(c.Args[0]); name {
		case "[", "test":
			in.add("test-brackets", c.Args[0].Pos(), 1, name+" in a bash script: use [[ … ]], which does not split words nor expand globs")
		}
		return true
	})
}

// layoutThenDoSameLine reports a then or a do on a line of its own, below
// its condition, instead of `if …; then` and `for …; do` on one line, as in
// Google's shell style guide.
func layoutThenDoSameLine(in *inspector) {
	if !in.on("then-do-same-line") {
		return
	}
	check := func(keyword syntax.Pos, word string, after syntax.Node) {
		if !keyword.IsValid() || after == nil || !after.End().IsValid() {
			return
		}
		if keyword.Line() > after.End().Line() {
			in.add("then-do-same-line", keyword, 1, word+" is alone on its line: put it after the condition, `; "+word+"`")
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			if len(c.Cond) > 0 {
				check(c.ThenPos, "then", c.Cond[len(c.Cond)-1])
			}
		case *syntax.WhileClause:
			if len(c.Cond) > 0 {
				check(c.DoPos, "do", c.Cond[len(c.Cond)-1])
			}
		case *syntax.ForClause:
			if !c.Braces {
				check(c.DoPos, "do", c.Loop)
			}
		}
		return true
	})
}

// layoutFinalNewline reports a non-empty file whose last line has no line
// feed: tools that read line by line (wc -l, while read) miss it, and the
// next edit shows a change on a line nobody touched.
func layoutFinalNewline(in *inspector) {
	if !in.on("final-newline") || len(in.src) == 0 || bytes.HasSuffix(in.src, []byte("\n")) {
		return
	}
	in.addFile("final-newline", 1, "file does not end with a line feed: add one")
}

// layoutData tells, per line, whether its start or its end is inside data:
// a heredoc body, or a quoted string over several lines. The blanks there
// are part of the data, not layout.
type layoutData struct {
	startIn map[int]bool // the line starts inside data
	endIn   map[int]bool // the line ends inside data
}

func layoutDataLines(in *inspector) layoutData {
	d := layoutData{startIn: map[int]bool{}, endIn: map[int]bool{}}
	span := func(from, to syntax.Pos, wholeFirst bool) {
		if !from.IsValid() || !to.IsValid() {
			return
		}
		first, last := int(from.Line()), int(to.Line())
		if wholeFirst {
			// A heredoc body: every line of it is data, start and end.
			if to.Col() == 1 {
				last--
			}
			for l := first; l <= last; l++ {
				d.startIn[l], d.endIn[l] = true, true
			}
			return
		}
		// A string from the middle of first to the middle of last.
		for l := first; l < last; l++ {
			d.endIn[l] = true
			d.startIn[l+1] = true
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Redirect:
			if c.Hdoc != nil {
				span(c.Hdoc.Pos(), c.Hdoc.End(), true)
			}
		case *syntax.SglQuoted:
			span(c.Pos(), c.End(), false)
		case *syntax.DblQuoted:
			span(c.Pos(), c.End(), false)
		}
		return true
	})
	return d
}

// layoutTrailingWhitespace reports lines that end with blanks, outside
// data.
func layoutTrailingWhitespace(in *inspector) {
	if !in.on("trailing-whitespace") {
		return
	}
	data := layoutDataLines(in)
	for i, line := range in.lines {
		if data.endIn[i+1] {
			continue
		}
		line = strings.TrimSuffix(line, "\r")
		if trimmed := strings.TrimRight(line, " \t"); len(trimmed) < len(line) {
			in.addAt("trailing-whitespace", i+1, len(trimmed)+1, 1, "line ends with blanks: remove them")
		}
	}
}
