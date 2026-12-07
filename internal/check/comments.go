package check

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// AllComments returns the comments of a tree, in source order.
func AllComments(tree *syntax.File) []*syntax.Comment {
	seen := map[uint]bool{}
	var out []*syntax.Comment
	keep := func(c *syntax.Comment) {
		if !seen[c.Hash.Offset()] {
			seen[c.Hash.Offset()] = true
			out = append(out, c)
		}
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.Comment); ok {
			keep(c)
		}
		return true
	})
	// Comments after the last statement are not always reached by Walk.
	for i := range tree.Last {
		keep(&tree.Last[i])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Hash.Offset() < out[j].Hash.Offset() })
	return out
}

// Todo matches the markers of unfinished work in a comment.
var Todo = regexp.MustCompile(`\b(TODO|FIXME|XXX|HACK)\b`)

// comments applies the rules read on the comments: todo-comment,
// commented-code and function-comment.
func (in *Inspector) comments() {
	src := Lines(in.Src)
	// The comments alone on their line, by line, with their text.
	own := map[int]string{}
	for _, c := range AllComments(in.Tree) {
		line := int(c.Hash.Line())
		if m := Todo.FindString(c.Text); m != "" {
			in.Add("todo-comment", c.Hash, 1, fmt.Sprintf("%s comment: finish the work, or track it in an issue", m))
		}
		if line == 1 && strings.HasPrefix(c.Text, "!") {
			continue // the shebang
		}
		if line <= len(src) && strings.TrimSpace(src[line-1][:c.Hash.Col()-1]) == "" {
			own[line] = c.Text
		}
	}
	in.commentedCode(own)
	in.functionComments(own)
}

// IsDirective reports whether a comment is a directive, not prose:
// # shellcheck disable=SC2086, # bashq…, # vim: …, # -*- … -*-.
func IsDirective(text string) bool {
	t := strings.TrimSpace(text)
	for _, p := range []string{"shellcheck ", "bashq-", "bashx-", "no-mutate", "vim:", "vi:", "-*-", "noqa", "nolint"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}

// commentedCode reports blocks of consecutive comment lines that hold
// code, once per block, on the first line that looks like code.
func (in *Inspector) commentedCode(own map[int]string) {
	defined := map[string]bool{}
	for _, fn := range in.File.Functions {
		defined[fn.Name] = true
	}
	commentLines := make([]int, 0, len(own))
	for line := range own {
		commentLines = append(commentLines, line)
	}
	sort.Ints(commentLines)
	reported := false
	for i, line := range commentLines {
		if i == 0 || commentLines[i-1] != line-1 {
			reported = false // a new block
		}
		if reported || IsDirective(own[line]) || !looksLikeCode(own[line], defined) {
			continue
		}
		reported = true
		in.found = append(in.found, Finding{
			Rule: "commented-code", Location: Location{Path: in.File.Path, Line: line},
			Function: in.File.FunctionAt(line).Name, Value: 1,
			Message: "commented-out code: delete it, version control keeps it",
		})
	}
}

// commonCommands are commands a comment of prose rarely starts with, in
// lowercase, followed by an option or an expansion.
var commonCommands = map[string]bool{}

func init() {
	for _, c := range strings.Fields(`echo printf cd pushd popd rm cp mv mkdir rmdir ln chmod chown touch cat
		grep egrep sed awk find xargs sort uniq head tail cut tr wc tee date sleep kill tar gzip unzip zip
		curl wget ssh scp rsync git docker kubectl helm terraform make go npm npx yarn pip pip3 python python3
		apt apt-get yum dnf apk brew systemctl service journalctl sudo export source local declare readonly
		unset set shift exit return eval exec trap read mapfile printf test jq yq envsubst openssl gpg`) {
		commonCommands[c] = true
	}
}

// keywords close or continue a compound command: a comment holding one
// alone is code.
var keywords = map[string]bool{"fi": true, "done": true, "esac": true, "then": true, "else": true, "do": true, "}": true, ";;": true}

var (
	funcHeader = regexp.MustCompile(`^(function\s+)?[A-Za-z_][\w:.-]*\s*\(\)\s*\{?$`)
	// placeholder is the <name> of a usage line, not two redirections.
	placeholder = regexp.MustCompile(`<[\w.-]+>`)
	// sentence starts with a capital and ends with a full stop.
	sentence = regexp.MustCompile(`^[A-Z][^=]*[.:]$`)
)

// looksLikeCode reports whether the text of a comment is bash rather than
// prose. Most English sentences are valid bash (a command and its
// arguments), so validity is not enough. The comment must parse and hold
// something prose does not: an assignment (x=1), a compound command (if,
// for, [[ ]]), a pipe or a list, a function header, a keyword alone (fi,
// done), or a command bashq knows (echo, rm, git… or a function of the
// file) with an option, an expansion, a "string" or a redirection.
// A sentence (a capital, then a full stop) and a usage line with <names>
// are prose.
func looksLikeCode(text string, defined map[string]bool) bool {
	t := strings.TrimSpace(text)
	if t == "" || placeholder.MatchString(t) || sentence.MatchString(t) {
		return false
	}
	if keywords[t] || funcHeader.MatchString(t) {
		return true
	}
	// An opening line on its own: # if [[ -n $x ]]; then, # for f in *; do.
	var tree *syntax.File
	for _, closing := range []string{"", "\n:\nfi", "\n:\ndone", "\n:\n}", "\nesac"} {
		parsed, err := syntax.NewParser().Parse(strings.NewReader(t+closing), "")
		if err == nil {
			tree = parsed
			break
		}
	}
	if tree == nil {
		return false
	}
	return stmtsLookLikeCode(tree.Stmts, defined)
}

func stmtLooksLikeCode(s *syntax.Stmt, defined map[string]bool) bool {
	switch c := s.Cmd.(type) {
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			return len(c.Assigns) > 0 // x=1
		}
		name, ok := Static(c.Args[0])
		known := ok && (commonCommands[name] || defined[name])
		if ok && !known {
			return false
		}
		// "$cmd" args is code only with an option, an expansion or a
		// redirection: "# $status is empty, so exit" is prose.
		if len(s.Redirs) > 0 || s.Negated {
			return true
		}
		for _, w := range c.Args[1:] {
			v, isStatic := Static(w)
			if !isStatic || strings.HasPrefix(v, "-") || (known && doubleQuoted(w)) {
				return true // an expansion, an option, a "string"
			}
		}
		return false
	case *syntax.DeclClause:
		// local x=1, export -f f; not "export the variables".
		for _, a := range c.Args {
			if !a.Naked || a.Name == nil {
				return true
			}
		}
		return false
	case *syntax.BinaryCmd:
		// "# a | b | c" is a table; "# grep x f | wc -l" and
		// "# make && make install" are code.
		return stmtLooksLikeCode(c.X, defined) || stmtLooksLikeCode(c.Y, defined) ||
			(knownCommand(c.X, defined) && knownCommand(c.Y, defined))
	case *syntax.Subshell:
		// "# (see the manual)" is prose; "# (cd build && make)" is code.
		return stmtsLookLikeCode(c.Stmts, defined)
	case *syntax.Block:
		return stmtsLookLikeCode(c.Stmts, defined)
	case nil:
		return false
	}
	return true // if, for, [[ ]], a | b, a && b, f() { … }
}

// knownCommand reports whether a statement is a call to a command bashq
// knows, or to a function of the file.
func knownCommand(s *syntax.Stmt, defined map[string]bool) bool {
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Args) == 0 {
		return false
	}
	name, ok := Static(c.Args[0])
	return ok && (commonCommands[name] || defined[name])
}

// doubleQuoted reports whether a word is a "string". 'Single quotes' are
// common in prose: # set 'name' to a list.
func doubleQuoted(w *syntax.Word) bool {
	if len(w.Parts) != 1 {
		return false
	}
	_, ok := w.Parts[0].(*syntax.DblQuoted)
	return ok
}

func stmtsLookLikeCode(stmts []*syntax.Stmt, defined map[string]bool) bool {
	for _, s := range stmts {
		if stmtLooksLikeCode(s, defined) {
			return true
		}
	}
	return false
}

// functionComments emits, for every function with no comment right above
// it, its length: function-comment reports those over the max.
func (in *Inspector) functionComments(own map[int]string) {
	for _, fn := range in.File.Functions {
		if fn.Name == "" || documented(own, fn.Line) {
			continue
		}
		in.found = append(in.found, Finding{
			Rule: "function-comment", Location: Location{Path: in.File.Path, Line: fn.Line, EndLine: fn.EndLine},
			Function: fn.Name, Value: fn.Lines,
			Message: fmt.Sprintf("%s is %d lines long and has no comment above it: say what it does, its arguments and what it prints or returns", fn.Name, fn.Lines),
		})
	}
}

// documented reports whether the lines right above line hold a comment
// that is not a directive.
func documented(own map[int]string, line int) bool {
	for l := line - 1; l > 0; l-- {
		text, ok := own[l]
		if !ok {
			return false
		}
		if !IsDirective(text) {
			return true
		}
	}
	return false
}
