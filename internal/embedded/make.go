package embedded

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	makeRule       = regexp.MustCompile(`^([^\s:#=][^:#=]*?)\s*(::?|&:)`)
	makeAssignment = regexp.MustCompile(`^[^\s:#=]+\s*(:{1,3}=|\?=|\+=|!=|=)`)
	makeDirective  = regexp.MustCompile(`^\s*(ifeq|ifneq|ifdef|ifndef|else|endif)\b`)
)

// makefile extracts the recipes of a Makefile: the tab-indented lines after
// a rule line (target: prerequisites), and a recipe on the rule line after
// ;. Each recipe is one snippet, named after the first target of its rule
// (a second recipe for the same name gets #2). Make drops the tab that
// starts each line and the @, - and + prefixes; $$ becomes $; a make
// expansion, $(VAR), ${VAR}, $(call …), $@, $<, becomes a placeholder of
// the same length. Blank lines, comment lines and conditional directives
// between recipe lines do not end the recipe; define … endef blocks are
// skipped.
//
// Make runs each line of a recipe in a shell of its own, unless the
// Makefile says .ONESHELL; bashq reads the recipe as one script either way.
func makefile(src []byte) ([]Snippet, error) {
	lines := strings.Split(strings.TrimSuffix(string(src), "\n"), "\n")
	var out []Snippet
	seen := map[string]int{}
	var current *Snippet
	finish := func() {
		if current != nil && len(current.Lines) > 0 {
			out = append(out, *current)
		}
		current = nil
	}
	inDefine, continued := false, false
	for i, line := range lines {
		host := i + 1
		switch {
		case inDefine:
			inDefine = !strings.HasPrefix(strings.TrimSpace(line), "endef")
			continue
		case current != nil && (continued || strings.HasPrefix(line, "\t")):
			text, col := line, 1
			if strings.HasPrefix(text, "\t") {
				text, col = text[1:], 2
			}
			if !continued {
				trimmed := strings.TrimLeft(text, "@-+ \t")
				col += len(text) - len(trimmed)
				text = trimmed
			}
			current.Lines = append(current.Lines, Line{Host: host, Col: col, Text: makeExpand(text)})
			continued = strings.HasSuffix(text, `\`)
			continue
		case strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") || makeDirective.MatchString(line):
			continue
		}
		finish()
		if strings.HasPrefix(strings.TrimSpace(line), "define ") || strings.TrimSpace(line) == "define" {
			inDefine = true
			continue
		}
		if makeAssignment.MatchString(line) || strings.HasPrefix(line, "\t") {
			continue
		}
		m := makeRule.FindStringSubmatchIndex(line)
		if m == nil {
			continue
		}
		name := strings.Fields(line[m[2]:m[3]])[0]
		seen[name]++
		unit := name
		if seen[name] > 1 {
			unit = fmt.Sprintf("%s#%d", name, seen[name])
		}
		current = &Snippet{Unit: unit}
		continued = false
		if semi := strings.Index(line[m[1]:], ";"); semi >= 0 {
			start := m[1] + semi + 1
			text := strings.TrimLeft(line[start:], " \t")
			col := start + 1 + len(line[start:]) - len(text)
			current.Lines = append(current.Lines, Line{Host: host, Col: col, Text: makeExpand(text)})
			continued = strings.HasSuffix(text, `\`)
		}
	}
	finish()
	return out, nil
}

// makeExpand turns the make syntax of a recipe line into the shell code
// make passes on: $$ is $, and every make expansion a placeholder.
func makeExpand(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '$' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		switch next := s[i+1]; next {
		case '$':
			b.WriteByte('$')
			i++
		case '(', '{':
			closing := map[byte]byte{'(': ')', '{': '}'}[next]
			depth, j := 0, i+1
			for ; j < len(s); j++ {
				if s[j] == next {
					depth++
				} else if s[j] == closing {
					depth--
					if depth == 0 {
						break
					}
				}
			}
			if j >= len(s) {
				j = len(s) - 1
			}
			b.WriteString(placeholder(j - i + 1))
			i = j
		default:
			b.WriteString("$_")
			i++
		}
	}
	return b.String()
}
