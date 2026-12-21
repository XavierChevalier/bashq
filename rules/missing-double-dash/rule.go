package missingdoubledash

import (
	"fmt"
	"slices"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "missing-double-dash",
		Summary:        "a variable passed as a file to rm, cp, mv… without --",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicMissingDoubleDash)
}

// logicDashCommands take file operands; the value is how many operands
// come before the files (chmod's mode, chown's owner).
var logicDashCommands = map[string]int{
	"rm": 0, "cp": 0, "mv": 0, "ln": 0, "touch": 0, "mkdir": 0, "rmdir": 0, "cat": 0, "ls": 0,
	"chmod": 1, "chown": 1, "chgrp": 1, "grep": 0,
}

// logicValueOptions are, per command, the options whose value is the next
// word: their letters, and the GNU long names.
var logicValueOptions = map[string]struct {
	letters string
	long    []string
}{
	"cp":    {"St", []string{"--suffix", "--target-directory"}},
	"mv":    {"St", []string{"--suffix", "--target-directory"}},
	"ln":    {"St", []string{"--suffix", "--target-directory"}},
	"touch": {"drt", []string{"--date", "--reference"}},
	"mkdir": {"m", []string{"--mode"}},
	"ls":    {"ITw", []string{"--ignore", "--hide", "--tabsize", "--width"}},
	"chmod": {"", []string{"--reference"}},
	"chown": {"", []string{"--reference", "--from"}},
	"chgrp": {"", []string{"--reference"}},
	"grep": {"efmABCdD", []string{"--regexp", "--file", "--max-count", "--after-context", "--before-context", "--context",
		"--include", "--exclude", "--exclude-from", "--exclude-dir", "--label"}},
}

// logicTakesNext reports whether the value of an option of a command is the
// next word: touch -d "$date", mkdir -pm "$mode", grep --file "$list". Not
// when it ends the option's own word: mkdir -m700, touch --date=now.
func logicTakesNext(command, option string) bool {
	values := logicValueOptions[command]
	if strings.HasPrefix(option, "--") {
		return slices.Contains(values.long, option)
	}
	return strings.IndexAny(option[1:], values.letters) == len(option)-2
}

// logicMissingDoubleDash reports a file command (rm, cp, mv, ln, chmod…,
// and grep's pattern) whose first operand starts with an expansion and is
// not preceded by --: a value starting with - is read as an option.
// rm "$f" removes the wrong thing when f is -rf. A word that starts with a
// literal ("./$f", "/srv/$f") is safe, and so are grep -e and grep -f. The
// value of an option is no operand: touch -d "$date" -- "$f".
// So is a word that starts with a variable that, in the whole file, is only
// ever assigned a path starting with /, ./ or ~, or the output of mktemp,
// pwd, realpath, readlink -f or dirname of such a path or of the script's
// own, or loops over such paths.
func logicMissingDoubleDash(in *check.Inspector) {
	if !in.On("missing-double-dash") {
		return
	}
	safe := logicSafePathVariables(in.Tree)
	options := logicOptionVariables(in.Tree)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := check.Command(c)
		skip, ok := logicDashCommands[name]
		if !ok {
			return true
		}
		first := -1 // the first operand
		for i := 0; i < len(args); i++ {
			w := args[i]
			v, isStatic := check.Static(w)
			if v == "--" {
				return true
			}
			if option := check.Prefix(w); strings.HasPrefix(option, "-") && option != "-" {
				next := isStatic && logicTakesNext(name, v)
				switch {
				case name == "grep" && (strings.HasPrefix(option, "--regexp") || strings.HasPrefix(option, "--file") ||
					!strings.HasPrefix(option, "--") && next && strings.ContainsAny(option[len(option)-1:], "ef")):
					skip = -1 // the pattern is given: the operands are files
				case strings.HasPrefix(option, "--reference"):
					skip = 0 // the mode or the owner is given
				}
				if next {
					i++
				}
				continue
			}
			if first < 0 {
				first = i
			}
			if skip > 0 {
				skip--
				continue
			}
			if lead := logicLeadingVariable(w); lead == "@" || lead == "*" {
				return true // a wrapper passing its own arguments, options included
			}
			if check.Prefix(w) == "" && !isStatic && !safe[logicLeadingVariable(w)] {
				what := "a file"
				if name == "grep" && skip == 0 {
					what = "the pattern"
				}
				in.Add("missing-double-dash", w.Pos(), 1, fmt.Sprintf("%s takes %s from an expansion: a value starting with - is read as an option; put -- before it", name, what))
				if at := args[first].Pos(); logicOnlyOperands(args[first:], options) && check.Holds(in.Src, at, logicSource(args[first])) {
					in.Fix(check.Edit{Start: int(at.Offset()), End: int(at.Offset()), Text: "-- "})
				}
				return true
			}
			if name == "grep" && skip == 0 {
				skip = -1 // after the pattern, files
			}
		}
		return true
	})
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
			v, _ := check.Static(w)
			if strings.HasPrefix(v, "--canonicalize") || (strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "--") && strings.ContainsAny(v, "fem")) {
				return true
			}
		}
		return false
	case "dirname":
		operands := 0
		for _, w := range args {
			if v, ok := check.Static(w); ok && strings.HasPrefix(v, "-") {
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
				name, _ := check.Static(c.Args[0])
				for _, w := range check.AssignedBy(name, c.Args[1:]) {
					v, _ := check.Static(w)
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
	p := check.Prefix(w)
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
	return logicSafeCommand(check.Command(call))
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

// logicSource returns the text of a word.
func logicSource(w *syntax.Word) string {
	var b strings.Builder
	_ = syntax.NewPrinter().Print(&b, w)
	return b.String()
}

// logicOptionVariables returns the variables a file assigns a text that
// starts with -: flag=-f.
func logicOptionVariables(tree *syntax.File) map[string]bool {
	out := map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil && a.Value != nil && strings.HasPrefix(check.Prefix(a.Value), "-") {
			out[a.Name.Value] = true
		}
		return true
	})
	return out
}

// logicOnlyOperands reports whether none of the words may be an option: --
// before them would make it a file. $opts, "${opts[@]}" and "${v:+-f}" may
// be, and so may an option after the files, cp "$a" "$b" -v.
func logicOnlyOperands(words []*syntax.Word, options map[string]bool) bool {
	for _, w := range words {
		if v, ok := check.Static(w); ok {
			if strings.HasPrefix(v, "-") {
				return false
			}
			continue
		}
		if p := check.Prefix(w); p != "" && p[0] != '-' {
			continue // ./"$f", "/srv/$f"
		} else if p != "" {
			return false // --reference="$f"
		}
		quoted, ok := w.Parts[0].(*syntax.DblQuoted)
		if !ok || len(quoted.Parts) == 0 {
			return false
		}
		switch p := quoted.Parts[0].(type) {
		case *syntax.CmdSubst:
		case *syntax.ParamExp:
			// "${1:?}" only checks the value.
			replaced := p.Exp != nil && p.Exp.Op != syntax.ErrorUnset && p.Exp.Op != syntax.ErrorUnsetOrNull
			if p.Param == nil || p.Param.Value == "@" || p.Param.Value == "*" || replaced || p.Index != nil || p.Excl || options[p.Param.Value] {
				return false
			}
		default:
			return false
		}
	}
	return true
}
