package unauthenticatedpackages

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "unauthenticated-packages",
		Summary:        "packages installed without checking their signature",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(unauthenticatedPackagesCheck)
}

// unauthenticatedPackagesFlags are, per package manager, the options that
// install packages whose signature was not checked.
var unauthenticatedPackagesFlags = map[string][]string{
	"apt":      {"--allow-unauthenticated", "--allow-insecure-repositories", "--allow-downgrades-unauthenticated", "--force-yes"},
	"apt-get":  {"--allow-unauthenticated", "--allow-insecure-repositories", "--force-yes"},
	"aptitude": {"--allow-untrusted"},
	"yum":      {"--nogpgcheck"},
	"dnf":      {"--nogpgcheck", "--no-gpgchecks"},
	"microdnf": {"--nogpgcheck"},
	"zypper":   {"--no-gpg-checks", "--gpg-auto-import-keys"},
	"rpm":      {"--nosignature", "--nodigest", "--nogpgcheck"},
	"apk":      {"--allow-untrusted"},
}

// unauthenticatedPackagesAptOptions are apt -o settings that turn the
// signature check off.
var unauthenticatedPackagesAptOptions = []string{
	"Acquire::AllowInsecureRepositories=true", "Acquire::AllowInsecureRepositories=1",
	"APT::Get::AllowUnauthenticated=true", "APT::Get::AllowUnauthenticated=1",
}

// unauthenticatedPackagesCheck reports packages installed without checking
// their signature: apt-get --allow-unauthenticated, yum --nogpgcheck,
// rpm --nosignature, a [trusted=yes] repository, and apt-key add, which
// trusts a key for every repository of the host.
func unauthenticatedPackagesCheck(in *check.Inspector) {
	if !in.On("unauthenticated-packages") {
		return
	}
	report := func(pos syntax.Pos, what string) {
		in.Add("unauthenticated-packages", pos, 1, what+" installs packages without checking their signature: keep the check, and add the repository's key with signed-by")
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CallExpr:
			name, args := check.Command(c)
			if name == "apt-key" {
				if len(args) > 0 {
					if v, _ := check.Static(args[0]); v == "add" || v == "adv" {
						in.Add("unauthenticated-packages", c.Pos(), 1, "apt-key "+v+" trusts the key for every repository of the host: put it in /etc/apt/keyrings and name it with signed-by")
					}
				}
				return true
			}
			flags, ok := unauthenticatedPackagesFlags[name]
			if !ok {
				return true
			}
			for i, w := range args {
				v, _ := check.Static(w)
				for _, f := range flags {
					if v == f || strings.HasPrefix(v, f+"=") {
						report(c.Pos(), name+" "+f)
						return true
					}
				}
				if strings.HasPrefix(name, "apt") && (v == "-o" || strings.HasPrefix(v, "-o")) {
					opt := strings.TrimPrefix(v, "-o")
					if opt == "" && i+1 < len(args) {
						opt, _ = check.Static(args[i+1])
					}
					for _, bad := range unauthenticatedPackagesAptOptions {
						if strings.EqualFold(opt, bad) {
							report(c.Pos(), name+" -o "+opt)
							return true
						}
					}
				}
			}
		case *syntax.Lit:
			if strings.Contains(c.Value, "trusted=yes") {
				report(c.Pos(), "a [trusted=yes] repository")
			}
		case *syntax.SglQuoted:
			if strings.Contains(c.Value, "trusted=yes") {
				report(c.Pos(), "a [trusted=yes] repository")
			}
		}
		return true
	})
}
