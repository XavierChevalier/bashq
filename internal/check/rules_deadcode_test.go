package check

import "testing"

func TestEmptyFunction(t *testing.T) {
	runCases(t, "empty-function", "", []ruleCase{
		{"colon body", "f() { :; }\n", "1:f"},
		{"real code", "f() { echo hi; }\n", ""},
		{"return alone", "f() {\n  return\n}\n", "1:f"},
		{"return 0 and true", "f() {\n  true\n  return 0\n}\n", "1:f"},
		{"return 1 is a behaviour", "f() { return 1; }\n", ""},
		{"subshell body", "f() ( : )\n", "1:f"},
		{"colon with an argument does something", "f() { : \"${X:=1}\"; }\n", ""},
		{"a comment in the body says why", "f() {\n  # plugins override it\n  :\n}\ng() {\n  : # plugins override it\n}\nh() {\n  :\n  # plugins override it\n}\n", ""},
		{"a comment above is no reason", "# Runs before the deploy.\nf() {\n  :\n}\n", "2:f"},
	})
	fs, _ := findingsOf(t, "empty-function", "g() {\n  :\n}\n", "")
	if f := fs[0]; f.Function != "g" || f.Message != "g does nothing: remove it, or say why in a comment" {
		t.Errorf("finding = %+v", f)
	}
}

func TestEmptyBlock(t *testing.T) {
	runCases(t, "empty-block", "", []ruleCase{
		{"empty then", "if a; then :; fi\n", "1:(top level)"},
		{"then with code", "if a; then b; fi\n", ""},
		{"empty else", "f() {\n  if a; then\n    b\n  else\n    true\n  fi\n}\n", "4:f"},
		{"empty elif", "if a; then b; elif c; then :; else d; fi\n", "1:(top level)"},
		{"empty loop body", "while a; do :; done\nfor x in y; do true; done\n", "1:(top level) 2:(top level)"},
		{"comment says it is deliberate", "if a; then\n  : # nothing to do yet\nfi\nwhile a; do\n  # wait\n  :\ndone\n", ""},
		{"empty last case branch", "case $x in\n  a) b ;;\n  *) ;;\nesac\n", "3:(top level)"},
		{"empty case branch before others excludes a value", "case $x in\n  a) ;;\n  *) b ;;\nesac\n", ""},
		{"last case branch with colon", "case $x in\n  a) b ;;\n  c) : ;;\nesac\n", "3:(top level)"},
	})
	fs, _ := findingsOf(t, "empty-block", "if a; then :; else b; fi\n", "")
	if f := fs[0]; f.Col != 7 || f.Message != "then does nothing: remove it, or invert the condition" {
		t.Errorf("finding = %+v", f)
	}
	// Only a then is fixed by inverting the condition.
	for src, want := range map[string]string{
		"if a; then b; else :; fi\n":             "else does nothing: remove it",
		"while a; do :; done\n":                  "loop body does nothing: remove the loop, or say in a comment that it waits on its condition",
		"case $x in\n  a) b ;;\n  *) ;;\nesac\n": "case branch does nothing: remove it",
	} {
		if fs, _ := findingsOf(t, "empty-block", src, ""); len(fs) != 1 || fs[0].Message != want {
			t.Errorf("%q: findings = %+v, want %q", src, fs, want)
		}
	}
}

func TestElseAfterReturn(t *testing.T) {
	runCases(t, "else-after-return", "", []ruleCase{
		{"return then else", "f() {\n  if a; then\n    return 1\n  else\n    b\n  fi\n}\n", "4:f"},
		{"no jump", "if a; then b; else c; fi\n", ""},
		{"no else", "if a; then exit 1; fi\nb\n", ""},
		{"exit, break, continue, in a group", "for x in y; do\n  if a; then { echo e; continue; }; else b; fi\ndone\n", "2:(top level)"},
		{"every branch leaves", "if a; then exit 1; elif b; then exit 2; else c; fi\n", "1:(top level)"},
		{"an elif that does not leave", "if a; then exit 1; elif b; then c; else d; fi\n", ""},
		{"elif after a jump is not reported", "if a; then exit 1; elif b; then c; fi\n", ""},
	})
	fs, _ := findingsOf(t, "else-after-return", "if a; then exit 1; else b; fi\n", "")
	if f := fs[0]; f.Col != 20 || f.Message != "else after a branch that leaves: move its body after the fi" || f.Severity != "note" {
		t.Errorf("finding = %+v", f)
	}
}

func TestLoopRunsOnce(t *testing.T) {
	runCases(t, "loop-runs-once", "", []ruleCase{
		{"break at the end", "for f in *.log; do\n  echo \"$f\"\n  break\ndone\n", "1:(top level)"},
		{"return and exit", "f() {\n  while read -r l; do\n    echo \"$l\"\n    return 0\n  done\n}\nuntil a; do exit 1; done\n", "2:f 7:(top level)"},
		{"break in a branch", "for f in *; do\n  if [[ -f $f ]]; then break; fi\ndone\n", ""},
		{"continue can skip the break", "for f in *; do\n  [[ -f $f ]] || continue\n  echo \"$f\"\n  break\ndone\n", ""},
		{"no jump", "for f in *; do echo \"$f\"; done\n", ""},
	})
	fs, _ := findingsOf(t, "loop-runs-once", "for f in *; do echo; break; done\n", "")
	if f := fs[0]; f.Message != "loop always stops in its first iteration: remove the loop, or the break at its end" {
		t.Errorf("finding = %+v", f)
	}
}

func TestDeadStore(t *testing.T) {
	runCases(t, "dead-store", "", []ruleCase{
		{"reassigned at once", "f() {\n  local n\n  n=1\n  n=2\n  echo \"$n\"\n}\n", "3:f"},
		{"local with a value", "f() {\n  local n=1\n  n=2\n}\n", "2:f"},
		{"other assignments in between", "a=1\nb=2\na=3\n", "1:(top level)"},
		{"read in between", "a=1\necho \"$a\"\na=2\n", ""},
		{"a command in between may read it", "a=1\nf\na=2\n", ""},
		{"new value reads the old one", "a=1\na=$((a + 1))\na=\"${a}x\"\n", ""},
		{"arithmetic read in between", "a=1\nb=$(( a * 2 ))\na=3\n", ""},
		{"command substitution may read it", "a=1\na=$(f)\n", ""},
		{"append keeps the value", "a=x\na+=y\n", ""},
		{"array element", "a[0]=1\na[0]=2\n", ""},
		{"special variable", "SECONDS=0\nSECONDS=5\n", ""},
		{"indirection", "a=1\nb=${!c}\na=2\n", ""},
		{"empty initialisation then substitution is a style", "f() {\n  local out=\"\"\n  out=$(cmd)\n}\n", ""},
		{"different blocks", "a=1\nif x; then a=2; fi\n", ""},
		{"inside a branch", "if x; then\n  a=1\n  a=2\nfi\n", "2:(top level)"},
		{"declare -n is not a plain store", "f() {\n  declare -n r=x\n  r=2\n}\n", ""},
	})
	fs, _ := findingsOf(t, "dead-store", "a=1\na=2\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "the value of a is overwritten before it is read: remove this assignment" {
		t.Errorf("finding = %+v", f)
	}
}

func TestDuplicateFunction(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"a script redefines a function of the library it sources", map[string]string{
			"lib/log.sh": "log() { echo \"$1\"; }\n",
			"run.sh":     "source \"$(dirname \"$0\")/lib/log.sh\"\nlog() { printf '%s\\n' \"$1\"; }\n",
		}, "run.sh:2:log"},
		{"independent scripts may both define usage", map[string]string{
			"a.sh": "usage() { echo a; }\n",
			"b.sh": "usage() { echo b; }\n",
		}, ""},
		{"twice at the top level of one file", map[string]string{
			"a.sh": "f() { echo 1; }\nf() { echo 2; }\n",
		}, "a.sh:2:f"},
		{"alternatives in an if", map[string]string{
			"a.sh": "if mac; then\n  f() { echo 1; }\nelse\n  f() { echo 2; }\nfi\n",
		}, ""},
		{"two libraries sourced by one script", map[string]string{
			"a.sh":    ". ./lib1.sh\n. ./lib2.sh\n",
			"lib1.sh": "f() { echo 1; }\n",
			"lib2.sh": "f() { echo 2; }\n",
		}, "lib2.sh:1:f"},
		{"the script's definition after the source replaces the library's", map[string]string{
			"app.sh":     "source \"$(dirname \"$0\")/lib/log.sh\"\nlog() { echo app; }\n",
			"lib/log.sh": "log() { echo lib; }\n",
		}, "app.sh:2:log"},
		{"the library sourced after the script's definition replaces it", map[string]string{
			"app.sh":     "log() { echo app; }\nsource lib/log.sh\n",
			"lib/log.sh": "log() { echo lib; }\n",
		}, "lib/log.sh:1:log"},
		{"libraries in the order the script sources them", map[string]string{
			"a.sh":    ". ./lib2.sh\n. ./lib1.sh\n",
			"lib1.sh": "f() { echo 1; }\n",
			"lib2.sh": "f() { echo 2; }\n",
		}, "lib1.sh:1:f"},
		{"two tools each source the lib/log.sh beside them", map[string]string{
			"a/run.sh":     "source \"$(dirname \"$0\")/lib/log.sh\"\nlog x\n",
			"a/lib/log.sh": "log() { echo a; }\n",
			"b/run.sh":     "source \"$(dirname \"$0\")/lib/log.sh\"\nlog x\n",
			"b/lib/log.sh": "log() { echo b; }\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := projectFindingsOf(t, "duplicate-function", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := projectFindingsOf(t, "duplicate-function", map[string]string{"a.sh": "f() { :; }\nf() { :; }\n"}, "")
	if f := fs[0]; f.Message != "f is already defined at a.sh:1: this definition replaces it" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = projectFindingsOf(t, "duplicate-function", map[string]string{
		"app.sh":     "log() { echo app; }\nsource lib/log.sh\n",
		"lib/log.sh": "log() { echo lib; }\n",
	}, "")
	if f := fs[0]; f.Message != "log is already defined at app.sh:1: this definition replaces it" {
		t.Errorf("finding = %+v", f)
	}
}

func TestIdenticalFunctions(t *testing.T) {
	body := "{\n  local dir=\"$1\"\n  mkdir -p \"$dir\"\n  chmod 700 \"$dir\"\n}\n"
	_, got := projectFindingsOf(t, "identical-functions", map[string]string{
		"a.sh": "make_dir() " + body,
		"b.sh": "echo start\nprepare() " + body,
	}, "")
	if got != "b.sh:2:prepare" {
		t.Errorf("findings = %q", got)
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"same file, other layout", map[string]string{
			"a.sh": "a() " + body + "b() { local dir=\"$1\"; mkdir -p \"$dir\"; chmod 700 \"$dir\"; }\n",
		}, "a.sh:6:b"},
		{"different bodies", map[string]string{
			"a.sh": "a() " + body + "b() { local dir=\"$1\"; mkdir -p \"$dir\"; chmod 755 \"$dir\"; }\n",
		}, ""},
		{"same name twice in a file is duplicate-function's", map[string]string{
			"a.sh": "a() " + body + "a() " + body,
		}, ""},
		{"same name in two scripts is a copy", map[string]string{
			"a.sh": "a() " + body,
			"b.sh": "a() " + body,
		}, "b.sh:1:a"},
		{"a subshell body is another behaviour", map[string]string{
			"a.sh": "a() " + body + "b() ( local dir=\"$1\"; mkdir -p \"$dir\"; chmod 700 \"$dir\" )\n",
		}, ""},
		{"short bodies are not compared", map[string]string{
			"a.sh": "a() { echo \"$1\" >&2; }\nb() { echo \"$1\" >&2; }\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := projectFindingsOf(t, "identical-functions", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := projectFindingsOf(t, "identical-functions", map[string]string{"a.sh": "a() " + body + "b() " + body}, "")
	if f := fs[0]; f.Message != "b has the same body as a at a.sh:1: keep one, in a library both source" {
		t.Errorf("finding = %+v", f)
	}
}

func TestUnusedFunction(t *testing.T) {
	_, got := projectFindingsOf(t, "unused-function", map[string]string{
		"run.sh": "#!/bin/bash\nused() { :; }\nold() { :; }\nused\n",
	}, "")
	if got != "run.sh:3:old" {
		t.Errorf("findings = %q", got)
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"called from another file", map[string]string{
			"lib.sh": "helper() { :; }\n",
			"run.sh": "#!/bin/bash\n. ./lib.sh\nhelper\n",
		}, ""},
		{"library function nobody calls", map[string]string{
			"lib.sh": "helper() { :; }\nspare() { :; }\n",
			"run.sh": "#!/bin/bash\n. ./lib.sh\nhelper\n",
		}, "lib.sh:2:spare"},
		{"library sourced by nobody is an API", map[string]string{
			"lib.sh": "api_call() { :; }\n",
		}, ""},
		{"recursion alone is no use", map[string]string{
			"a.sh": "#!/bin/bash\nloop() {\n  loop\n}\n",
		}, "a.sh:2:loop"},
		{"callback passed as an argument", map[string]string{
			"a.sh": "#!/bin/bash\nping_host() { :; }\nold() { :; }\nwith_retry ping_host\n",
		}, "a.sh:3:old"},
		{"trap string, complete -F, export -f, xargs", map[string]string{
			"a.sh": "#!/bin/bash\ncleanup() { :; }\n_comp() { :; }\nwork() { :; }\nrun() { :; }\ntrap 'cleanup; echo done' EXIT\ncomplete -F _comp tool\nexport -f work\nfind . | xargs -n1 run\n",
		}, ""},
		{"dynamic call silences the file and its libraries", map[string]string{
			"lib.sh": "cmd_start() { :; }\n",
			"run.sh": "#!/bin/bash\n. ./lib.sh\ncmd_stop() { :; }\n\"cmd_$1\"\n",
		}, ""},
		{"eval of a variable is dynamic", map[string]string{
			"a.sh": "#!/bin/bash\nf() { :; }\neval \"$action\"\n",
		}, ""},
		{"main called at the bottom", map[string]string{
			"a.sh": "#!/bin/bash\nmain() { :; }\nmain \"$@\"\n",
		}, ""},
		{"bashx runs the cases and hooks of a test file", map[string]string{
			"calc.test.sh": "#!/bin/bash\nbefore_all() { :; }\nbefore_each() { :; }\nafter_each() { :; }\ntest_should_add() { :; }\nold() { :; }\n",
			"run.sh":       "#!/bin/bash\ntest_helper() { :; }\nafter_all() { :; }\n",
		}, "calc.test.sh:6:old run.sh:2:test_helper run.sh:3:after_all"},
		{"a name in a comment is no use", map[string]string{
			"a.sh": "#!/bin/bash\n# old() was replaced\nold() { :; }\n",
		}, "a.sh:3:old"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := projectFindingsOf(t, "unused-function", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := projectFindingsOf(t, "unused-function", map[string]string{"a.sh": "#!/bin/bash\nold() { :; }\n"}, "")
	if f := fs[0]; f.Message != "old is never called, in any file: remove it" {
		t.Errorf("finding = %+v", f)
	}
}

func TestArgumentCountMismatch(t *testing.T) {
	_, got := projectFindingsOf(t, "argument-count-mismatch", map[string]string{
		"a.sh": "greet() {\n  echo \"hello $1\"\n}\ngreet bob alice\n",
	}, "")
	if got != "a.sh:4:(top level)" {
		t.Errorf("findings = %q", got)
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"right count", map[string]string{"a.sh": "f() { echo \"$1 $2\"; }\nf a \"b c\"\n"}, ""},
		{"no parameter, an argument", map[string]string{"a.sh": "f() { echo hi; }\nf x\n"}, "a.sh:2:(top level)"},
		{"too few", map[string]string{"a.sh": "copy() { cp \"$1\" \"$2\"; }\ncopy src\n"}, "a.sh:2:(top level)"},
		{"optional: tested", map[string]string{"a.sh": "f() {\n  if [[ -n $2 ]]; then echo \"$2\"; fi\n  echo \"$1\"\n}\nf a\n"}, ""},
		{"optional: default", map[string]string{"a.sh": "f() { echo \"$1\" \"${2:-none}\"; }\nf a\n"}, ""},
		{"variadic: $@", map[string]string{"a.sh": "f() { printf '%s\\n' \"$@\"; }\nf a b c\n"}, ""},
		{"variadic: $# and shift", map[string]string{"a.sh": "f() { (( $# )) || return; echo \"$1\"; }\nf a b\ng() { shift; echo \"$1\"; }\ng a b\n"}, ""},
		{"an unquoted variable may be any number of words", map[string]string{"a.sh": "f() { echo \"$1\"; }\nf $opts\ncopy() { cp \"$1\" \"$2\"; }\ncopy $files\n"}, ""},
		{"eval reads the parameters in a string", map[string]string{"a.sh": "append() { eval \"$1=\\$$1\\$2\"; }\nappend out x\nrun() ( eval \"$env\" '\"$@\"' )\nrun ls -l\n"}, ""},
		{"a parameter forwarded to a function is that function's business", map[string]string{"a.sh": "inner() { echo \"$1\" \"${2:-}\"; }\nouter() { inner \"$1\" \"$2\"; }\nouter x\n"}, ""},
		{"a parameter some calls pass is optional", map[string]string{"a.sh": "usage() { echo usage; exit $1; }\nusage 1\nusage\n"}, ""},
		{"an uncountable word before a certain one", map[string]string{"a.sh": "f() { echo \"$1\" \"$2\" \"$3\"; }\nf $opts x\n"}, ""},
		{"an array or a glob", map[string]string{"a.sh": "f() { echo \"$1\"; }\nf \"${list[@]}\"\nf *.txt\n"}, ""},
		{"defined twice: not sure which runs", map[string]string{"a.sh": "if x; then f() { :; }; else f() { echo \"$1\"; }; fi\nf a b\n"}, ""},
		{"across a sourced library", map[string]string{
			"lib.sh": "log() { echo \"$1\" >&2; }\n",
			"run.sh": "#!/bin/bash\n. ./lib.sh\nlog error \"$msg\"\n",
		}, "run.sh:3:(top level)"},
		{"an unrelated script calls a command of that name", map[string]string{
			"lib.sh": "log() { echo \"$1\" >&2; }\n",
			"run.sh": "#!/bin/bash\nlog error \"$msg\"\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := projectFindingsOf(t, "argument-count-mismatch", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	for script, want := range map[string]string{
		"f() { echo hi; }\nf x y\n":            "f is called with 2 arguments but reads none: remove them, or use them",
		"f() { echo \"$1\"; }\nf x y\n":        "f is called with 2 arguments but reads only up to $1: remove the extra ones, or use them",
		"f() { echo \"$1\" \"$3\"; }\nf x y\n": "f reads $3 but is called with 2 arguments: pass them all, or give $3 a default",
	} {
		fs, _ := projectFindingsOf(t, "argument-count-mismatch", map[string]string{"a.sh": script}, "")
		if len(fs) != 1 || fs[0].Message != want {
			t.Errorf("%q: findings = %+v, want %q", script, fs, want)
		}
	}
}

func TestRedundantJump(t *testing.T) {
	runCases(t, "redundant-jump", "", []ruleCase{
		{"return at the end of a function", "f() {\n  echo hi\n  return\n}\n", "3:f"},
		{"return with a status", "f() {\n  echo hi\n  return 1\n}\n", ""},
		{"return earlier", "f() {\n  [[ -n $1 ]] || return\n  echo hi\n}\n", ""},
		{"return alone is an empty function", "f() { return; }\n", ""},
		{"return in a function a trap runs", "cleanup() {\n  rm -f \"$tmp\"\n  return\n}\ntrap cleanup EXIT\n", ""},
		{"return in a function a trap handler calls", "remove() {\n  rm -f \"$1\"\n  return\n}\non_exit() { remove \"$tmp\"; }\ntrap 'on_exit' EXIT\n", ""},
		{"return in a function no trap runs", "f() {\n  echo hi\n  return\n}\ntrap cleanup EXIT\nf\n", "3:f"},
		{"continue at the end of a loop", "for x in a b; do\n  echo \"$x\"\n  continue\ndone\n", "3:(top level)"},
		{"continue in a branch", "while read -r l; do\n  if [[ -z $l ]]; then continue; fi\n  echo \"$l\"\ndone\n", ""},
		{"continue to an outer loop", "for a in x; do\n  for b in y; do\n    echo\n    continue 2\n  done\ndone\n", ""},
	})
	fs, _ := findingsOf(t, "redundant-jump", "while a; do\n  b\n  continue\ndone\n", "")
	if f := fs[0]; f.Message != "continue at the end of a loop changes nothing: remove it" || f.Severity != "note" {
		t.Errorf("finding = %+v", f)
	}
}
