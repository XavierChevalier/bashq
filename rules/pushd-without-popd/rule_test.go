package pushdwithoutpopd

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestPushdWithoutPopd(t *testing.T) {
	checktest.Cases(t, "pushd-without-popd", "", []checktest.Case{
		{"pushd without popd", "f() {\n  pushd /srv >/dev/null\n  make\n}\n", "2:f"},
		{"balanced", "f() {\n  pushd /srv >/dev/null || return\n  make\n  popd >/dev/null\n}\n", ""},
		{"two pushds, one popd: the last is left", "f() {\n  pushd a\n  pushd b\n  popd\n}\n", "3:f"},
		{"top level", "pushd /srv\nmake\n", "1:(top level)"},
		{"top level balanced, function apart", "pushd /srv\nf() { popd; }\npopd\n", ""},
		{"in a subshell", "f() {\n  ( pushd /srv && make )\n}\n", ""},
		{"popd in a nested function does not count", "f() {\n  pushd /srv\n  g() { popd; }\n}\n", "2:f"},
	})
}
