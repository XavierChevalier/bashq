package secretreadvisible

import (
	"fmt"
	"regexp"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "secret-read-visible",
		Summary:        "a password is read without read -s",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetReadVisible)
}

// securitynetReadValues are the options of read followed by a value.
const securitynetReadValues = "adinNptu"

// securitynetSecretPrompt matches a prompt that asks for a secret.
var securitynetSecretPrompt = regexp.MustCompile(`(?i)(password|passphrase|passwd|secret|token|api.?key|pin\b)`)

// securitynetReadVisible reports secret-read-visible: read without -s,
// which echoes what is typed, into a variable named like a secret or after
// a prompt asking for one.
func securitynetReadVisible(in *check.Inspector) {
	if !in.On("secret-read-visible") {
		return
	}
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if name != "read" || check.SecuritynetOption(args, securitynetReadValues, "s") != nil {
			return
		}
		for _, w := range check.AssignedBy("read", args) {
			if v, _ := check.Static(w); check.SecretName.MatchString(v) {
				in.Add("secret-read-visible", c.Pos(), 1, fmt.Sprintf("read shows %s on the screen as it is typed: use read -s", v))
				return
			}
		}
		if prompt := check.SecuritynetOptionValue(args, securitynetReadValues, 'p'); securitynetSecretPrompt.MatchString(prompt) {
			in.Add("secret-read-visible", c.Pos(), 1, fmt.Sprintf("read shows the answer to %q on the screen as it is typed: use read -s", prompt))
		}
	})
}
