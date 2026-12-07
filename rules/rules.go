// Package rules holds bashq's rules, one folder per rule: its code and Go
// tests, its page (README.md) and its proof (proof.test.sh). Importing this
// package registers them all with package check.
package rules

// One import per rule package; TestEveryRulePackageIsImported keeps the
// list complete.
import (
	_ "github.com/XavierChevalier/bashq/rules/arithmetic-injection"
	_ "github.com/XavierChevalier/bashq/rules/braced-variables"
	_ "github.com/XavierChevalier/bashq/rules/case-branch-length"
	_ "github.com/XavierChevalier/bashq/rules/case-too-many-branches"
	_ "github.com/XavierChevalier/bashq/rules/dollar-zero-path"
	_ "github.com/XavierChevalier/bashq/rules/download-without-checksum"
	_ "github.com/XavierChevalier/bashq/rules/embedded-program-length"
	_ "github.com/XavierChevalier/bashq/rules/err-trap-without-errtrace"
	_ "github.com/XavierChevalier/bashq/rules/exit-in-subshell"
	_ "github.com/XavierChevalier/bashq/rules/exit-status-lost"
	_ "github.com/XavierChevalier/bashq/rules/exit-trap-status"
	_ "github.com/XavierChevalier/bashq/rules/file-complexity"
	_ "github.com/XavierChevalier/bashq/rules/final-newline"
	_ "github.com/XavierChevalier/bashq/rules/formatting"
	_ "github.com/XavierChevalier/bashq/rules/function-shadows-builtin"
	_ "github.com/XavierChevalier/bashq/rules/getopts-optind"
	_ "github.com/XavierChevalier/bashq/rules/getopts-without-shift"
	_ "github.com/XavierChevalier/bashq/rules/global-variables"
	_ "github.com/XavierChevalier/bashq/rules/heredoc-length"
	_ "github.com/XavierChevalier/bashq/rules/indentation"
	_ "github.com/XavierChevalier/bashq/rules/interactive-command"
	_ "github.com/XavierChevalier/bashq/rules/nested-case"
	_ "github.com/XavierChevalier/bashq/rules/nested-ternary"
	_ "github.com/XavierChevalier/bashq/rules/one-statement-per-line"
	_ "github.com/XavierChevalier/bashq/rules/option-not-restored"
	_ "github.com/XavierChevalier/bashq/rules/pipefail-sigpipe"
	_ "github.com/XavierChevalier/bashq/rules/pipeline-length"
	_ "github.com/XavierChevalier/bashq/rules/polling-without-timeout"
	_ "github.com/XavierChevalier/bashq/rules/readonly-in-function"
	_ "github.com/XavierChevalier/bashq/rules/short-circuit-at-end"
	_ "github.com/XavierChevalier/bashq/rules/signal-trap-without-exit"
	_ "github.com/XavierChevalier/bashq/rules/source-not-found"
	_ "github.com/XavierChevalier/bashq/rules/substitution-depth"
	_ "github.com/XavierChevalier/bashq/rules/test-brackets"
	_ "github.com/XavierChevalier/bashq/rules/then-do-same-line"
	_ "github.com/XavierChevalier/bashq/rules/too-many-returns"
	_ "github.com/XavierChevalier/bashq/rules/trailing-whitespace"
	_ "github.com/XavierChevalier/bashq/rules/trap-overwritten"
	_ "github.com/XavierChevalier/bashq/rules/undefined-function"
)
