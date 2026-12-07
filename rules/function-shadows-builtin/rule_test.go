package functionshadowsbuiltin

import (
	"sort"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionShadowsBuiltin(t *testing.T) {
	checktest.Cases(t, "function-shadows-builtin", "", []checktest.Case{
		{"a function named like a builtin", "test() {\n  echo run\n}\n", "1:test"},
		{"the function keyword", "function echo {\n  printf '%s\\n' \"$*\"\n}\n", "1:echo"},
		{"a builtin made of punctuation", "[() {\n  return 0\n}\n", "1:["},
		{"a definition in a function replaces it too", "setup() {\n  read() { REPLY=y; }\n}\n", "2:read"},
		{"each definition is reported", "if [[ -t 1 ]]; then\n  echo() { printf '%s\\n' \"$*\"; }\nelse\n  echo() { :; }\nfi\n", "2:echo 4:echo"},
		{"a keyword that function defines", "function time {\n  date\n}\n", "1:time"},
		{"a wrapper that calls builtin", "cd() {\n  builtin cd \"$@\" && ls\n}\n", ""},
		{"a wrapper that calls command", "echo() {\n  command echo \"[app]\" \"$@\"\n}\n", ""},
		{"a wrapper that calls \\builtin, past aliases", "read() {\n  \\builtin read -r \"$@\"\n}\n", ""},
		{"a wrapper that calls command -p", "pwd() {\n  command -p -- pwd -P\n}\n", ""},
		{"a wrapper in a subshell of its body", "cd() (\n  builtin cd \"$1\" && pwd\n)\n", ""},
		{"a wrapper of a name it cannot read", "exit() {\n  cleanup\n  builtin \"${FUNCNAME[0]}\" \"$@\"\n}\n", ""},
		{"command -v does not call it", "cd() {\n  command -v cd\n}\n", "1:cd"},
		{"builtin of another name is no wrapper", "read() {\n  builtin echo y\n}\n", "1:read"},
		{"an external command", "curl() {\n  echo '{}'\n}\ndate() { echo 2020; }\nls() { :; }\n", ""},
		{"an interactive builtin", "help() {\n  echo \"usage: $0 <cmd>\"\n}\nhistory() { :; }\n", ""},
		{"a name that only starts like a builtin", "test_x() { :; }\nread_config() { :; }\ncd::up() { :; }\nTest() { :; }\n", ""},
		{"a definition in a subshell", "(\n  cd() { :; }\n  cd /\n)\nout=$(echo() { :; }; echo)\ndiff <(pwd() { :; }; pwd) /dev/null\n", ""},
		{"a definition in a pipeline", "{ read() { :; }; read; } < /dev/null | cat\n", ""},
		{"a definition in the background", "{ wait() { :; }; } &\n", ""},
		{"a definition in a coproc", "coproc { read() { :; }; read; }\n", ""},
		{"a stub in a test case", "test_should_ask() {\n  read() { REPLY=y; }\n  confirm\n}\nbefore_each() {\n  cd() { :; }\n}\n", ""},
		{"a test file's mock heredoc", "test_should_stub() {\n  mock cd <<'EOF'\ncd() { :; }\nEOF\n}\n", ""},
		{"a polyfill under a test of its name", "if ! command -v mapfile >/dev/null; then\n  mapfile() { :; }\nfi\ntype -t readarray >/dev/null || readarray() { :; }\n", ""},
		{"a polyfill under a test of the bash version", "if (( BASH_VERSINFO[0] < 4 )); then\n  mapfile() { :; }\nfi\ncase $BASH_VERSION in\n  3.*) readarray() { :; } ;;\nesac\n", ""},
		{"a condition about something else", "if [[ -t 1 ]]; then\n  printf() { :; }\nfi\n", "2:printf"},
		{"a bash builtin in a sh script", "#!/bin/sh\npushd() { cd \"$1\"; }\nsource() { . \"$@\"; }\n", ""},
		{"a builtin of sh in a sh script", "#!/bin/sh\necho() { printf '%s\\n' \"$*\"; }\n", "2:echo"},
	})
}

func TestFunctionShadowsBuiltinMessage(t *testing.T) {
	fs, got := checktest.Findings(t, "function-shadows-builtin", "#!/usr/bin/env bash\ntest() {\n  go test ./...\n}\n", "")
	if got != "2:test" {
		t.Fatalf("findings = %q", got)
	}
	f := fs[0]
	want := "function test replaces the builtin test for the whole script and the libraries it sources: every test call runs the function; rename it, e.g. app::test"
	if f.Message != want || f.Col != 0 || f.EndLine != 4 || f.Severity != "warning" {
		t.Errorf("finding = %+v\nwant message %q, no column, end line 4, warning", f, want)
	}
	fs, _ = checktest.Findings(t, "function-shadows-builtin", "function time {\n  date\n}\n", "")
	if want := "function time is named like the keyword time: a call to time runs the keyword, never the function; rename it, e.g. app::time"; len(fs) != 1 || fs[0].Message != want {
		t.Errorf("keyword findings = %+v, want %q", fs, want)
	}
	fs, _ = checktest.Findings(t, "function-shadows-builtin", "[() { :; }\n", "")
	if want := "function [ replaces the builtin [ for the whole script and the libraries it sources: every [ call runs the function; rename it"; len(fs) != 1 || fs[0].Message != want {
		t.Errorf("[ findings = %+v, want %q", fs, want)
	}
}

// TestFunctionShadowsBuiltinLists keeps the lists in step with bash 5.2:
// compgen -b and compgen -k.
func TestFunctionShadowsBuiltinLists(t *testing.T) {
	const builtins = ". : [ alias bg bind break builtin caller cd command compgen complete compopt continue declare dirs disown echo enable eval exec exit export false fc fg getopts hash help history jobs kill let local logout mapfile popd printf pushd pwd read readarray readonly return set shift shopt source suspend test times trap true type typeset ulimit umask unalias unset wait"
	const keywords = "if then else elif fi case esac for select while until do done in function time { } ! [[ ]] coproc"
	interactive := "bg bind fc fg help history logout suspend"
	var got []string
	for name := range functionShadowsBuiltinBuiltins {
		got = append(got, name)
	}
	got = append(got, strings.Fields(interactive)...)
	sort.Strings(got)
	want := strings.Fields(builtins)
	sort.Strings(want)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("builtins and interactive builtins =\n%s\nwant compgen -b =\n%s", strings.Join(got, " "), strings.Join(want, " "))
	}
	if len(functionShadowsBuiltinKeywords) != len(strings.Fields(keywords)) {
		t.Errorf("%d keywords, want the %d of compgen -k", len(functionShadowsBuiltinKeywords), len(strings.Fields(keywords)))
	}
	for _, k := range strings.Fields(keywords) {
		if !functionShadowsBuiltinKeywords[k] {
			t.Errorf("keyword %s is missing", k)
		}
	}
}
