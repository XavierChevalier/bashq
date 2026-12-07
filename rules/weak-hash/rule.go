package weakhash

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "weak-hash",
		Summary:        "md5 or sha1 checks the integrity of a file",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetWeakHash)
}

// securitynetWeakHash reports weak-hash: md5 and sha1, which an attacker
// can make collide, computing or checking a digest.
func securitynetWeakHash(in *check.Inspector) {
	if !in.On("weak-hash") {
		return
	}
	// Only integrity checks: a digest checked (-c), or computed in a file
	// that downloads. md5 to notice a local change is fine.
	downloads := false
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		downloads = downloads || check.Downloaders[name] || name == "aria2c" || name == "scp" || name == "rsync"
	})
	report := func(c *syntax.CallExpr, algo string) {
		_, args := check.Command(c)
		if !downloads && check.SecuritynetOption(args, "a", "c", "--check") == nil {
			return
		}
		in.Add("weak-hash", c.Pos(), 1, algo+" is broken: two files can have the same digest; use sha256sum, or check a signature")
	}
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		switch name {
		case "md5sum", "md5":
			report(c, "md5")
		case "sha1sum", "sha1":
			report(c, "sha1")
		case "shasum":
			algo := check.SecuritynetOptionValue(args, "a", 'a')
			if algo == "" || algo == "1" {
				report(c, "sha1")
			}
		case "openssl":
			for _, w := range args {
				switch v, _ := check.Static(w); strings.TrimPrefix(v, "-") {
				case "md5", "md4":
					report(c, strings.TrimPrefix(v, "-"))
					return
				case "sha1":
					report(c, "sha1")
					return
				}
			}
		}
	})
}
