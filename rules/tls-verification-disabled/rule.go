package tlsverificationdisabled

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "tls-verification-disabled",
		Summary:        "TLS certificates are not checked: curl -k, wget --no-check-certificate",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetTLS)
}

// securitynetTLS reports tls-verification-disabled.
func securitynetTLS(in *check.Inspector) {
	if !in.On("tls-verification-disabled") {
		return
	}
	report := func(w *syntax.Word, what string) {
		in.Add("tls-verification-disabled", w.Pos(), 1, what+" does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA")
	}
	setting := func(w *syntax.Word, name, value string) {
		switch {
		case name == "GIT_SSL_NO_VERIFY":
			report(w, "GIT_SSL_NO_VERIFY")
		case (name == "NODE_TLS_REJECT_UNAUTHORIZED" || name == "PYTHONHTTPSVERIFY") && value == "0":
			report(w, name+"=0")
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil {
			v, _ := check.Static(a.Value)
			setting(&syntax.Word{Parts: []syntax.WordPart{a.Name}}, a.Name.Value, v)
		}
		return true
	})
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if first, _ := check.Static(c.Args[0]); first == "env" {
			for _, w := range c.Args[1:] {
				v, _ := check.Static(w)
				if key, value, ok := strings.Cut(v, "="); ok {
					setting(w, key, value)
				}
			}
		}
		switch name {
		case "curl":
			if w := check.SecuritynetOption(args, securitynetCurlValues, "k", "--insecure"); w != nil {
				report(w, "curl --insecure")
			}
		case "wget":
			if w := check.SecuritynetOption(args, "", "", "--no-check-certificate"); w != nil {
				report(w, "wget --no-check-certificate")
			}
		case "pip", "pip3":
			if w := check.SecuritynetOption(args, "", "", "--trusted-host"); w != nil {
				report(w, "pip --trusted-host")
			}
		case "npm", "yarn", "pnpm":
			for i, w := range args {
				if v, _ := check.Static(w); v == "strict-ssl" && i+1 < len(args) {
					if next, _ := check.Static(args[i+1]); securitynetFalse(next) {
						report(w, name+" strict-ssl false")
					}
				}
			}
		case "kubectl", "helm", "oc":
			for _, w := range args {
				v, _ := check.Static(w)
				if v == "--insecure-skip-tls-verify" || v == "--insecure-skip-tls-verify=true" {
					report(w, name+" --insecure-skip-tls-verify")
				}
			}
		case "git":
			for i, w := range args {
				v, _ := check.Static(w)
				key, value, ok := strings.Cut(v, "=")
				if ok && strings.EqualFold(key, "http.sslVerify") && securitynetFalse(value) && i > 0 {
					if prev, _ := check.Static(args[i-1]); prev == "-c" {
						report(w, "git -c http.sslVerify=false")
					}
				}
				if strings.EqualFold(v, "http.sslVerify") && i+1 < len(args) {
					if next, _ := check.Static(args[i+1]); securitynetFalse(next) {
						report(w, "git config http.sslVerify false")
					}
				}
			}
		}
	})
}

// securitynetFalse reports whether a setting turns something off.
func securitynetFalse(v string) bool {
	switch strings.ToLower(v) {
	case "false", "0", "no", "off":
		return true
	}
	return false
}

// securitynetCurlValues are the short options of curl followed by a value.
const securitynetCurlValues = "AbcCdDeEFHKmoPQrtTuUwxXyYz"
