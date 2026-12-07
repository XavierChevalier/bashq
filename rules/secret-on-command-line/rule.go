package secretoncommandline

import (
	"regexp"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "secret-on-command-line",
		Summary:        "a secret passed as an argument, visible in ps",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetArgvSecret)
}

// securitynetArgvSecret reports secret-on-command-line: a password or a
// token in the arguments of a command, where any user of the machine reads
// it with ps, literal or not.
func securitynetArgvSecret(in *check.Inspector) {
	if !in.On("secret-on-command-line") {
		return
	}
	report := func(w *syntax.Word, what, fix string) {
		in.Add("secret-on-command-line", w.Pos(), 1, what+" puts a secret on the command line, where any user can read it with ps: "+fix)
	}
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		for i, w := range args {
			t := check.SecuritynetText(w)
			if securitynetHardcoded(w) {
				continue // hardcoded-secret reports it
			}
			next := ""
			if i+1 < len(args) {
				next = check.SecuritynetText(args[i+1])
			}
			switch {
			case securitynetURLPassword.MatchString(t):
				report(w, "a URL with a password", "give the password through the tool's own variable or file (.netrc, .pgpass, a git credential helper)")
				continue
			case strings.HasPrefix(t, "pass:") && name == "openssl":
				report(w, "openssl pass:", "use -pass env:VAR or -pass file:path")
				continue
			}
			switch name {
			case "mysql", "mariadb", "mysqldump", "mysqladmin":
				switch {
				case strings.HasPrefix(t, "-p") && len(t) > 2:
					report(w, name+" -p", "set MYSQL_PWD or use --defaults-extra-file")
				case strings.HasPrefix(t, "--password=") && len(t) > len("--password="):
					report(w, name+" --password", "set MYSQL_PWD or use --defaults-extra-file")
				}
			case "curl":
				if (t == "-u" || t == "--user") && strings.Contains(strings.TrimSuffix(next, ":"), ":") {
					report(w, "curl "+t+" user:password", "put it in a .netrc file (--netrc-file) or a config file (-K)")
				}
				if (t == "-H" || t == "--header") && securitynetSecretHeader.MatchString(next) {
					report(w, "curl "+t+" with a credential", "read the header from a file (-H @file)")
				}
			case "sshpass":
				if t == "-p" && i+1 < len(args) {
					report(w, "sshpass -p", "use sshpass -e (SSHPASS) or -f file")
				}
			case "wget":
				for _, opt := range []string{"--password=", "--http-password=", "--ftp-password=", "--proxy-password="} {
					if strings.HasPrefix(t, opt) && len(t) > len(opt) {
						report(w, "wget "+strings.TrimSuffix(opt, "="), "put it in a .netrc or .wgetrc file, or use --ask-password")
					}
				}
			case "docker", "podman", "helm", "nerdctl":
				if !check.SecuritynetHasWord(args, "login") {
					continue // docker run -p is a port
				}
				if ((t == "-p" || t == "--password") && i+1 < len(args)) || strings.HasPrefix(t, "--password=") {
					report(w, name+" login "+strings.SplitN(t, "=", 2)[0], "pipe it to --password-stdin")
				}
			case "htpasswd":
				if strings.HasPrefix(t, "-") && !strings.HasPrefix(t, "--") && strings.Contains(t, "b") {
					report(w, "htpasswd -b", "use htpasswd -i, which reads it on standard input")
				}
			}
		}
	})
}

// securitynetURLPassword matches a URL with a user and a password.
var securitynetURLPassword = regexp.MustCompile(`://[^/@\s:]+:[^/@\s]+@`)

// securitynetSecretHeader matches an HTTP header that carries a credential.
var securitynetSecretHeader = regexp.MustCompile(`(?i)^\s*(authorization|proxy-authorization|x-api-key|api-key|x-auth-token|private-token|cookie)\s*:\s*\S`)

// securitynetHardcoded reports whether hardcoded-secret reports a word: a
// literal given to a secret option, or a literal with the format of a
// credential. Fixing that finding fixes the command line too.
func securitynetHardcoded(w *syntax.Word) bool {
	v, ok := check.Static(w)
	if !ok {
		return false
	}
	if check.SecretOption.MatchString(v) {
		return true
	}
	for _, sv := range check.SecretValues {
		if sv.Re.MatchString(v) {
			return true
		}
	}
	return false
}
