package remotecode

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "remote-code",
		Summary:        "code downloaded and run at once: curl | bash",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(remoteCode)
}

// remoteCodeInterpreters read a program on their standard input when given
// no file.
var remoteCodeInterpreters = map[string]bool{"python": true, "python3": true, "perl": true, "ruby": true, "node": true, "php": true}

// remoteCode reports code downloaded and run in one go, never read nor
// checked: curl … | bash, wget -O- … | sudo sh, bash <(curl …),
// source <(curl …), eval "$(curl …)", sh -c "$(wget -O- …)".
func remoteCode(in *check.Inspector) {
	if !in.On("remote-code") {
		return
	}
	inPipe := map[*syntax.BinaryCmd]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.BinaryCmd:
			if (c.Op != syntax.Pipe && c.Op != syntax.PipeAll) || inPipe[c] {
				return true
			}
			stages := check.Pipeline(c, inPipe)
			last := stages[len(stages)-1]
			if !runsStdin(last) {
				return true
			}
			for _, s := range stages[:len(stages)-1] {
				if check.Downloads(s) {
					in.Add("remote-code", c.Pos(), 1, "downloaded code runs unread: download it to a file, check its checksum or signature, then run it")
					break
				}
			}
		case *syntax.Stmt:
			call, ok := c.Cmd.(*syntax.CallExpr)
			if !ok {
				return true
			}
			name, args := check.Command(call)
			if !check.Shells[name] && !remoteCodeInterpreters[name] && name != "source" && name != "." && name != "eval" {
				return true
			}
			words := args
			for _, r := range c.Redirs {
				if r.Op == syntax.RdrIn {
					words = append(words, r.Word)
				}
			}
			for _, w := range words {
				if fetchesInSubst(w) {
					in.Add("remote-code", c.Pos(), 1, "downloaded code runs unread: download it to a file, check its checksum or signature, then run it")
					break
				}
			}
		}
		return true
	})
}

// runsStdin reports whether a command runs the code it reads on its
// standard input: a shell without -c, an interpreter without a file.
func runsStdin(s *syntax.Stmt) bool {
	call, ok := s.Cmd.(*syntax.CallExpr)
	if !ok {
		return false
	}
	name, args := check.Command(call)
	switch {
	case check.Shells[name]:
		return check.DashC(args) == nil
	case remoteCodeInterpreters[name]:
		for _, w := range args {
			if v, _ := check.Static(w); v != "-" {
				return false
			}
		}
		return true
	}
	return false
}

// fetchesInSubst reports whether a word holds a $( … ) or <( … ) that
// downloads.
func fetchesInSubst(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		var stmts []*syntax.Stmt
		switch c := n.(type) {
		case *syntax.CmdSubst:
			stmts = c.Stmts
		case *syntax.ProcSubst:
			stmts = c.Stmts
		default:
			return !found
		}
		for _, s := range stmts {
			syntax.Walk(s, func(n syntax.Node) bool {
				if st, ok := n.(*syntax.Stmt); ok && check.Downloads(st) {
					found = true
				}
				return !found
			})
		}
		return false
	})
	return found
}
