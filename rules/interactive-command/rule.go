package interactivecommand

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "interactive-command",
		Summary:        "a command waits for an answer or a terminal: apt-get without -y, docker -it",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(interactiveCommand)
}

// interactiveCommandKind is how a command waits for a person.
type interactiveCommandKind int

const (
	// interactiveCommandAsks: the command asks a question and reads the
	// answer on its standard input. Input piped in or read from a file
	// answers it; /dev/null does not.
	interactiveCommandAsks interactiveCommandKind = iota + 1
	// interactiveCommandTerminal: the command needs a terminal, whatever
	// its input: an editor, docker -it.
	interactiveCommandTerminal
	// interactiveCommandPerson: docker -it runs a shell or another
	// program for a person, on purpose. It is reported only when its input
	// is redirected, where it always fails.
	interactiveCommandPerson
)

// interactiveCommandTool is a command that can wait for a person.
type interactiveCommandTool struct {
	// check reads the arguments of a call, and returns the message of the
	// finding and how the command waits, or "" when it does not.
	check func(name string, args []string) (string, interactiveCommandKind)
	// set matches a file that answers for the command some other way,
	// which bashq does not follow: apt's Assume-Yes in apt.conf.
	set *regexp.Regexp
}

var (
	interactiveCommandApt       = interactiveCommandTool{interactiveCommandAptCheck, regexp.MustCompile(`(?i)assume-yes|apt_config`)}
	interactiveCommandDnf       = interactiveCommandTool{interactiveCommandDnfCheck, regexp.MustCompile(`(?i)assumeyes`)}
	interactiveCommandTerraform = interactiveCommandTool{interactiveCommandTerraformCheck, regexp.MustCompile(`TF_CLI_ARGS`)}
	interactiveCommandTools     = map[string]interactiveCommandTool{
		"apt-get": interactiveCommandApt, "apt": interactiveCommandApt,
		"yum": interactiveCommandDnf, "dnf": interactiveCommandDnf, "dnf5": interactiveCommandDnf, "microdnf": interactiveCommandDnf,
		"zypper":    {check: interactiveCommandZypperCheck},
		"pacman":    {check: interactiveCommandPacmanCheck},
		"terraform": interactiveCommandTerraform, "tofu": interactiveCommandTerraform,
		"git":    {interactiveCommandGitCheck, regexp.MustCompile(`\b(GIT_EDITOR|GIT_SEQUENCE_EDITOR|EDITOR|VISUAL)\b|(core|sequence)\.editor`)},
		"docker": {check: interactiveCommandDockerCheck},
	}
)

// interactiveCommandFinding is a command that waits, kept until the whole
// file is read: certain when its input is redirected, where it fails even
// in a script meant for a terminal.
type interactiveCommandFinding struct {
	pos     syntax.Pos
	msg     string
	certain bool
}

// interactiveCommand reports the commands that wait for an answer or need
// a terminal: in CI, cron, a Dockerfile or over ssh nobody answers, and
// the script hangs or fails.
func interactiveCommand(in *check.Inspector) {
	if !in.On("interactive-command") {
		return
	}
	defined := map[string]bool{} // functions and bashx mocks: not the real command
	for _, fn := range check.FuncDecls(in.Tree) {
		defined[fn.Name.Value] = true
	}
	fed := map[string]bool{} // functions called with input piped in or read from a file
	interactiveCommandWalk(in.Tree, func(c *syntax.CallExpr, stack []syntax.Node) {
		name, args := check.Command(c)
		switch name {
		case "mock", "test::mock", "test::mock_command":
			if len(args) > 0 {
				if v, ok := check.Static(args[0]); ok {
					defined[v] = true
				}
			}
		}
		if answered, _ := interactiveCommandStdin(stack, nil); answered && defined[name] {
			fed[name] = true
		}
	})
	values := check.ReliabilityOptionValues(in.Tree)
	aware := interactiveCommandAware(in.Tree)
	var found []interactiveCommandFinding
	interactiveCommandWalk(in.Tree, func(c *syntax.CallExpr, stack []syntax.Node) {
		name, args := check.Command(c)
		if name == "" && len(c.Args) > 1 && interactiveCommandSudo(c.Args[0]) {
			name, args = check.Command(&syntax.CallExpr{Args: c.Args[1:]}) // $SUDO apt-get install
		}
		answered, redirected := interactiveCommandStdin(stack, fed)
		if name == "read" && !redirected && interactiveCommandReadsStdin(args) {
			aware = true // the script asks a person itself
		}
		tool, ok := interactiveCommandTools[name]
		if !ok || defined[name] || (tool.set != nil && tool.set.Match(in.Src)) {
			return
		}
		words, ok := interactiveCommandArgs(args, values)
		if !ok {
			return
		}
		msg, kind := tool.check(name, words)
		if msg == "" || (kind == interactiveCommandAsks && answered) {
			return
		}
		if !redirected && (kind == interactiveCommandPerson || interactiveCommandGuarded(stack)) {
			return
		}
		found = append(found, interactiveCommandFinding{c.Pos(), msg, redirected})
	})
	for _, f := range found {
		if f.certain || !aware {
			in.Add("interactive-command", f.pos, 1, f.msg)
		}
	}
}

// interactiveCommandSudo reports whether a word only expands a variable
// named SUDO, which holds sudo or nothing.
func interactiveCommandSudo(w *syntax.Word) bool {
	parts := w.Parts
	if len(parts) == 1 {
		if dq, ok := parts[0].(*syntax.DblQuoted); ok {
			parts = dq.Parts
		}
	}
	if len(parts) != 1 {
		return false
	}
	p, ok := parts[0].(*syntax.ParamExp)
	return ok && p.Param != nil && strings.EqualFold(p.Param.Value, "sudo")
}

// interactiveCommandWalk calls visit on every command of a tree, with the
// nodes that hold it, from the file down.
func interactiveCommandWalk(tree *syntax.File, visit func(c *syntax.CallExpr, stack []syntax.Node)) {
	var stack []syntax.Node
	syntax.Walk(tree, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if c, ok := n.(*syntax.CallExpr); ok {
			visit(c, stack)
		}
		stack = append(stack, n)
		return true
	})
}

// interactiveCommandStdin reads where the standard input of a command
// comes from, in the nodes that hold it: redirected when it is not the
// terminal of the script; answered when a pipe, a file or a heredoc feeds
// it, which may answer its questions (/dev/null does not). A function
// called with input piped in (fed) feeds its commands.
func interactiveCommandStdin(stack []syntax.Node, fed map[string]bool) (answered, redirected bool) {
	for i, n := range stack {
		switch n := n.(type) {
		case *syntax.Stmt:
			for _, r := range n.Redirs {
				if r.N != nil && r.N.Value != "0" {
					continue
				}
				switch r.Op {
				case syntax.RdrIn, syntax.RdrInOut, syntax.DplIn, syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc:
					v, _ := check.Static(r.Word)
					closed := (r.Op == syntax.RdrIn && v == "/dev/null") || (r.Op == syntax.DplIn && v == "-")
					answered, redirected = answered || !closed, true
				}
			}
		case *syntax.BinaryCmd:
			if (n.Op == syntax.Pipe || n.Op == syntax.PipeAll) && i+1 < len(stack) && stack[i+1] == n.Y {
				answered, redirected = true, true
			}
		case *syntax.FuncDecl:
			if fed[n.Name.Value] {
				answered, redirected = true, true
			}
		}
	}
	return answered, redirected
}

// interactiveCommandGuardName matches the variables a script tests to
// know whether a person is there: CI, INTERACTIVE, ASSUME_YES.
var interactiveCommandGuardName = regexp.MustCompile(`(?i)^ci$|tty|interactive|unattended|batch|yes|confirm|prompt|approve`)

// interactiveCommandGuarded reports whether a command runs only after a
// test for a terminal or for CI: if [ -t 0 ], [[ -z ${CI:-} ]] && ….
func interactiveCommandGuarded(stack []syntax.Node) bool {
	for i, n := range stack {
		var child syntax.Node
		if i+1 < len(stack) {
			child = stack[i+1]
		}
		var cond []syntax.Node
		switch n := n.(type) {
		case *syntax.IfClause:
			inCond := false
			for _, s := range n.Cond {
				inCond = inCond || child == syntax.Node(s)
				cond = append(cond, s)
			}
			if inCond {
				cond = nil // the command is the test itself
			}
		case *syntax.BinaryCmd:
			if (n.Op == syntax.AndStmt || n.Op == syntax.OrStmt) && child == syntax.Node(n.Y) {
				cond = []syntax.Node{n.X}
			}
		case *syntax.CaseClause:
			cond = []syntax.Node{n.Word}
		}
		for _, c := range cond {
			if interactiveCommandTerminalTest(c) {
				return true
			}
		}
	}
	return false
}

// interactiveCommandTerminalTest reports whether a condition tests for a
// terminal (-t, tty) or reads a variable like CI.
func interactiveCommandTerminalTest(cond syntax.Node) bool {
	found := false
	syntax.Walk(cond, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.UnaryTest:
			found = found || x.Op == syntax.TsFdTerm
		case *syntax.CallExpr:
			name, args := check.Command(x)
			found = found || name == "tty" || ((name == "[" || name == "test") && interactiveCommandHasWord(args, "-t"))
		case *syntax.ParamExp:
			found = found || (x.Param != nil && interactiveCommandGuardName.MatchString(x.Param.Value))
		}
		return !found
	})
	return found
}

// interactiveCommandAware reports whether a script deals with a person
// itself: it tests whether its input is a terminal ([ -t 0 ], tty) or
// offers a select menu.
func interactiveCommandAware(tree *syntax.File) bool {
	aware := false
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.UnaryTest:
			if w, ok := x.X.(*syntax.Word); ok && x.Op == syntax.TsFdTerm {
				v, _ := check.Static(w)
				aware = aware || v == "0"
			}
		case *syntax.CallExpr:
			name, args := check.Command(x)
			aware = aware || name == "tty"
			if name == "[" || name == "test" {
				for i := 0; i+1 < len(args); i++ {
					a, _ := check.Static(args[i])
					b, _ := check.Static(args[i+1])
					aware = aware || (a == "-t" && b == "0")
				}
			}
		case *syntax.ForClause:
			aware = aware || x.Select
		}
		return !aware
	})
	return aware
}

// interactiveCommandReadsStdin reports whether a read reads the standard
// input, not the descriptor of read -u.
func interactiveCommandReadsStdin(args []*syntax.Word) bool {
	words, ok := interactiveCommandArgs(args, nil)
	if !ok {
		return true
	}
	opts, _, _ := interactiveCommandParse(words, "adinNptu", nil, false)
	return !interactiveCommandHas(opts, "-u")
}

func interactiveCommandHasWord(args []*syntax.Word, word string) bool {
	for _, w := range args {
		if v, _ := check.Static(w); v == word {
			return true
		}
	}
	return false
}

// interactiveCommandOptionName matches the variables that may hold
// options: opts, APT_FLAGS, extra_args, ASSUME_YES.
var interactiveCommandOptionName = regexp.MustCompile(`(?i)opt|flag|^args?$|_args?$|^args?_|param|extra|yes|assume|confirm|approve`)

// interactiveCommandArgs returns the arguments of a call as text, with
// the variables the file assigns replaced by their words. A variable that
// holds one word ("$pkg", $1) gives "$pkg"; a word made of text and
// expansions gives its text up to the first expansion, then "$"
// (-m"$msg" gives -m$). ok is false when an argument may hold options
// bashq cannot see: "$@", "${opts[@]}", $APT_OPTS, $(…).
func interactiveCommandArgs(args []*syntax.Word, values map[string][]*syntax.Word) ([]string, bool) {
	var out []string
	for _, w := range check.ReliabilityExpand(args, values) {
		if v, ok := check.Static(w); ok {
			out = append(out, v)
			continue
		}
		parts := w.Parts
		quoted := false
		if len(parts) == 1 {
			if dq, ok := parts[0].(*syntax.DblQuoted); ok {
				parts, quoted = dq.Parts, true
			}
		}
		if len(parts) != 1 {
			out = append(out, check.Prefix(w)+"$")
			continue
		}
		switch p := parts[0].(type) {
		case *syntax.ParamExp:
			if !interactiveCommandOneWord(p) {
				return nil, false
			}
			out = append(out, "$"+p.Param.Value)
		case *syntax.CmdSubst:
			if !quoted {
				return nil, false
			}
			out = append(out, "$")
		default:
			out = append(out, check.Prefix(w)+"$")
		}
	}
	return out, true
}

// interactiveCommandOneWord reports whether a parameter expansion gives a
// single word that is not an option: $pkg, ${1}, but not $@, ${opts[@]},
// $APT_OPTS or ${yes:+-y}.
func interactiveCommandOneWord(p *syntax.ParamExp) bool {
	if p.Param == nil || p.Excl || p.Names != 0 || p.Param.Value == "@" || p.Param.Value == "*" {
		return false
	}
	if w, ok := p.Index.(*syntax.Word); ok {
		if v, _ := check.Static(w); v == "@" || v == "*" {
			return false
		}
	}
	if p.Exp != nil && p.Exp.Word != nil && strings.HasPrefix(check.Prefix(p.Exp.Word), "-") {
		return false
	}
	return !interactiveCommandOptionName.MatchString(p.Param.Value)
}

// interactiveCommandOpt is an option of a command line: -y for a letter,
// --yes for a long option, with its value.
type interactiveCommandOpt struct{ name, value string }

// interactiveCommandParse reads a command line the way most commands do:
// --name or --name=value, -abc for -a -b -c, -q=2. The letters of
// shortValues take a value, glued (-ovalue) or in the next argument; a
// letter followed by ? takes it glued only (-S, -Skey). The names of
// longValues take the next argument when they have no =value. -- ends the
// options. With subcommand, the reading stops at the first operand, which
// is returned with the arguments after it as rest.
func interactiveCommandParse(args []string, shortValues string, longValues map[string]bool, subcommand bool) (opts []interactiveCommandOpt, operands, rest []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			tail := args[i+1:]
			if subcommand && len(tail) > 0 {
				return opts, tail[:1], tail[1:]
			}
			return opts, append(operands, tail...), nil
		case strings.HasPrefix(a, "--"):
			name, value, glued := strings.Cut(a[2:], "=")
			if !glued && longValues[name] && i+1 < len(args) {
				i++
				value = args[i]
			}
			opts = append(opts, interactiveCommandOpt{"--" + name, value})
		case len(a) > 1 && a[0] == '-':
			for j := 1; j < len(a); j++ {
				opt := interactiveCommandOpt{name: "-" + a[j:j+1]}
				k := strings.IndexByte(shortValues, a[j])
				takes := k >= 0 && a[j] != '?'
				switch {
				case j+1 < len(a) && a[j+1] == '=':
					opt.value, j = a[j+2:], len(a)
				case takes && j+1 < len(a):
					opt.value, j = a[j+1:], len(a)
				case takes && !strings.HasPrefix(shortValues[k+1:], "?") && i+1 < len(args):
					i++
					opt.value = args[i]
				}
				opts = append(opts, opt)
			}
		case subcommand:
			return opts, []string{a}, args[i+1:]
		default:
			operands = append(operands, a)
		}
	}
	return opts, operands, nil
}

// interactiveCommandHas reports whether options hold one of names.
func interactiveCommandHas(opts []interactiveCommandOpt, names ...string) bool {
	for _, o := range opts {
		for _, n := range names {
			if o.name == n {
				return true
			}
		}
	}
	return false
}

const interactiveCommandHangs = "with no terminal the script hangs or fails"

var (
	interactiveCommandAptAsks   = check.SecurityhostSet("install remove purge upgrade dist-upgrade full-upgrade autoremove autopurge build-dep satisfy reinstall")
	interactiveCommandAptValues = check.SecurityhostSet("option config-file target-release default-release host-architecture build-profiles")
)

// interactiveCommandAptCheck: apt-get install asks "Do you want to
// continue?" unless -y, or -qq, which implies it. With no answer on its
// input it aborts; DEBIAN_FRONTEND=noninteractive is for debconf, and does
// not answer it.
func interactiveCommandAptCheck(name string, args []string) (string, interactiveCommandKind) {
	opts, operands, _ := interactiveCommandParse(args, "octaP", interactiveCommandAptValues, false)
	if len(operands) == 0 || !interactiveCommandAptAsks[operands[0]] ||
		interactiveCommandHas(opts, "-y", "--yes", "--assume-yes", "--assume-no", "--trivial-only",
			"-s", "--simulate", "--just-print", "--dry-run", "--recon", "--no-act", "--print-uris") {
		return "", 0
	}
	quiet := 0
	for _, o := range opts {
		switch o.name {
		case "-q", "--quiet":
			if n, err := strconv.Atoi(o.value); err == nil {
				quiet = n
			} else {
				quiet++
			}
		case "-o", "--option":
			if k, v, _ := strings.Cut(o.value, "="); strings.EqualFold(k, "quiet") {
				quiet, _ = strconv.Atoi(v)
			}
		}
	}
	if quiet >= 2 {
		return "", 0
	}
	return fmt.Sprintf("%s %s asks for confirmation: %s; add -y", name, operands[0], interactiveCommandHangs), interactiveCommandAsks
}

var (
	interactiveCommandDnfAsks = check.SecurityhostSet("install localinstall groupinstall reinstall remove erase autoremove groupremove " +
		"update upgrade update-minimal upgrade-minimal downgrade distro-sync swap")
	interactiveCommandDnfValues = check.SecurityhostSet("setopt enablerepo disablerepo releasever installroot repo repoid exclude forcearch " +
		"color destdir downloaddir comment config debuglevel errorlevel rpmverbosity repofrompath disableplugin enableplugin")
)

// interactiveCommandDnfCheck: yum, dnf and microdnf (from 3.8) ask "Is
// this ok [y/N]" unless -y.
func interactiveCommandDnfCheck(name string, args []string) (string, interactiveCommandKind) {
	opts, operands, _ := interactiveCommandParse(args, "cdeRx", interactiveCommandDnfValues, false)
	if len(operands) == 0 || !interactiveCommandDnfAsks[operands[0]] || interactiveCommandHas(opts, "-y", "--assumeyes", "--assumeno") {
		return "", 0
	}
	return fmt.Sprintf("%s %s asks for confirmation: %s; add -y", name, operands[0], interactiveCommandHangs), interactiveCommandAsks
}

var (
	interactiveCommandZypperAsks   = check.SecurityhostSet("install in remove rm update up dist-upgrade dup patch source-install si install-new-recommends inr")
	interactiveCommandZypperGlobal = check.SecurityhostSet("config root reposd-dir cache-dir raw-cache-dir solv-cache-dir pkg-cache-dir userdata plus-repo plus-content table-style")
)

// interactiveCommandZypperCheck: zypper install asks "Continue?" unless
// --non-interactive (-n) comes before the subcommand, or -y after it.
func interactiveCommandZypperCheck(name string, args []string) (string, interactiveCommandKind) {
	global, sub, rest := interactiveCommandParse(args, "cRDCps", interactiveCommandZypperGlobal, true)
	if len(sub) == 0 || !interactiveCommandZypperAsks[sub[0]] || interactiveCommandHas(global, "-n", "--non-interactive") {
		return "", 0
	}
	opts, _, _ := interactiveCommandParse(rest, "tr", check.SecurityhostSet("type repo from download"), false)
	if interactiveCommandHas(opts, "-y", "--no-confirm", "--non-interactive", "-D", "--dry-run") {
		return "", 0
	}
	return fmt.Sprintf("%s %s asks for confirmation: %s; add --non-interactive before %s", name, sub[0], interactiveCommandHangs, sub[0]), interactiveCommandAsks
}

var interactiveCommandPacmanValues = check.SecurityhostSet("root dbpath cachedir config arch gpgdir hookdir logfile assume-installed " +
	"ignore ignoregroup overwrite print-format sysroot color")

// interactiveCommandPacmanCheck: pacman -S, -R and -U ask "Proceed with
// installation? [Y/n]" unless --noconfirm. -S without a package, -u or -c
// only refreshes the databases, and -Ss, -Si, -Sl, -Sg only read them.
func interactiveCommandPacmanCheck(name string, args []string) (string, interactiveCommandKind) {
	opts, operands, _ := interactiveCommandParse(args, "rb", interactiveCommandPacmanValues, false)
	op := ""
	for _, o := range opts {
		switch o.name {
		case "-S", "--sync", "-R", "--remove", "-U", "--upgrade", "-D", "--database", "-Q", "--query",
			"-T", "--deptest", "-F", "--files", "-V", "--version":
			op = o.name
		}
		if op != "" {
			break
		}
	}
	if interactiveCommandHas(opts, "--noconfirm", "-p", "--print", "--print-format") {
		return "", 0
	}
	asks := false
	switch op {
	case "-S", "--sync":
		asks = (len(operands) > 0 || interactiveCommandHas(opts, "-u", "--sysupgrade", "-c", "--clean")) &&
			!interactiveCommandHas(opts, "-s", "--search", "-i", "--info", "-l", "--list", "-g", "--groups")
	case "-R", "--remove", "-U", "--upgrade":
		asks = len(operands) > 0
	}
	if !asks {
		return "", 0
	}
	written := op // the operation as the script writes it: -Syu
	for _, a := range args {
		if len(op) == 2 && len(a) > 1 && a[0] == '-' && a[1] != '-' && strings.Contains(a, op[1:]) {
			written = a
			break
		}
	}
	return fmt.Sprintf("%s %s asks for confirmation: %s; add --noconfirm", name, written, interactiveCommandHangs), interactiveCommandAsks
}

var interactiveCommandTerraformValues = check.SecurityhostSet("var var-file target replace exclude parallelism state state-out backup lock-timeout")

// interactiveCommandTerraformCheck: terraform apply and destroy ask for
// "yes" unless -auto-approve; applying a saved plan does not ask.
func interactiveCommandTerraformCheck(name string, args []string) (string, interactiveCommandKind) {
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") { // -chdir=dir
		i++
	}
	if i == len(args) || (args[i] != "apply" && args[i] != "destroy") {
		return "", 0
	}
	sub := args[i]
	for j := i + 1; j < len(args); j++ {
		if !strings.HasPrefix(args[j], "-") {
			return "", 0 // a saved plan, applied without asking
		}
		key, value, glued := strings.Cut(strings.TrimLeft(args[j], "-"), "=")
		approve, err := strconv.ParseBool(value)
		switch {
		case key == "auto-approve" && (!glued || err != nil || approve), key == "force" && sub == "destroy":
			return "", 0
		case key == "json":
			return "", 0 // fails at once rather than asking
		case interactiveCommandTerraformValues[key] && !glued:
			j++
		}
	}
	fix := "add -auto-approve"
	if sub == "apply" {
		fix += ", or apply a saved plan"
	}
	return fmt.Sprintf("%s %s asks for approval: %s; %s", name, sub, interactiveCommandHangs, fix), interactiveCommandAsks
}

// interactiveCommandGitCheck: git commit and git tag -a open an editor for
// the message, git rebase -i for the todo list. Without a terminal, git
// stops ("Terminal is dumb, but EDITOR unset") or the editor fails or
// waits. git merge opens none without a terminal, and is not reported.
func interactiveCommandGitCheck(name string, args []string) (string, interactiveCommandKind) {
	_, sub, rest := interactiveCommandParse(args, "Cc", check.SecurityhostSet("git-dir work-tree namespace config-env super-prefix attr-source"), true)
	if len(sub) == 0 {
		return "", 0
	}
	var what, fix string
	switch sub[0] {
	case "commit":
		what, fix = interactiveCommandGitCommit(rest)
	case "tag":
		what, fix = interactiveCommandGitTag(rest)
	case "rebase":
		opts, _, _ := interactiveCommandParse(rest, "sXxCS?", check.SecurityhostSet("strategy strategy-option exec onto empty whitespace"), false)
		for _, o := range opts {
			if o.name == "-i" || o.name == "--interactive" {
				return fmt.Sprintf("%s rebase %s opens an editor for the todo list: %s; set GIT_SEQUENCE_EDITOR=: to keep the list as it is",
					name, o.name, interactiveCommandHangs), interactiveCommandTerminal
			}
		}
	}
	if what == "" {
		return "", 0
	}
	return fmt.Sprintf("%s %s opens an editor for the message: %s; %s", name, what, interactiveCommandHangs, fix), interactiveCommandTerminal
}

// interactiveCommandGitCommit returns how a git commit that opens an
// editor is written, and the fix; "" when it opens none: -m, -F, -C,
// --fixup, --no-edit.
func interactiveCommandGitCommit(args []string) (what, fix string) {
	opts, _, _ := interactiveCommandParse(args, "mFCctS?u?",
		check.SecurityhostSet("message file reuse-message reedit-message fixup squash author date cleanup trailer pathspec-from-file template"), false)
	message, editor, amend, edit := false, false, false, ""
	for _, o := range opts {
		switch o.name {
		case "-m", "--message", "-F", "--file", "-C", "--reuse-message":
			message = true
		case "-c", "--reedit-message":
			editor = true
		case "--fixup":
			reword := strings.HasPrefix(o.value, "amend:") || strings.HasPrefix(o.value, "reword:")
			editor, message = editor || reword, message || !reword
		case "--amend":
			amend = true
		case "-e", "--edit":
			edit = o.name
		case "--no-edit":
			edit = "--no-edit"
		case "--dry-run":
			return "", ""
		}
	}
	switch {
	case edit == "--no-edit" || (edit == "" && message && !editor):
		return "", ""
	case edit != "":
		return "commit " + edit, "drop " + edit
	case amend:
		return "commit --amend", "add --no-edit to keep the message, or -m"
	}
	return "commit", "add -m or -F"
}

// interactiveCommandGitTag returns how a git tag that opens an editor is
// written, and the fix: an annotated or signed tag without -m or -F.
func interactiveCommandGitTag(args []string) (what, fix string) {
	opts, _, _ := interactiveCommandParse(args, "mFun?",
		check.SecurityhostSet("message file local-user cleanup sort format contains no-contains merged no-merged points-at column trailer"), false)
	annotated, message, edit := "", false, ""
	for _, o := range opts {
		switch o.name {
		case "-a", "--annotate", "-s", "--sign", "-u", "--local-user":
			if annotated == "" {
				annotated = o.name
			}
		case "-m", "--message", "-F", "--file":
			message = true
		case "-e", "--edit":
			edit = o.name
		case "--no-edit":
			edit = ""
		case "-d", "--delete", "-l", "--list", "-v", "--verify", "-n", "--contains", "--no-contains",
			"--merged", "--no-merged", "--points-at", "--sort", "--format", "--column":
			return "", "" // lists, deletes or verifies tags
		}
	}
	switch {
	case edit != "":
		return "tag " + edit, "drop " + edit
	case annotated != "" && !message:
		return "tag " + annotated, "add -m or -F"
	}
	return "", ""
}

var (
	interactiveCommandDockerValues = check.SecurityhostSet("add-host annotation attach blkio-weight blkio-weight-device cap-add cap-drop " +
		"cgroup-parent cgroupns cidfile cpu-count cpu-percent cpu-period cpu-quota cpu-rt-period cpu-rt-runtime cpu-shares cpus " +
		"cpuset-cpus cpuset-mems detach-keys device device-cgroup-rule device-read-bps device-read-iops device-write-bps " +
		"device-write-iops dns dns-option dns-opt dns-search domainname entrypoint env env-file expose gpus group-add health-cmd " +
		"health-interval health-retries health-start-interval health-start-period health-timeout hostname io-maxbandwidth " +
		"io-maxiops ip ip6 ipc isolation kernel-memory label label-file link link-local-ip log-driver log-opt mac-address memory " +
		"memory-reservation memory-swap memory-swappiness mount name net net-alias network network-alias oom-score-adj pid " +
		"pids-limit platform publish pull restart runtime security-opt shm-size stop-signal stop-timeout storage-opt sysctl " +
		"tmpfs ulimit umask user userns uts volume volume-driver volumes-from workdir")
	interactiveCommandDockerBools = check.SecurityhostSet("detach disable-content-trust help init interactive no-healthcheck " +
		"oom-kill-disable privileged publish-all quiet read-only rm sig-proxy tty use-api-socket")
)

// interactiveCommandDockerCheck: docker run and docker exec with -i and
// -t, not detached, refuse to start when their input is not a terminal
// ("the input device is not a TTY"). -t alone, -i alone and -d start.
func interactiveCommandDockerCheck(name string, args []string) (string, interactiveCommandKind) {
	_, sub, rest := interactiveCommandParse(args, "cHl", check.SecurityhostSet("config context host log-level tlscacert tlscert tlskey"), true)
	if len(sub) == 1 && sub[0] == "container" && len(rest) > 0 {
		sub, rest = append(sub, rest[0]), rest[1:]
	}
	if len(sub) == 0 || (sub[len(sub)-1] != "run" && sub[len(sub)-1] != "exec") {
		return "", 0
	}
	opts, target, cmd := interactiveCommandParse(rest, "acehlmpuvw", interactiveCommandDockerValues, true)
	if len(target) == 0 {
		return "", 0
	}
	stdin, tty := false, false
	for _, o := range opts {
		on := o.value == "" || o.value == "true" || o.value == "1"
		switch {
		case o.name == "-i" || o.name == "--interactive":
			stdin = on
		case o.name == "-a" || o.name == "--attach":
			stdin = stdin || strings.EqualFold(o.value, "stdin")
		case o.name == "-t" || o.name == "--tty":
			tty = on
		case o.name == "-d" || o.name == "--detach":
			if on {
				return "", 0
			}
		case len(o.name) == 2 && !strings.Contains("acehlmpuvwPq", o.name[1:]),
			strings.HasPrefix(o.name, "--") && o.value == "" && !interactiveCommandDockerBools[o.name[2:]]:
			return "", 0 // an option bashq does not know: the image may be elsewhere
		}
	}
	if !stdin || !tty {
		return "", 0
	}
	msg := fmt.Sprintf("%s %s -it needs a terminal: with no terminal, or with input from a pipe, it fails at once; drop -t", name, strings.Join(sub, " "))
	if len(cmd) == 0 || strings.HasPrefix(cmd[0], "$") || strings.HasPrefix(cmd[0], "-") || interactiveCommandForPerson(cmd) {
		return msg, interactiveCommandPerson
	}
	return msg, interactiveCommandTerminal
}

// interactiveCommandProgram is a program a person runs in a container
// with docker -it: a shell, a REPL, a database client, an editor, with
// the options that make it run something and exit instead: sh -c, psql
// -c, python x.py.
type interactiveCommandProgram struct {
	short  string   // letters that run something: sh -c, mysql -e
	long   []string // long options that do: psql --command
	script bool     // an operand is a script it runs: bash x.sh
	group  bool     // the letters count anywhere in a group: bash -lc
}

var interactiveCommandPrograms = map[string]interactiveCommandProgram{}

// interactiveCommandConsoles are the arguments that start a console:
// rails console, php artisan tinker, python manage.py shell.
var interactiveCommandConsoles = check.SecurityhostSet("console shell tinker repl dbconsole dbshell")

func init() {
	add := func(names string, p interactiveCommandProgram) {
		for _, n := range strings.Fields(names) {
			interactiveCommandPrograms[n] = p
		}
	}
	add("sh bash zsh ash dash ksh mksh fish", interactiveCommandProgram{short: "c", script: true, group: true})
	add("python python2 python3", interactiveCommandProgram{short: "cm", script: true})
	add("node", interactiveCommandProgram{short: "ep", long: []string{"--eval", "--print"}, script: true})
	add("ruby perl", interactiveCommandProgram{short: "e", script: true})
	add("php", interactiveCommandProgram{short: "rf", script: true})
	add("psql", interactiveCommandProgram{short: "cfl", long: []string{"--command", "--file", "--list"}})
	add("mysql mariadb", interactiveCommandProgram{short: "e", long: []string{"--execute"}})
	add("mongosh mongo", interactiveCommandProgram{short: "f", long: []string{"--eval", "--file"}})
	add("irb redis-cli valkey-cli sqlite3 vi vim nvim nano emacs less top htop tmux screen", interactiveCommandProgram{})
}

// interactiveCommandForPerson reports whether docker -it runs a command
// for a person: a shell, a REPL, a client or an editor without the option
// that makes it run something and exit, or a console.
func interactiveCommandForPerson(cmd []string) bool {
	for i, a := range cmd {
		if interactiveCommandConsoles[a] || (a == "c" && i > 0 && path.Base(cmd[i-1]) == "rails") {
			return true
		}
	}
	p, ok := interactiveCommandPrograms[path.Base(cmd[0])]
	if !ok {
		return false
	}
	for _, a := range cmd[1:] {
		switch {
		case strings.HasPrefix(a, "--"):
			for _, l := range p.long {
				if a == l || strings.HasPrefix(a, l+"=") {
					return false
				}
			}
		case len(a) > 1 && a[0] == '-':
			letters := a[1:2]
			if p.group {
				letters = a[1:]
				if k := strings.IndexAny(letters, "oO"); k >= 0 {
					letters = letters[:k] // -o takes a value
				}
			}
			if strings.ContainsAny(letters, p.short) {
				return false
			}
		case p.script:
			return false
		}
	}
	return true
}
