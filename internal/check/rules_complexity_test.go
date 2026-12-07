package check

import (
	"strings"
	"testing"
)

func TestTooManyReturns(t *testing.T) {
	six := "f() {\n" + strings.Repeat("  [[ -n $a ]] || return 1\n", 5) + "  exit 0\n}\n"
	fs, got := findingsOf(t, "too-many-returns", six, "")
	if got != "1:f" || fs[0].Value != 6 || fs[0].Message != "f has 6 return and exit statements (max 5)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	runCases(t, "too-many-returns", "", []ruleCase{
		{"five is the max", "f() {\n" + strings.Repeat("  return 1\n", 5) + "}\n", ""},
		{"nested function counts for itself", "f() {\n  g() {\n" + strings.Repeat("    return 1\n", 6) + "  }\n  return 0\n}\n", "2:g"},
		{"top level is not a function", strings.Repeat("exit 1\n", 9), ""},
		{"words in strings do not count", "f() {\n  echo return exit return exit return exit\n}\n", ""},
	})
}

// complexityCase returns a case on $1 with n branches, each one line.
func complexityCase(n int) string {
	var b strings.Builder
	b.WriteString("f() {\n  case $1 in\n")
	for i := range n {
		b.WriteString("    v" + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ") x ;;\n")
	}
	b.WriteString("  esac\n}\n")
	return b.String()
}

func TestCaseTooManyBranches(t *testing.T) {
	fs, got := findingsOf(t, "case-too-many-branches", complexityCase(31), "")
	if got != "2:f" || fs[0].Value != 31 || fs[0].Col != 3 || fs[0].Message != "case has 31 branches (max 30)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	runCases(t, "case-too-many-branches", "", []ruleCase{
		{"thirty is the max", complexityCase(30), ""},
		{"alternatives are one branch", "case $1 in\n  a|b|c|d) x ;;\nesac\n", ""},
	})
	if _, got := findingsOf(t, "case-too-many-branches", "case $1 in\n  a) x ;;\n  b) y ;;\n  *) z ;;\nesac\n", "rules:\n  case-too-many-branches: {max: 2}\n"); got != "1:(top level)" {
		t.Errorf("max 2: %q", got)
	}
}

func TestCaseBranchLength(t *testing.T) {
	long := "case $1 in\n  start)\n" + strings.Repeat("    step\n", 10) + "    ;;\n  stop) halt ;;\nesac\n"
	fs, got := findingsOf(t, "case-branch-length", long, "")
	if got != "2:(top level)" || fs[0].Value != 12 || fs[0].Message != "case branch start) is 12 lines long (max 10)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	runCases(t, "case-branch-length", "", []ruleCase{
		{"ten is the max", "case $1 in\n  a)\n" + strings.Repeat("    step\n", 8) + "    ;;\nesac\n", ""},
		{"last branch without ;;", "f() {\n  case $1 in\n    a) x ;;\n    *)\n" + strings.Repeat("      step\n", 10) + "  esac\n}\n", "4:f"},
	})
	fs, _ = findingsOf(t, "case-branch-length", "case $1 in\n  -h|--help)\n"+strings.Repeat("    step\n", 10)+"    ;;\nesac\n", "")
	if len(fs) != 1 || !strings.HasPrefix(fs[0].Message, "case branch -h|--help) is 12 lines long") {
		t.Errorf("alternatives: %+v", fs)
	}
}

func TestNestedCase(t *testing.T) {
	script := "f() {\n  case $1 in\n    a)\n      case $2 in\n        x) y ;;\n      esac\n      ;;\n  esac\n}\n"
	fs, got := findingsOf(t, "nested-case", script, "")
	if got != "4:f" || fs[0].Col != 7 || fs[0].Message != "case inside a case: move the inner one to a function" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	runCases(t, "nested-case", "", []ruleCase{
		{"cases one after the other", "case $1 in a) x ;; esac\ncase $2 in b) y ;; esac\n", ""},
		{"case in a function declared in a branch", "case $1 in\n  a)\n    g() { case $2 in b) y ;; esac; }\n    ;;\nesac\n", ""},
		{"three levels: each inner once", "case $1 in\n a)\n  case $2 in\n   b)\n    case $3 in c) z ;; esac\n    ;;\n  esac\n  ;;\nesac\n", "3:(top level) 5:(top level)"},
		{"in a subshell of a branch", "case $1 in\n  a) x=$(case $2 in b) echo y ;; esac) ;;\nesac\n", "2:(top level)"},
	})
}

func TestNestedTernary(t *testing.T) {
	fs, got := findingsOf(t, "nested-ternary", "f() {\n  (( x = a ? b ? 1 : 2 : 3 ))\n}\n", "")
	if got != "2:f" || fs[0].Message != "nested ?: operators: use an if" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	runCases(t, "nested-ternary", "", []ruleCase{
		{"one ternary", "(( x = a ? 1 : 2 ))\n", ""},
		{"in an arithmetic expansion", "echo $(( a ? 1 : b ? 2 : 3 ))\n", "1:(top level)"},
		{"in the condition", "(( x = (a ? b : c) ? 1 : 2 ))\n", "1:(top level)"},
		{"two ternaries side by side", "(( x = a ? 1 : 2, y = b ? 3 : 4 ))\n", ""},
	})
	if fs, _ := findingsOf(t, "nested-ternary", "(( x = a ? b ? 1 : c ? 2 : 3 : 4 ))\n", ""); len(fs) != 2 {
		t.Errorf("three levels: want each inner once, got %+v", fs)
	}
}

func TestPipelineLength(t *testing.T) {
	fs, got := findingsOf(t, "pipeline-length", "f() {\n  cat log | grep x | sort | uniq -c | sort -rn | head\n}\n", "")
	if got != "2:f" || fs[0].Value != 6 || fs[0].Col != 3 || fs[0].Message != "pipeline has 6 stages: name the steps with functions, or do the work in one awk (max 5)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	runCases(t, "pipeline-length", "", []ruleCase{
		{"five is the max", "a | b | c | d | e\n", ""},
		{"over several lines, |& included", "a |\n  b |&\n  c |\n  d |\n  e |\n  f\n", "1:(top level)"},
		{"pipeline in a substitution counts alone", "x=$(a | b | c) | d | e | f | g\n", ""},
		{"lists are not pipes", "a && b && c && d && e && f\n", ""},
	})
}

func TestSubstitutionDepth(t *testing.T) {
	fs, got := findingsOf(t, "substitution-depth", "f() {\n  x=$(a \"$(b \"$(c)\")\")\n}\n", "")
	if got != "2:f" || fs[0].Value != 3 || fs[0].Message != "command substitutions nested 3 deep: give the inner results a name (max 2)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	runCases(t, "substitution-depth", "", []ruleCase{
		{"two is the max", "x=$(a \"$(b)\")\n", ""},
		{"siblings do not add up", "x=$(a \"$(b)\" \"$(c)\" \"$(d)\")\n", ""},
		{"process substitution and backticks", "diff <(a \"$(b `c`)\") x\n", "1:(top level)"},
		{"the deepest branch counts", "x=$(a \"$(b)\" \"$(c \"$(d)\")\")\n", "1:(top level)"},
	})
}

// complexityAwk returns an awk call whose program spans n lines.
func complexityAwk(n int) string {
	return "f() {\n  awk '\n" + strings.Repeat("    { print }\n", n-2) + "  ' file\n}\n"
}

func TestEmbeddedProgramLength(t *testing.T) {
	fs, got := findingsOf(t, "embedded-program-length", complexityAwk(21), "")
	if got != "2:f" || fs[0].Value != 21 || fs[0].Message != "awk program is 21 lines long: move it to a file of its own (max 20)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	body := strings.Repeat("x\n", 20)
	runCases(t, "embedded-program-length", "", []ruleCase{
		{"twenty is the max", complexityAwk(20), ""},
		{"awk with options", "awk -F: -v n=1 '\n" + body + "' /etc/passwd\n", "1:(top level)"},
		{"awk -f reads a file", "awk -f prog.awk '\n" + body + "'\n", ""},
		{"sed -e", "sed -n -e '\n" + body + "' file\n", "1:(top level)"},
		{"jq with --arg", "jq --arg k v '\n" + body + "' in.json\n", "1:(top level)"},
		{"python -c", "python3 -c '\n" + body + "'\n", "1:(top level)"},
		{"perl -E", "sudo perl -E '\n" + body + "'\n", "1:(top level)"},
		{"python running a file", "python3 tool.py '\n" + body + "'\n", ""},
		{"python reading a heredoc", "python3 - <<'EOF'\n" + body + "x\nEOF\n", "1:(top level)"},
		{"node reading a heredoc", "node <<EOF\n" + body + "x\nEOF\n", "1:(top level)"},
		{"heredoc at the max", "python3 -u - <<EOF\n" + body + "EOF\n", ""},
		{"cat of a heredoc is text", "cat <<EOF\n" + body + body + "EOF\n", ""},
		{"short heredoc", "python3 <<EOF\nprint(1)\nEOF\n", ""},
	})
}

func TestHeredocLength(t *testing.T) {
	fs, got := findingsOf(t, "heredoc-length", "f() {\n  cat <<EOF >conf\n"+strings.Repeat("key=value\n", 51)+"EOF\n}\n", "")
	if got != "2:f" || fs[0].Value != 51 || fs[0].Message != "heredoc is 51 lines long: move it to a template file (max 50)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	lines := strings.Repeat("text\n", 50)
	runCases(t, "heredoc-length", "", []ruleCase{
		{"fifty is the max", "cat <<EOF\n" + lines + "EOF\n", ""},
		{"<<- with tabs", "cat <<-EOF\n" + strings.Repeat("\ttext\n", 51) + "\tEOF\n", "1:(top level)"},
		{"an interpreter's program is not a heredoc here", "python3 - <<EOF\n" + lines + "x\nEOF\n", ""},
		{"here-string", "cat <<< \"$big\"\n", ""},
		{"empty heredoc", "cat <<EOF\nEOF\n", ""},
	})
}

func TestFileComplexity(t *testing.T) {
	// complex is a function of cognitive complexity 6; the top level adds 1.
	script := complex + "if a; then b; fi\n"
	fs, got := findingsOf(t, "file-complexity", script, "rules:\n  file-complexity: {max: 6}\n")
	if got != "1:" || fs[0].Value != 7 || fs[0].Message != "file has a cognitive complexity of 7 in total: split it into libraries (max 6)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := findingsOf(t, "file-complexity", script, "rules:\n  file-complexity: {max: 7}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
	if _, got := findingsOf(t, "file-complexity", script, ""); got != "" {
		t.Errorf("default max 200: %q", got)
	}
}

func TestGlobalVariables(t *testing.T) {
	var b strings.Builder
	for i := range 21 {
		b.WriteString("v" + string(rune('a'+i)) + "=1\n")
	}
	fs, got := findingsOf(t, "global-variables", b.String(), "")
	if got != "1:" || fs[0].Value != 21 || fs[0].Message != "file has 21 global variables: pass values as arguments, or make the constants readonly (max 20)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	count := func(script string) int {
		t.Helper()
		fs, _ := findingsOf(t, "global-variables", script, "rules:\n  global-variables: {max: 1}\n")
		if len(fs) == 0 {
			return 0 // at or under 1
		}
		return fs[0].Value
	}
	cases := []struct {
		name   string
		script string
		want   int
	}{
		{"each name once", "a=1\na=2\nb=3\n", 2},
		{"declare, export, typeset, for", "declare a=1\nexport b=2\ntypeset c\nfor d in x; do :; done\n", 4},
		{"readonly is a constant", "readonly A=1 B=2\ndeclare -r C=3\nd=4\ne=5\n", 2},
		{"made readonly later", "a=1\nreadonly a\nb=2\nc=3\n", 2},
		{"made readonly in a function", "a=1\nb=2\nc=3\nd=4\ninit() { readonly a b; }\n", 2},
		{"a local made readonly is not the global", "a=1\nb=2\nc=3\nf() {\n  local a=0\n  readonly a\n}\n", 3},
		{"declare -g in a function", "f() {\n  declare -g seen=1 count=0\n  local x=1\n  y=2\n}\nz=1\n", 3},
		{"subshells do not count", "( a=1; b=2 )\nx=$(c=3; echo)\nd=1\ne=2\n", 3},
		{"prefix assignments do not count", "LC_ALL=C sort f\nIFS=, read -r a\nb=1\nc=2\n", 2},
	}
	for _, tc := range cases {
		if got := count(tc.script); got != tc.want {
			t.Errorf("%s: %d globals, want %d", tc.name, got, tc.want)
		}
	}
}
