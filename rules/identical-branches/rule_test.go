package identicalbranches

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestIdenticalBranches(t *testing.T) {
	checktest.Cases(t, "identical-branches", "", []checktest.Case{
		{"if and else alike", "if a; then\n  echo x\nelse\n  echo x\nfi\n", "3:(top level)"},
		{"elif alike", "f() {\n  if a; then b; elif c; then d; elif e; then b; fi\n}\n", "2:f"},
		{"different bodies", "if a; then echo x; else echo y; fi\n", ""},
		{"layout and comments do not count", "if a; then\n  echo   \"x\"  # one\nelse\n  echo \"x\"\nfi\n", "3:(top level)"},
		{"case items alike", "case $1 in\n  a) echo x ;;\n  b) echo y ;;\n  c) echo x ;;\nesac\n", "4:(top level)"},
		{"empty case items are fallthrough markers", "case $1 in\n  a) ;;\n  b) ;;\nesac\n", ""},
	})
}
