package cleartextprotocol

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "clear-text-protocol",
		Summary:        "a download or clone over http, ftp or telnet",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetClearText)
}

// securitynetClearURL matches a URL over a protocol with no encryption.
var securitynetClearURL = regexp.MustCompile(`^(?i)(http|ftp)://(\[[^\]]*\]|[^/:?#]*)`)

// securitynetFetchers download, clone or install from the URLs they are
// given.
var securitynetFetchers = map[string]bool{
	"curl": true, "wget": true, "aria2c": true, "axel": true, "git": true, "svn": true, "hg": true,
	"pip": true, "pip3": true, "npm": true, "yarn": true, "pnpm": true, "gem": true, "bundle": true,
}

// securitynetClearTools only talk in clear text, passwords included.
var securitynetClearTools = map[string]string{"telnet": "ssh", "ftp": "sftp", "tftp": "sftp", "rsh": "ssh", "rlogin": "ssh", "rcp": "scp"}

// securitynetLocal reports whether a host is this machine: nothing leaves
// it, clear text or not.
func securitynetLocal(host string) bool {
	host = strings.ToLower(host)
	return host == "localhost" || host == "[::1]" || strings.HasPrefix(host, "127.") || strings.HasSuffix(host, ".localhost")
}

// securitynetClearText reports clear-text-protocol: URLs over http or ftp
// given to the commands that download, clone or install from them (as an
// argument, or the value of an option: --index-url=…), and the tools that
// only speak clear text.
func securitynetClearText(in *check.Inspector) {
	if !in.On("clear-text-protocol") {
		return
	}
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if secure, ok := securitynetClearTools[name]; ok {
			in.Add("clear-text-protocol", c.Pos(), 1, fmt.Sprintf("%s sends and receives in clear text, passwords included: use %s", name, secure))
			return
		}
		if !securitynetFetchers[name] {
			return
		}
		for _, w := range args {
			p := check.Prefix(w)
			if strings.HasPrefix(p, "-") {
				_, p, _ = strings.Cut(p, "=")
			}
			if m := securitynetClearURL.FindStringSubmatch(p); m != nil && !securitynetLocal(m[2]) {
				in.Add("clear-text-protocol", w.Pos(), 1, fmt.Sprintf("%s:// sends and receives in clear text: anyone on the network can read or change it; use %s", strings.ToLower(m[1]), securitynetSecureOf(m[1])))
			}
		}
	})
}

// securitynetSecureOf names the encrypted protocol that replaces one.
func securitynetSecureOf(protocol string) string {
	if strings.EqualFold(protocol, "ftp") {
		return "sftp or https"
	}
	return "https"
}
