package hostkeyverificationdisabled

import (
	"regexp"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "host-key-verification-disabled",
		Summary:        "SSH host keys are not checked: StrictHostKeyChecking=no",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetHostKey)
}

// securitynetSSHClients take ssh options, themselves or for the ssh they
// run (rsync -e "ssh -o …").
var securitynetSSHClients = map[string]bool{"ssh": true, "scp": true, "sftp": true, "autossh": true, "sshfs": true, "rsync": true, "mosh": true, "git": true}

// securitynetNoHostKey matches the ssh options that turn host key checking
// off. accept-new is not one: it trusts a new host once, then rejects a
// changed key.
var securitynetNoHostKey = regexp.MustCompile(`(?i)(StrictHostKeyChecking\s*[= ]\s*(no|off|false)\b|UserKnownHostsFile\s*[= ]\s*/dev/null)`)

// securitynetHostKey reports host-key-verification-disabled.
func securitynetHostKey(in *check.Inspector) {
	if !in.On("host-key-verification-disabled") {
		return
	}
	report := func(w *syntax.Word, text string) bool {
		if m := securitynetNoHostKey.FindString(text); m != "" {
			in.Add("host-key-verification-disabled", w.Pos(), 1, m+" does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked)")
			return true
		}
		return false
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		// The ssh that git and rsync run.
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil && a.Value != nil {
			switch a.Name.Value {
			case "GIT_SSH_COMMAND", "RSYNC_RSH":
				report(a.Value, check.Prefix(a.Value))
			}
		}
		return true
	})
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if !securitynetSSHClients[name] {
			return
		}
		for _, w := range args {
			if report(w, check.Prefix(w)) {
				return
			}
		}
	})
}
