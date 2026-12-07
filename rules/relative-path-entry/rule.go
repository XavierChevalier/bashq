package relativepathentry

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "relative-path-entry",
		Summary:        "PATH has a relative or empty entry",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(relativePathEntryCheck)
}

// relativePathEntryCheck reports an assignment to PATH with an empty
// entry (PATH=:/bin, PATH="$PATH:", a::b) or a relative one (., ./bin,
// bin, a quoted "~/bin", which env, xargs and sh read as relative): the shell then looks up
// commands in the current directory, where anyone who controls it can
// plant an ls. Entries that start with an expansion ($PATH, $HOME/bin)
// are not judged.
func relativePathEntryCheck(in *check.Inspector) {
	if !in.On("relative-path-entry") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		a, ok := n.(*syntax.Assign)
		if !ok || a.Name == nil || a.Name.Value != "PATH" || a.Value == nil {
			return true
		}
		for _, entry := range relativePathEntrySplit(a.Value, a.Append) {
			if bad := relativePathEntryBad(entry); bad != "" {
				in.Add("relative-path-entry", a.Pos(), 1, fmt.Sprintf("PATH has %s: commands are looked up in the current directory; use absolute directories only", bad))
				break
			}
		}
		return true
	})
}

// relativePathEntryEntry is one entry of a PATH value: its text, whether it
// starts with an expansion, and whether its first character is quoted.
type relativePathEntryEntry struct {
	text      string
	expansion bool // starts with $…, `…`
	quoted    bool // its first character is quoted
}

// relativePathEntrySplit cuts the value of PATH at its colons. For PATH+=,
// the value is appended to the old one: its leading colon separates it
// from the old value and is no empty entry.
func relativePathEntrySplit(w *syntax.Word, appended bool) []relativePathEntryEntry {
	var entries []relativePathEntryEntry
	cur := relativePathEntryEntry{}
	started := false
	flush := func() {
		entries = append(entries, cur)
		cur = relativePathEntryEntry{}
		started = false
	}
	text := func(s string, quoted bool) {
		for _, r := range s {
			if r == ':' {
				flush()
				continue
			}
			if !started {
				cur.quoted, started = quoted, true
			}
			cur.text += string(r)
		}
	}
	expansion := func() {
		if !started {
			cur.expansion, started = true, true
		}
		cur.text += "$"
	}
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			text(p.Value, false)
		case *syntax.SglQuoted:
			text(p.Value, true)
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if lit, ok := inner.(*syntax.Lit); ok {
					text(lit.Value, true)
				} else {
					expansion()
				}
			}
		default:
			expansion()
		}
	}
	flush()
	if appended && len(entries) > 1 && entries[0].text == "" {
		entries = entries[1:]
	}
	return entries
}

// relativePathEntryBad describes what is wrong with a PATH entry, or "".
func relativePathEntryBad(e relativePathEntryEntry) string {
	switch {
	case e.expansion:
		return ""
	case e.text == "":
		return "an empty entry"
	case strings.HasPrefix(e.text, "/"):
		return ""
	case strings.HasPrefix(e.text, "~") && !e.quoted:
		return "" // expanded to the home directory, even after a colon
	}
	return fmt.Sprintf("the relative entry %s", e.text)
}
