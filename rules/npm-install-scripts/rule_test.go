package npminstallscripts

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestNpmInstallScripts(t *testing.T) {
	checktest.Cases(t, "npm-install-scripts", "", []checktest.Case{
		{"npm ci", "npm ci\n", "1:(top level)"},
		{"every installer", "f() {\n  npm install -g serve\n  yarn\n  yarn add left-pad\n}\n", "2:f 3:f 4:f"},
		{"pnpm runs no dependency script unless allowed", "pnpm install\npnpm i --frozen-lockfile\npnpm add left-pad\n", ""},
		{"ignore-scripts", "npm ci --ignore-scripts\nyarn install --ignore-scripts\n", ""},
		{"other subcommands", "npm run build\nnpm test\nyarn run lint\npnpm exec tsc\n", ""},
		{"turned off for the file", "export npm_config_ignore_scripts=true\nnpm ci\n", ""},
		{"turned off by npm config", "npm config set ignore-scripts true\nnpm install\n", ""},
	})
	fs, _ := checktest.Findings(t, "npm-install-scripts", "npm ci\n", "")
	if f := fs[0]; f.Message != "npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself" {
		t.Errorf("message = %q", f.Message)
	}
}
