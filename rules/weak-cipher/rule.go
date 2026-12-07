package weakcipher

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "weak-cipher",
		Summary:        "openssl encrypts with a broken cipher",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetWeakCipher)
}

// securitynetBrokenCipher matches the names of broken ciphers, and of the
// ECB mode, which encrypts equal blocks the same way.
var securitynetBrokenCipher = regexp.MustCompile(`^-?(des|des3|des-.*|desx.*|rc2.*|rc4.*|bf|bf-.*|blowfish|cast.*|seed.*|idea.*|.*-ecb)$`)

// securitynetCipherOption matches the options of openssl enc that name a
// cipher, broken or not (-aes-256-cbc, -camellia-128-cbc, -chacha20).
var securitynetCipherOption = regexp.MustCompile(`^-(aes|camellia|aria|chacha20|sm4)`)

// securitynetWeakCipher reports weak-cipher: openssl with a broken cipher.
func securitynetWeakCipher(in *check.Inspector) {
	if !in.On("weak-cipher") {
		return
	}
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		if name != "openssl" {
			return
		}
		for _, w := range args {
			v, _ := check.Static(w)
			if securitynetBrokenCipher.MatchString(strings.ToLower(v)) {
				in.Add("weak-cipher", w.Pos(), 1, fmt.Sprintf("%s is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg", strings.TrimPrefix(v, "-")))
				return
			}
		}
		// openssl enc with a password and the legacy key derivation.
		if len(args) == 0 {
			return
		}
		if sub, _ := check.Static(args[0]); sub != "enc" {
			return
		}
		if check.SecuritynetHasWord(args, "-pbkdf2") || check.SecuritynetHasWord(args, "-iter") || check.SecuritynetHasWord(args, "-K") {
			return
		}
		cipher := false // enc -base64 alone only encodes
		for _, w := range args {
			v, _ := check.Static(w)
			cipher = cipher || securitynetCipherOption.MatchString(v)
		}
		if !cipher {
			return
		}
		in.Add("weak-cipher", c.Pos(), 1, "openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000")
	})
}
