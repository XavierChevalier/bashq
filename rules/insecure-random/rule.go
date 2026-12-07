package insecurerandom

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "insecure-random",
		Summary:        "$RANDOM makes a password, token or file name",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetInsecureRandom)
}

// securitynetRandomName matches the variables that must be unguessable.
var securitynetRandomName = regexp.MustCompile(`(?i)(^|_)(pass(word|wd|phrase)?|secret|token|key|salt|nonce|otp|pin|session(_?id)?|cookie)$`)

// securitynetUsesRandom reports whether a word expands $RANDOM.
func securitynetUsesRandom(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ParamExp:
			found = found || (c.Param != nil && c.Param.Value == "RANDOM")
		case *syntax.ArithmExp:
			// $(( RANDOM % 10 )): a bare name.
			syntax.Walk(c.X, func(n syntax.Node) bool {
				if aw, ok := n.(*syntax.Word); ok && aw.Lit() == "RANDOM" {
					found = true
				}
				return !found
			})
		}
		return !found
	})
	return found
}

// securitynetHashers turn their input into a digest that looks random.
var securitynetHashers = map[string]bool{"md5sum": true, "sha1sum": true, "sha256sum": true, "sha512sum": true, "shasum": true, "md5": true, "base64": true, "openssl": true, "xxd": true}

// securitynetInsecureRandom reports insecure-random: $RANDOM, 15 bits from
// a generator seeded with the PID and the time, making something that must
// be unguessable.
func securitynetInsecureRandom(in *check.Inspector) {
	if !in.On("insecure-random") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil && a.Value != nil &&
			securitynetRandomName.MatchString(a.Name.Value) && securitynetUsesRandom(a.Value) {
			in.Add("insecure-random", a.Pos(), 1, fmt.Sprintf("$RANDOM makes %s: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32)", a.Name.Value))
		}
		return true
	})
	// Temporary files named with $RANDOM.
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if r, ok := n.(*syntax.Redirect); ok && r.Hdoc != nil {
			return false
		}
		if w, ok := n.(*syntax.Word); ok && securitynetUsesRandom(w) {
			p := check.Prefix(w)
			for _, dir := range check.PublicDirs {
				if strings.HasPrefix(p, dir) {
					in.Add("insecure-random", w.Pos(), 1, "$RANDOM names a temporary file another user can guess and create first: make it with mktemp")
					return false
				}
			}
		}
		return true
	})
	// $RANDOM hashed into something that looks random: echo $RANDOM | md5sum.
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		b, ok := n.(*syntax.BinaryCmd)
		if !ok || (b.Op != syntax.Pipe && b.Op != syntax.PipeAll) {
			return true
		}
		stages := check.Pipeline(b, map[*syntax.BinaryCmd]bool{})
		random := false
		for _, s := range stages {
			if c, ok := s.Cmd.(*syntax.CallExpr); ok {
				name, args := check.Command(c)
				if random && securitynetHashers[name] {
					in.Add("insecure-random", b.Pos(), 1, "hashing $RANDOM does not make it less guessable: 32768 values; read /dev/urandom (openssl rand -hex 32)")
					return false
				}
				for _, w := range args {
					random = random || securitynetUsesRandom(w)
				}
			}
		}
		return false
	})
}
