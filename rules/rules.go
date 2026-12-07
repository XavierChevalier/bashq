// Package rules holds bashq's rules, one folder per rule: its code and Go
// tests, its page (README.md) and its proof (proof.test.sh). Importing this
// package registers them all with package check.
package rules

// One import per rule package; TestEveryRulePackageIsImported keeps the
// list complete.
import (
	_ "github.com/XavierChevalier/bashq/rules/dollar-zero-path"
)
