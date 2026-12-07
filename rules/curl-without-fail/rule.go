package curlwithoutfail

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "curl-without-fail",
		Summary:        "curl without --fail: an HTTP error passes",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicCurlWithoutFail)
}

// logicCurlValueOptions are curl's short options followed by a value.
const logicCurlValueOptions = "AbcCdDeEHKmoOQrTuUwXxyYzP"

// logicCurlWithoutFail reports curl without --fail when its output is
// used: piped, captured by $( … ), or written with -o, -O or a redirection.
// Without --fail, an HTTP error (404, 500) still exits 0 and its error page
// is the output: the script carries on with it. Not reported: curl whose
// status is checked by hand with -w '%{http_code}', and curl printing to
// the terminal.
func logicCurlWithoutFail(in *check.Inspector) {
	if !in.On("curl-without-fail") {
		return
	}
	replaced := check.ReplacedCommands(in.Tree)
	used := map[*syntax.CallExpr]bool{}
	markAll := func(node syntax.Node) {
		syntax.Walk(node, func(n syntax.Node) bool {
			if c, ok := n.(*syntax.CallExpr); ok {
				used[c] = true
			}
			return true
		})
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CmdSubst:
			for _, s := range c.Stmts {
				markAll(s)
			}
		case *syntax.BinaryCmd:
			if c.Op == syntax.Pipe || c.Op == syntax.PipeAll {
				markAll(c.X)
			}
		case *syntax.Stmt:
			if call, ok := c.Cmd.(*syntax.CallExpr); ok && check.LogicRedirectsStdout(c) {
				used[call] = true
			}
		}
		return true
	})
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := check.Command(c)
		if name != "curl" || replaced["curl"] {
			return true
		}
		fail, output, statusChecked := logicCurlOptions(args)
		if !fail && !statusChecked && (used[c] || output) {
			in.Add("curl-without-fail", c.Pos(), 1, "curl exits 0 on an HTTP error and its error page becomes the output: add --fail (-f)")
		}
		return true
	})
}

// logicCurlOptions reads the options of a curl call: --fail, an output
// file, and a -w that prints the HTTP status.
func logicCurlOptions(args []*syntax.Word) (fail, output, statusChecked bool) {
	for i := 0; i < len(args); i++ {
		v, _ := check.Static(args[i])
		switch {
		case v == "--fail" || v == "--fail-with-body":
			// --fail-early is not one: it only stops a run of several
			// transfers at the first that fails, and without --fail an
			// HTTP error is not a failed transfer.
			fail = true
		case v == "--output" || v == "--remote-name" || v == "--remote-name-all" || strings.HasPrefix(v, "--output="):
			output = true
		case v == "--write-out" || strings.HasPrefix(v, "--write-out="):
			if i+1 < len(args) && strings.Contains(check.Prefix(args[i+1])+v, "http_code") {
				statusChecked = true
			}
		case strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "--"):
			for j := 1; j < len(v); j++ {
				letter := v[j]
				switch letter {
				case 'f':
					fail = true
				case 'o', 'O':
					output = true
				}
				if strings.IndexByte(logicCurlValueOptions, letter) >= 0 {
					value := v[j+1:]
					if value == "" && i+1 < len(args) {
						value = check.Prefix(args[i+1])
						i++
					}
					if letter == 'w' && strings.Contains(value, "http_code") {
						statusChecked = true
					}
					break
				}
			}
		}
	}
	return fail, output, statusChecked
}
