// Package check turns measures into findings: rules with thresholds, the
// baseline that tolerates known debt, and ShellCheck's findings merged in.
package check

import (
	"fmt"
	"path/filepath"
	"regexp"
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

// Catalog lists every rule, in the order `bashq rules` shows them.
var Catalog = []Rule{
	// Measures of a function, and of the code outside functions.
	{Name: "cognitive-complexity", Summary: "a function is hard to understand: too many branches, nested too deep", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 15},
	{Name: "cyclomatic-complexity", Summary: "a function has too many paths to test", Kind: Measure, Severity: "warning", DefaultEnabled: false, DefaultMax: 20},
	{Name: "function-length", Summary: "a function is too long to fit on a screen", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 70},
	{Name: "nesting-depth", Summary: "control structures are nested too deep", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 4},
	{Name: "condition-complexity", Summary: "a condition chains too many && and ||", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 3},
	{Name: "function-parameters", Summary: "a function takes too many positional parameters", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 5},
	// Measures of a file.
	{Name: "file-length", Summary: "a file is too long", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 1000},
	{Name: "functions-per-file", Summary: "a file defines too many functions", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 30},
	{Name: "line-length", Summary: "a line is too wide to read without scrolling", Kind: Count, Severity: "warning", DefaultEnabled: true, DefaultMax: 100},
	// Practices.
	{Name: "unbounded-loop", Summary: "a loop has no upper bound: while true, while :", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "missing-local", Summary: "a function assigns a variable without local: it leaks out", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "strict-mode", Summary: "a script does not set -euo pipefail", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "function-naming", Summary: "a function name does not follow the naming convention", Kind: Count, Severity: "warning", DefaultEnabled: true, DefaultPattern: `^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$`},
	{Name: "function-comment", Summary: "a long function has no comment above it", Kind: Count, Severity: "warning", DefaultEnabled: true, DefaultMax: 20},
	{Name: "commented-code", Summary: "a comment holds code: delete it, version control keeps it", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "todo-comment", Summary: "a TODO, FIXME, XXX or HACK comment", Kind: Count, Severity: "note", DefaultEnabled: false},
	// Security.
	{Name: "dynamic-code", Summary: "eval or sh -c runs a string built at run time", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "remote-code", Summary: "code downloaded and run at once: curl | bash", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "hardcoded-tmp", Summary: "a fixed path in /tmp, which any user can create first", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "hardcoded-secret", Summary: "a password, token or key written in the code", Kind: Count, Severity: "error", DefaultEnabled: true},
	// Complexity and size.
	{Name: "too-many-returns", Summary: "a function has too many return and exit", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 5},
	{Name: "case-too-many-branches", Summary: "a case has too many branches", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 30},
	{Name: "case-branch-length", Summary: "a branch of a case is too long", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 10},
	{Name: "nested-case", Summary: "a case inside a case", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "nested-ternary", Summary: "a ?: inside a ?:", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "pipeline-length", Summary: "a pipeline has too many stages", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 5},
	{Name: "substitution-depth", Summary: "command substitutions nested too deep", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 2},
	{Name: "embedded-program-length", Summary: "an awk, sed, jq or python program inside the script is too long", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 20},
	{Name: "global-variables", Summary: "a file has too many global variables", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 20},
	{Name: "file-complexity", Summary: "the cognitive complexity of a whole file is too high", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 200},
	{Name: "heredoc-length", Summary: "a heredoc is too long: make it a template file", Kind: Measure, Severity: "warning", DefaultEnabled: true, DefaultMax: 50},
	// Dead and useless code.
	{Name: "unused-function", Summary: "a function is never called, in any file", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "argument-count-mismatch", Summary: "a call passes more or fewer arguments than the function reads", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "dead-store", Summary: "a value is assigned, then overwritten before it is read", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "empty-function", Summary: "a function does nothing", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "empty-block", Summary: "a then, else, loop body or case branch does nothing", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "redundant-jump", Summary: "a return or continue that changes nothing", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "else-after-return", Summary: "an else after a branch that returns or exits", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "duplicate-function", Summary: "a function is defined twice: the last one wins", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "identical-functions", Summary: "two functions have the same body", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "loop-runs-once", Summary: "a loop always stops in its first iteration", Kind: Count, Severity: "warning", DefaultEnabled: true},
	// Logic.
	{Name: "identical-branches", Summary: "two branches of an if or a case do the same thing", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "duplicate-condition", Summary: "an if and elif chain tests the same condition twice", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "identical-operands", Summary: "both sides of an operator are the same", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "collapsible-if", Summary: "an if holds only another if: join their conditions", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "case-without-default", Summary: "a case on an argument has no *) branch", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "self-assignment", Summary: "a variable is assigned its own value", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "boolean-literal", Summary: "a condition tests the words true or false", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "inverted-condition", Summary: "a negated comparison that has an opposite operator", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "constant-condition", Summary: "a condition is always true or always false", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "infinite-recursion", Summary: "a function calls itself with no condition", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "shadowed-variable", Summary: "a local hides a global or a caller's variable", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "loop-variable-modified", Summary: "a for loop variable is assigned in the loop", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "arithmetic-errexit", Summary: "(( … )) stops a set -e script when its value is 0", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "missing-double-dash", Summary: "a variable passed as a file to rm, cp, mv… without --", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "glob-without-nullglob", Summary: "a loop over a glob runs once on the pattern when nothing matches", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "read-without-ifs", Summary: "while read without IFS= trims the lines", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "error-to-stdout", Summary: "an error message is written to standard output", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "ifs-not-restored", Summary: "IFS is changed for the whole script", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "curl-without-fail", Summary: "curl without --fail: an HTTP error passes", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "exit-status-lost", Summary: "an exit or return after a failure reports success: exit with no status, exit 0", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "short-circuit-at-end", Summary: "a function or a script ends with test && command: it fails when the test is false", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "exit-in-subshell", Summary: "exit or return in a pipeline, ( … ) or $( … ) only leaves the subshell", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "readonly-in-function", Summary: "readonly in a function makes a global constant: the second call fails", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "function-shadows-builtin", Summary: "a function is named like a builtin or a keyword: test, cd, echo", Kind: Count, Severity: "warning", DefaultEnabled: true},
	// Reliability.
	{Name: "network-timeout", Summary: "a network command has no timeout", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "tmp-without-cleanup", Summary: "a temporary file with no trap to remove it", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "background-not-waited", Summary: "a command runs in the background and is never waited for", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "wait-without-status", Summary: "the status of a background command is never checked", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "library-side-effects", Summary: "a library runs code, sets options or changes directory when sourced", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "exit-in-library", Summary: "a library function exits the script that sourced it", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "pushd-without-popd", Summary: "a pushd without popd in the same function", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "missing-arg-check", Summary: "a function reads $1 without checking it was given", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "bash-version", Summary: "a feature newer than the bash version targeted", Kind: Count, Severity: "warning", DefaultEnabled: true, Options: map[string]string{"target": "3.2"}},
	{Name: "missing-usage", Summary: "a script takes arguments and has no usage", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "retry-without-backoff", Summary: "a retry loop waits the same time between tries", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "trap-overwritten", Summary: "a trap replaces an earlier trap on the same signal: the first never runs", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "signal-trap-without-exit", Summary: "an INT or TERM trap does not exit: the script goes on after Ctrl-C", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "exit-trap-status", Summary: "an EXIT trap exits with a status of its own: the script's failure is lost", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "err-trap-without-errtrace", Summary: "trap … ERR without set -E: it does not fire in functions", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "pipefail-sigpipe", Summary: "under pipefail, grep -q or head stops reading and fails the pipeline", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "polling-without-timeout", Summary: "a loop waits for a condition with no count and no deadline", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "getopts-optind", Summary: "getopts in a function without local OPTIND: the next call parses nothing", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "getopts-without-shift", Summary: "the operands are read after getopts without shift $((OPTIND - 1))", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "option-not-restored", Summary: "a function changes set or shopt options for its callers", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "interactive-command", Summary: "a command waits for an answer or a terminal: apt-get without -y, docker -it", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "undefined-function", Summary: "a function is called that no file defines", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "source-not-found", Summary: "a file sourced from the script's directory does not exist", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "dollar-zero-path", Summary: "the script's directory taken from $0, wrong when the file is sourced", Kind: Count, Severity: "warning", DefaultEnabled: true},
	// Security: network, secrets, host and packages.
	{Name: "tls-verification-disabled", Summary: "TLS certificates are not checked: curl -k, wget --no-check-certificate", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "host-key-verification-disabled", Summary: "SSH host keys are not checked: StrictHostKeyChecking=no", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "clear-text-protocol", Summary: "a download or clone over http, ftp or telnet", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "remote-dynamic-code", Summary: "a string built at run time runs on another host or user: ssh host \"$cmd\"", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "permissive-permissions", Summary: "a file or directory any user can write: chmod 777, umask 000", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "secret-on-command-line", Summary: "a secret passed as an argument, visible in ps", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "secret-echoed", Summary: "a secret is printed or logged", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "secret-read-visible", Summary: "a password is read without read -s", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "xtrace-with-secrets", Summary: "set -x prints the secrets the script handles", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "weak-hash", Summary: "md5 or sha1 checks the integrity of a file", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "weak-cipher", Summary: "openssl encrypts with a broken cipher", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "insecure-random", Summary: "$RANDOM makes a password, token or file name", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "unsafe-mktemp", Summary: "mktemp -u gives a name, not a file", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "relative-path-entry", Summary: "PATH has a relative or empty entry", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "source-from-untrusted", Summary: "a file in /tmp or the current directory is sourced", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "archive-extraction", Summary: "an archive is extracted with absolute paths or unchecked", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "unauthenticated-packages", Summary: "packages installed without checking their signature", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "unpinned-dependency", Summary: "a package installed without a version", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "npm-install-scripts", Summary: "npm install runs the install scripts of every dependency", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "docker-privileged", Summary: "a container with root access to the host", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "hardcoded-ip", Summary: "an IP address written in the code", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "hardcoded-uri", Summary: "the same URL written twice in a file: make it a constant", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "sudo-in-script", Summary: "sudo in the middle of a script", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "arithmetic-injection", Summary: "an argument evaluated as arithmetic unchecked: a[$(cmd)] runs cmd", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "download-without-checksum", Summary: "a downloaded file is run or installed without a checksum or signature check", Kind: Count, Severity: "warning", DefaultEnabled: true},
	// Style and conventions.
	{Name: "variable-naming", Summary: "a local variable name does not follow the naming convention", Kind: Count, Severity: "warning", DefaultEnabled: true, DefaultPattern: `^[a-z_][a-z0-9_]*$`},
	{Name: "constant-naming", Summary: "a readonly or exported name does not follow the naming convention", Kind: Count, Severity: "warning", DefaultEnabled: true, DefaultPattern: `^[A-Z_][A-Z0-9_]*$`},
	{Name: "missing-readonly", Summary: "a global assigned once and never changed is not readonly", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "main-function", Summary: "a long script runs its code without a main function", Kind: Count, Severity: "warning", DefaultEnabled: true, DefaultMax: 50},
	{Name: "functions-first", Summary: "a function is defined after code that runs", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "function-keyword", Summary: "function declarations mix function f, f() and function f()", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "file-comment", Summary: "a file has no comment at the top saying what it is", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "function-comment-sections", Summary: "a function comment does not describe the arguments the function reads", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "todo-format", Summary: "a TODO without an owner: TODO(name)", Kind: Count, Severity: "note", DefaultEnabled: true, DefaultPattern: `^(TODO|FIXME|XXX|HACK)\([^)]+\):`},
	{Name: "formatting", Summary: "the code is not formatted like shfmt formats it", Kind: Count, Severity: "note", DefaultEnabled: true, Options: map[string]string{"indent": "2"}},
	{Name: "indentation", Summary: "a line is not indented with the configured width", Kind: Count, Severity: "note", DefaultEnabled: true, Options: map[string]string{"indent": "2"}},
	{Name: "trailing-whitespace", Summary: "a line ends with blanks", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "final-newline", Summary: "a file does not end with a line feed", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "then-do-same-line", Summary: "then or do alone on its line", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "one-statement-per-line", Summary: "several commands on one line, separated by ;", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "braced-variables", Summary: "an expansion without braces: $var instead of ${var}", Kind: Count, Severity: "note", DefaultEnabled: false},
	{Name: "test-brackets", Summary: "[ … ] or test in a bash script instead of [[ … ]]", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "alias-in-script", Summary: "an alias in a script: use a function", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "string-as-array", Summary: "a list of words in a string, split unquoted: use an array", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "duplicated-string", Summary: "the same string written several times: make it a constant", Kind: Count, Severity: "note", DefaultEnabled: true, DefaultMax: 2},
	{Name: "magic-number", Summary: "a number with no name", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "file-extension", Summary: "an executable ends in .sh, or a library does not", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "shebang-style", Summary: "the scripts of a project mix shebangs", Kind: Count, Severity: "note", DefaultEnabled: true},
	{Name: "setuid", Summary: "a script with the setuid or setgid bit", Kind: Count, Severity: "error", DefaultEnabled: true},
	// Copies, ShellCheck, and the checks of the check itself.
	{Name: "duplication", Summary: "a block of code is a copy of another one", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "shellcheck", Summary: "ShellCheck findings, one rule per SC code", Kind: Count, Severity: "warning", DefaultEnabled: true},
	{Name: "parse-error", Summary: "a file is not valid bash", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "baseline-stale", Summary: "a baseline row tolerates more than the code needs: lower it", Kind: Count, Severity: "error", DefaultEnabled: true},
	{Name: "disable-directive", Summary: "a bashq-disable comment with no reason, an unknown rule, or nothing to turn off", Kind: Count, Severity: "error", DefaultEnabled: true},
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
