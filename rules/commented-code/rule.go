package commentedcode

import (
	"regexp"
	"sort"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "commented-code",
		Summary:        "a comment holds code: delete it, version control keeps it",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(commentedCode)
}

// commentedCode reports blocks of consecutive comment lines that hold
// code, once per block, on the first line that looks like code.
func commentedCode(in *check.Inspector) {
	if !in.On("commented-code") {
		return
	}
	own := check.OwnLineComments(in)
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
		if reported || check.IsDirective(own[line]) || !looksLikeCode(own[line], defined) {
			continue
		}
		reported = true
		in.AddAt("commented-code", line, 0, 1, "commented-out code: delete it, version control keeps it")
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
		name, ok := check.Static(c.Args[0])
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
			v, isStatic := check.Static(w)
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
	name, ok := check.Static(c.Args[0])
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
