package check

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// A directive turns rules off where the code shows why, the way
// eslint-disable and oxlint-disable comments do, instead of a baseline row:
//
//	# bashq-disable-next-line magic-number -- 86400 is the ACME API's own unit
//	cmd # bashq-disable-line error-to-stdout -- stdout is the check's result
//	# bashq-disable duplicated-string, hardcoded-ip -- test data, kept inline
//	# bashq-enable duplicated-string
//
// A directive names its rules (no blanket disable) and gives its reason
// after " -- ". bashq-disable runs until a bashq-enable of the same rule, or
// the end of the file; in the header of a file (before any code) it covers
// the whole file, file-level findings included.

// directiveRule is the rule of the directives themselves: a directive with
// no reason, no rule or an unknown rule, or one that turns off nothing.
const directiveRule = "disable-directive"

// undisableable are the rules no directive turns off: the directives' own,
// a file bash cannot parse, and a baseline row to lower.
var undisableable = map[string]bool{directiveRule: true, "parse-error": true, "baseline-stale": true}

// Directive is one bashq-disable… comment.
type Directive struct {
	Path string
	Line int
	// Kind is next-line, line or block (bashq-disable … bashq-enable).
	Kind  string
	Rules []string
	// Reason is the text after " -- ".
	Reason string
	// From and To are the lines it covers, both included.
	From, To int
	// used counts, per rule, the findings it turned off.
	used map[string]int
	// text is its line, that starts at offset in the file. closed tells that
	// a bashq-enable ends it.
	text   string
	offset int
	closed bool
}

var directiveRe = regexp.MustCompile(`(?:^|\s)#\s*bashq-(disable-next-line|disable-line|disable|enable)\b(.*)$`)

// parseDirectives reads the directives of a file, and the findings about
// directives that are malformed.
func parseDirectives(path string, src []byte) ([]*Directive, []Finding) {
	var out []*Directive
	var bad []Finding
	lines := strings.Split(string(src), "\n")
	header := true // only comments and blank lines so far
	// Open bashq-disable blocks, by rule.
	open := map[string]*Directive{}
	next := 0 // where the next line starts
	for i, text := range lines {
		nr := i + 1
		offset := next
		next += len(text) + 1
		trimmed := strings.TrimSpace(text)
		m := directiveRe.FindStringSubmatch(text)
		if m == nil {
			if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
				header = false
			}
			continue
		}
		kind, rest := m[1], m[2]
		rulesText, reason, hasReason := strings.Cut(rest, " -- ")
		if !hasReason {
			rulesText = strings.TrimSuffix(strings.TrimSpace(rulesText), " --")
		}
		rules := splitRules(rulesText)
		reason = strings.TrimSpace(reason)
		at := func(msg string) {
			bad = append(bad, Finding{Rule: directiveRule, Location: Location{Path: path, Line: nr}, Value: 1, Severity: "error", Message: msg})
		}
		if kind == "enable" {
			targets := rules
			if len(targets) == 0 {
				for r := range open {
					targets = append(targets, r)
				}
			}
			for _, r := range targets {
				if d, ok := open[r]; ok {
					if d.To == 0 || d.To > nr {
						d.To = nr
					}
					d.closed = true
					delete(open, r)
				}
			}
			continue
		}
		name := "bashq-" + kind
		if len(rules) == 0 {
			at(name + " names no rule: name the rules it turns off (bashq rules lists them)")
			continue
		}
		if reason == "" {
			at(name + " has no reason: say why after \" -- \", e.g. # " + name + " " + strings.Join(rules, ", ") + " -- <why>")
			continue
		}
		known := rules[:0:0]
		for _, r := range rules {
			if _, ok := Lookup(r); !ok {
				at(fmt.Sprintf("%s turns off %q, which is not a rule (bashq rules lists them)", name, r))
				continue
			}
			if undisableable[r] {
				at(fmt.Sprintf("%s turns off %s, which no comment can turn off: remove it", name, r))
				continue
			}
			known = append(known, r)
		}
		if len(known) == 0 {
			continue
		}
		d := &Directive{Path: path, Line: nr, Kind: kind, Rules: known, Reason: reason, used: map[string]int{}, text: text, offset: offset}
		switch kind {
		case "disable-next-line":
			d.Kind, d.From, d.To = "next-line", nr+1, nr+1
		case "disable-line":
			d.Kind, d.From, d.To = "line", nr, nr
		default:
			d.Kind, d.From = "block", nr
			if header && strings.HasPrefix(trimmed, "#") {
				d.From = 0 // the whole file, file-level findings included
			}
			for _, r := range known {
				open[r] = d
			}
		}
		out = append(out, d)
	}
	for _, d := range out {
		if d.Kind == "block" && d.To == 0 {
			d.To = len(lines) + 1
		}
	}
	return out, bad
}

// splitRules reads "a, b c" as [a b c].
func splitRules(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
}

// covers reports whether the directive turns off rule at line.
func (d *Directive) covers(rule string, line int) bool {
	if line < d.From || line > d.To {
		return false
	}
	for _, r := range d.Rules {
		if r == rule {
			return true
		}
	}
	return false
}

// DirectiveOutcome is the result of applying the directives of the files.
type DirectiveOutcome struct {
	// Kept are the findings no directive turns off, plus the findings about
	// the directives themselves.
	Kept []Finding
	// Disabled counts the findings directives turned off.
	Disabled int
	// Directives are every well-formed directive read.
	Directives []*Directive
}

// ApplyDirectives drops the findings that a directive of their file turns
// off. With unused, a directive (or one of its rules) that turns off nothing
// is a finding, as a stale baseline row is: rules that did not run, and
// paths a rule excludes, are left alone.
func ApplyDirectives(findings []Finding, paths []string, s *Settings, unused bool) DirectiveOutcome {
	var out DirectiveOutcome
	byPath := map[string][]*Directive{}
	for _, p := range paths {
		src, err := os.ReadFile(p)
		if err != nil || !strings.Contains(string(src), "bashq-") {
			continue
		}
		ds, bad := parseDirectives(p, src)
		byPath[p] = ds
		out.Directives = append(out.Directives, ds...)
		out.Kept = append(out.Kept, bad...)
	}
	for _, f := range findings {
		if undisableable[f.Rule] {
			out.Kept = append(out.Kept, f)
			continue
		}
		var hit *Directive
		for _, d := range byPath[f.Path] {
			if d.covers(f.Rule, f.Line) {
				hit = d
				break
			}
		}
		if hit == nil {
			out.Kept = append(out.Kept, f)
			continue
		}
		hit.used[f.Rule]++
		out.Disabled++
	}
	if unused {
		for _, d := range out.Directives {
			for _, r := range d.Rules {
				if d.used[r] > 0 || !s.Enabled(r) || s.Excluded(r, d.Path) {
					continue
				}
				f := Finding{
					Rule: directiveRule, Location: Location{Path: d.Path, Line: d.Line}, Value: 1, Severity: "error",
					Message: fmt.Sprintf("bashq-disable%s turns off %s, but nothing here breaks it: remove it", kindSuffix(d.Kind), r),
				}
				if !d.closed { // its bashq-enable would be left alone
					f.Fix = d.withoutRule(r, d.text, d.offset)
				}
				out.Kept = append(out.Kept, f)
			}
		}
	}
	Sort(out.Kept)
	return out
}

func kindSuffix(kind string) string {
	switch kind {
	case "next-line":
		return "-next-line"
	case "line":
		return "-line"
	}
	return ""
}
