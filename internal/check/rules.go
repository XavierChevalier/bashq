// Package check turns measures into findings: rules with thresholds, the
// baseline that tolerates known debt, and ShellCheck's findings merged in.
package check

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/config"
	"github.com/XavierChevalier/bashq/internal/discover"
)

// Kind tells how a rule's findings compare with a baseline.
type Kind int

const (
	// Measure rules report a value over a threshold. A baseline row holds
	// the value tolerated; the finding passes while the value stays at or
	// under it.
	Measure Kind = iota
	// Count rules report occurrences. A baseline row holds how many are
	// tolerated in one function. A count rule may have a max too:
	// line-length counts the lines wider than it.
	Count
)

// Rule describes a rule.
type Rule struct {
	Name           string
	Summary        string
	Kind           Kind
	Severity       string // error, warning or note (SARIF levels)
	DefaultEnabled bool
	// DefaultMax is the threshold of a rule that has one, 0 otherwise.
	DefaultMax int
	// DefaultPattern is the regular expression of a rule that has one
	// (function-naming), "" otherwise.
	DefaultPattern string
	// Options are the settings of the rule, with their default values
	// (rules.<rule>.options in the configuration); nil when it has none.
	Options map[string]string
}

// Catalog lists every rule, by name: the rules the engine computes, and
// the rules of package rules, each registered by its folder rules/<rule>.
var Catalog []Rule

// RegisterRule adds a rule to the catalog. A rule package calls it from
// its init, with the checks that report the rule.
func RegisterRule(r Rule) {
	if _, ok := Lookup(r.Name); ok {
		panic("bashq: rule " + r.Name + " registered twice")
	}
	i := sort.Search(len(Catalog), func(i int) bool { return Catalog[i].Name >= r.Name })
	Catalog = slices.Insert(Catalog, i, r)
}

// The rules the engine computes itself: copies, ShellCheck, and the
// checks of the check.
func init() {
	for _, r := range []Rule{
		{Name: "duplication", Summary: "a block of code is a copy of another one", Kind: Count, Severity: "warning", DefaultEnabled: true},
		{Name: "shellcheck", Summary: "ShellCheck findings, one rule per SC code", Kind: Count, Severity: "warning", DefaultEnabled: true},
		{Name: "parse-error", Summary: "a file is not valid bash", Kind: Count, Severity: "error", DefaultEnabled: true},
		{Name: "baseline-stale", Summary: "a baseline row tolerates more than the code needs: lower it", Kind: Count, Severity: "error", DefaultEnabled: true},
		{Name: "disable-directive", Summary: "a bashq-disable comment with no reason, an unknown rule, or nothing to turn off", Kind: Count, Severity: "error", DefaultEnabled: true},
	} {
		RegisterRule(r)
	}
}

// optionChecks validate the values of the options, by option name.
var optionChecks = map[string]func(string) error{
	// indent: a number of spaces from 1 to 16, or tab (0 is tab, as in shfmt).
	"indent": func(v string) error {
		if v == "tab" {
			return nil
		}
		if n, err := strconv.Atoi(v); err != nil || n < 0 || n > 16 {
			return fmt.Errorf("want a number of spaces from 1 to 16, or tab")
		}
		return nil
	},
	// target: a bash version, major.minor.
	"target": func(v string) error {
		major, minor, ok := strings.Cut(v, ".")
		if _, err := strconv.Atoi(major); err != nil || !ok {
			return fmt.Errorf("want a bash version: major.minor, such as 4.4")
		}
		if _, err := strconv.Atoi(minor); err != nil {
			return fmt.Errorf("want a bash version: major.minor, such as 4.4")
		}
		return nil
	},
}

// Lookup returns the rule named name. ShellCheck codes (SC2086) are the
// shellcheck rule.
func Lookup(name string) (Rule, bool) {
	if IsShellCheck(name) {
		name = "shellcheck"
	}
	for _, r := range Catalog {
		if r.Name == name {
			return r, true
		}
	}
	return Rule{}, false
}

// IsShellCheck reports whether a rule name is a ShellCheck code.
func IsShellCheck(name string) bool {
	return strings.HasPrefix(name, "SC") && len(name) > 2
}

// Settings are the rules as configured: enabled or not, and thresholds.
type Settings struct {
	enabled map[string]bool
	max     map[string]int
	pattern map[string]*regexp.Regexp
	options map[string]map[string]string
	exclude map[string][]*regexp.Regexp
}

// Resolve applies a configuration to the catalog defaults.
func Resolve(cfg *config.Config) (*Settings, error) {
	s := &Settings{enabled: map[string]bool{}, max: map[string]int{}, pattern: map[string]*regexp.Regexp{}, options: map[string]map[string]string{}, exclude: map[string][]*regexp.Regexp{}}
	for _, r := range Catalog {
		s.enabled[r.Name] = r.DefaultEnabled
		s.max[r.Name] = r.DefaultMax
		if r.DefaultPattern != "" {
			s.pattern[r.Name] = regexp.MustCompile(r.DefaultPattern)
		}
		if r.Options != nil {
			s.options[r.Name] = map[string]string{}
			for k, v := range r.Options {
				s.options[r.Name][k] = v
			}
		}
	}
	names := make([]string, 0, len(cfg.Rules))
	for name := range cfg.Rules {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		rc := cfg.Rules[name]
		r, ok := Lookup(name)
		if !ok || r.Name != name {
			return nil, fmt.Errorf("unknown rule %q in the configuration (bashq rules lists them)", name)
		}
		if rc.Enabled != nil {
			s.enabled[name] = *rc.Enabled
		}
		for _, g := range rc.Exclude {
			s.exclude[name] = append(s.exclude[name], discover.Glob(g))
		}
		if rc.Max < 0 {
			return nil, fmt.Errorf("rule %s: max is %d, want a positive number", name, rc.Max)
		}
		if rc.Max > 0 {
			if r.DefaultMax == 0 {
				return nil, fmt.Errorf("rule %s has no max", name)
			}
			s.max[name] = rc.Max
		}
		if rc.Pattern != "" {
			if r.DefaultPattern == "" {
				return nil, fmt.Errorf("rule %s has no pattern", name)
			}
			re, err := regexp.Compile(rc.Pattern)
			if err != nil {
				return nil, fmt.Errorf("rule %s: pattern %q: %v", name, rc.Pattern, err)
			}
			s.pattern[name] = re
		}
		keys := make([]string, 0, len(rc.Options))
		for k := range rc.Options {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if _, ok := r.Options[k]; !ok {
				return nil, fmt.Errorf("rule %s has no option %q", name, k)
			}
			if check := optionChecks[k]; check != nil {
				if err := check(rc.Options[k]); err != nil {
					return nil, fmt.Errorf("rule %s: option %s is %q: %v", name, k, rc.Options[k], err)
				}
			}
			s.options[name][k] = rc.Options[k]
		}
	}
	return s, nil
}

// Enabled reports whether a rule runs.
func (s *Settings) Enabled(name string) bool {
	if IsShellCheck(name) {
		name = "shellcheck"
	}
	return s.enabled[name]
}

// Excluded reports whether a rule's exclude globs match path.
func (s *Settings) Excluded(rule, path string) bool {
	if IsShellCheck(rule) {
		rule = "shellcheck"
	}
	path = filepath.ToSlash(filepath.Clean(path))
	for _, g := range s.exclude[rule] {
		if g.MatchString(path) {
			return true
		}
	}
	return false
}

// Max returns the threshold of a rule that has one.
func (s *Settings) Max(name string) int { return s.max[name] }

// Option returns the value of an option of a rule: the configuration's, or
// the default.
func (s *Settings) Option(rule, key string) string { return s.options[rule][key] }

// Pattern returns the regular expression of a rule that has one.
func (s *Settings) Pattern(name string) *regexp.Regexp { return s.pattern[name] }

// Only runs the named rules, enabled by default or not, and disables the
// others. parse-error, baseline-stale and disable-directive always run.
func (s *Settings) Only(names []string) error {
	keep := map[string]bool{}
	for _, n := range names {
		if _, ok := Lookup(n); !ok {
			return fmt.Errorf("unknown rule %q (bashq rules lists them)", n)
		}
		if IsShellCheck(n) {
			// ShellCheck runs as a whole; filter codes with shellcheck.args.
			n = "shellcheck"
		}
		keep[n] = true
	}
	for name := range s.enabled {
		s.enabled[name] = keep[name] || name == "parse-error" || name == "baseline-stale" || name == directiveRule
	}
	return nil
}

// Disable turns a rule off, e.g. shellcheck when the binary is missing.
func (s *Settings) Disable(name string) { s.enabled[name] = false }
