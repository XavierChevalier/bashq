package optionnotrestored

import (
	"math"
	"path"
	"strings"
	"unicode"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "option-not-restored",
		Summary:        "a function changes set or shopt options for its callers",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(optionNotRestoredCheck)
}

// optionNotRestoredOption is a shell option the rule watches: reported
// when a function turns it to on, and left alone the other way.
type optionNotRestoredOption struct {
	on    bool // turned on changes later code; false: turned off, it no longer keeps the script safe
	shopt bool // a shopt option, which local - does not restore
}

// optionNotRestoredWatched are the options a function must not leave
// changed. The strict mode is watched when turned off: turning it on is
// what main or a set-up function does on purpose. The others are watched
// when turned on: they change what later commands, globs and tests do.
// extglob is not: on, it only makes more patterns valid.
var optionNotRestoredWatched = map[string]optionNotRestoredOption{
	"errexit":         {},
	"nounset":         {},
	"pipefail":        {},
	"errtrace":        {},
	"inherit_errexit": {shopt: true},
	"xtrace":          {on: true},
	"verbose":         {on: true},
	"noglob":          {on: true},
	"allexport":       {on: true},
	"noclobber":       {on: true},
	"posix":           {on: true},
	"nullglob":        {on: true, shopt: true},
	"failglob":        {on: true, shopt: true},
	"dotglob":         {on: true, shopt: true},
	"globstar":        {on: true, shopt: true},
	"nocaseglob":      {on: true, shopt: true},
	"nocasematch":     {on: true, shopt: true},
	"lastpipe":        {on: true, shopt: true},
	"expand_aliases":  {on: true, shopt: true},
}

// optionNotRestoredLetters are the letters of set for the watched options.
var optionNotRestoredLetters = map[byte]string{
	'a': "allexport", 'C': "noclobber", 'e': "errexit", 'E': "errtrace",
	'f': "noglob", 'u': "nounset", 'v': "verbose", 'x': "xtrace",
}

// optionNotRestoredChange is an option turned on or off.
type optionNotRestoredChange struct {
	name string
	on   bool
}

// optionNotRestoredEffect is what code does to the options: the changes
// bashq reads, and whether it also changes set or shopt options it cannot
// read (set -$saved, shopt -s "$opt", eval "$saved"), which count as a
// restore of every option of that kind.
type optionNotRestoredEffect struct {
	changes          []optionNotRestoredChange
	anySet, anyShopt bool
	text             string // the command as written: set +e, shopt -s nullglob
}

func (e *optionNotRestoredEffect) merge(o optionNotRestoredEffect) {
	e.changes = append(e.changes, o.changes...)
	e.anySet = e.anySet || o.anySet
	e.anyShopt = e.anyShopt || o.anyShopt
}

// restores reports whether the effect undoes a change.
func (e optionNotRestoredEffect) restores(c optionNotRestoredChange) bool {
	if optionNotRestoredWatched[c.name].shopt && e.anyShopt || !optionNotRestoredWatched[c.name].shopt && e.anySet {
		return true
	}
	for _, o := range e.changes {
		if o.name == c.name && o.on != c.on {
			return true
		}
	}
	return false
}

// optionNotRestoredVar reports whether a word is the expansion of one
// named variable, quoted or not: $saved, "${restore}".
func optionNotRestoredVar(w *syntax.Word) bool {
	if w == nil || len(w.Parts) != 1 {
		return false
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok {
		if len(dq.Parts) != 1 {
			return false
		}
		part = dq.Parts[0]
	}
	pe, ok := part.(*syntax.ParamExp)
	return ok && pe.Param != nil && check.Identifier.MatchString(pe.Param.Value) && pe.Index == nil && !pe.Length && !pe.Excl
}

// optionNotRestoredFlags reads the letters of one option word of set
// (-eu, +x, -euo): the changes it makes, and how many of the words that
// follow it the -o letters take as option names.
func optionNotRestoredFlags(word string, next []string) ([]optionNotRestoredChange, int) {
	on := word[0] == '-'
	var out []optionNotRestoredChange
	taken := 0
	for j := 1; j < len(word); j++ {
		if word[j] == 'o' {
			if taken < len(next) {
				out = append(out, optionNotRestoredChange{next[taken], on})
				taken++
			}
			continue
		}
		if name, ok := optionNotRestoredLetters[word[j]]; ok {
			out = append(out, optionNotRestoredChange{name, on})
		}
	}
	return out, taken
}

// optionNotRestoredSet reads the arguments of set, up to the first operand
// or --: the positional parameters that follow change no option.
func optionNotRestoredSet(args []*syntax.Word) optionNotRestoredEffect {
	var e optionNotRestoredEffect
	words := []string{"set"}
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		if !ok {
			// set -$saved, set "$opts": a restore bashq cannot read.
			p := check.Prefix(args[i])
			if strings.HasPrefix(p, "-") || strings.HasPrefix(p, "+") || optionNotRestoredVar(args[i]) {
				e.anySet = true
			}
			break
		}
		if v == "-" {
			// set - turns xtrace and verbose off, and ends the options.
			e.changes = append(e.changes, optionNotRestoredChange{"xtrace", false}, optionNotRestoredChange{"verbose", false})
			words = append(words, v)
			break
		}
		if v == "--" || len(v) < 2 || (v[0] != '-' && v[0] != '+') {
			break
		}
		var next []string
		dynamicName := false
		for _, w := range args[i+1:] {
			n, ok := check.Static(w)
			if !ok {
				dynamicName = true
				break
			}
			next = append(next, n)
		}
		changes, taken := optionNotRestoredFlags(v, next)
		if dynamicName && strings.Contains(v[1:], "o") && taken < strings.Count(v[1:], "o") {
			e.anySet = true // set +o "$name"
		}
		e.changes = append(e.changes, changes...)
		words = append(words, v)
		words = append(words, next[:taken]...)
		i += taken
	}
	e.text = strings.Join(words, " ")
	return e
}

// optionNotRestoredShopt reads the arguments of shopt: -s or -u changes
// the options named, -o names set options, -p and -q alone only print.
func optionNotRestoredShopt(args []*syntax.Word) optionNotRestoredEffect {
	var e optionNotRestoredEffect
	words := []string{"shopt"}
	set, unset, setOptions, dynamicFlag, dynamicName := false, false, false, false, false
	i := 0
	for ; i < len(args); i++ {
		v, ok := check.Static(args[i])
		if !ok {
			if strings.HasPrefix(check.Prefix(args[i]), "-") || i == 0 && optionNotRestoredVar(args[i]) {
				dynamicFlag = true // shopt "$flag" nullglob, shopt -$f nullglob
				continue
			}
			break
		}
		if v == "--" {
			i++
			break
		}
		if len(v) < 2 || v[0] != '-' {
			break
		}
		words = append(words, v)
		set = set || strings.Contains(v, "s")
		unset = unset || strings.Contains(v, "u")
		setOptions = setOptions || strings.Contains(v, "o")
	}
	for _, w := range args[i:] {
		name, ok := check.Static(w)
		if !ok {
			dynamicName = true
			continue
		}
		words = append(words, name)
		if set != unset {
			e.changes = append(e.changes, optionNotRestoredChange{name, set})
		}
	}
	if dynamicFlag || dynamicName && (set || unset) {
		e.anySet, e.anyShopt = setOptions, !setOptions
	}
	e.text = strings.Join(words, " ")
	return e
}

// optionNotRestoredParse reads what a set or shopt call does to the
// options; ok is false for any other command.
func optionNotRestoredParse(c *syntax.CallExpr) (optionNotRestoredEffect, bool) {
	if len(c.Args) == 0 {
		return optionNotRestoredEffect{}, false
	}
	switch name, _ := check.Static(c.Args[0]); name {
	case "set":
		return optionNotRestoredSet(c.Args[1:]), true
	case "shopt":
		return optionNotRestoredShopt(c.Args[1:]), true
	}
	return optionNotRestoredEffect{}, false
}

// optionNotRestoredSubshell reports whether the child of a node runs in a
// subshell of the code around it: ( … ), $( … ), <( … ), a stage of a
// pipeline, a command in the background.
func optionNotRestoredSubshell(parent syntax.Node) bool {
	switch p := parent.(type) {
	case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
		return true
	case *syntax.Stmt:
		return p.Background || p.Coprocess
	case *syntax.BinaryCmd:
		return p.Op == syntax.Pipe || p.Op == syntax.PipeAll
	}
	return false
}

// optionNotRestoredWalk walks the code that runs in the shell of a
// function, with the ancestors of each node: not the code that runs in a
// subshell, nor the functions it declares.
func optionNotRestoredWalk(root syntax.Node, visit func(n syntax.Node, stack []syntax.Node)) {
	var stack []syntax.Node
	syntax.Walk(root, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if _, ok := n.(*syntax.FuncDecl); ok && n != root {
			return false
		}
		if len(stack) > 0 && optionNotRestoredSubshell(stack[len(stack)-1]) {
			return false
		}
		switch c := n.(type) {
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			return false
		case *syntax.Stmt:
			if c.Background || c.Coprocess {
				return false
			}
		}
		visit(n, stack)
		stack = append(stack, n)
		return true
	})
}

// optionNotRestoredEvent is code of a function that changes options, in
// source order: a set or shopt call (call and path set), or a restore
// bashq cannot read, a call to a function of the file that changes
// options, a trap on RETURN (at the end), local -.
type optionNotRestoredEvent struct {
	offset    uint
	call      *syntax.CallExpr
	path      []syntax.Node // the ancestors of call, from the function's body
	effect    optionNotRestoredEffect
	localDash bool
}

// optionNotRestoredEvents returns the events of the code under root.
// effects holds what each function of the file does to the options; self
// is the function root belongs to, whose own calls do not count.
func optionNotRestoredEvents(root syntax.Node, effects map[string]optionNotRestoredEffect, self string) []optionNotRestoredEvent {
	var out []optionNotRestoredEvent
	optionNotRestoredWalk(root, func(n syntax.Node, stack []syntax.Node) {
		switch c := n.(type) {
		case *syntax.DeclClause:
			if c.Variant.Value != "local" {
				return
			}
			for _, a := range c.Args {
				if v, _ := check.Static(a.Value); a.Name == nil && v == "-" {
					out = append(out, optionNotRestoredEvent{offset: c.Pos().Offset(), localDash: true})
				}
			}
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				return
			}
			ev := optionNotRestoredEvent{offset: c.Pos().Offset()}
			if e, ok := optionNotRestoredParse(c); ok {
				ev.call, ev.effect = c, e
				ev.path = append([]syntax.Node(nil), stack...)
				out = append(out, ev)
				return
			}
			name, ok := check.Static(c.Args[0])
			switch {
			case !ok && len(c.Args) == 1 && optionNotRestoredVar(c.Args[0]):
				// $restore, holding the output of shopt -p or set +o.
				ev.effect = optionNotRestoredEffect{anySet: true, anyShopt: true}
			case name == "eval":
				ev.effect = optionNotRestoredEffect{anySet: true, anyShopt: true}
			case name == "trap":
				e, ok := optionNotRestoredReturnTrap(c.Args[1:], effects, self)
				if !ok {
					return
				}
				ev.offset, ev.effect = math.MaxUint, e
			case name != self && effects != nil:
				e, ok := effects[name]
				if !ok {
					return
				}
				ev.effect = e
			default:
				return
			}
			out = append(out, ev)
		}
	})
	return out
}

// optionNotRestoredReturnTrap reads trap ACTION … RETURN: what the action
// does to the options when the function returns. An action bashq cannot
// read ("$(shopt -p nullglob)") counts as a restore of every option.
func optionNotRestoredReturnTrap(args []*syntax.Word, effects map[string]optionNotRestoredEffect, self string) (optionNotRestoredEffect, bool) {
	if len(args) > 0 {
		if v, _ := check.Static(args[0]); v == "--" {
			args = args[1:]
		}
	}
	if len(args) < 2 {
		return optionNotRestoredEffect{}, false
	}
	onReturn := false
	for _, w := range args[1:] {
		if v, _ := check.Static(w); strings.EqualFold(v, "RETURN") {
			onReturn = true
		}
	}
	if !onReturn {
		return optionNotRestoredEffect{}, false
	}
	action, ok := check.Static(args[0])
	if !ok {
		return optionNotRestoredEffect{anySet: true, anyShopt: true}, true
	}
	tree, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(action), "")
	if err != nil {
		return optionNotRestoredEffect{anySet: true, anyShopt: true}, true
	}
	var e optionNotRestoredEffect
	for _, ev := range optionNotRestoredEvents(tree, effects, self) {
		e.merge(ev.effect)
	}
	return e, true
}

// optionNotRestoredFacts is what the rule reads on the whole file.
type optionNotRestoredFacts struct {
	// onSomewhere holds the options some code of the file turns on, and
	// sources whether it sources a file, which may turn them on.
	onSomewhere map[string]bool
	sources     bool
	// onTopLevel holds the options the shebang or the top level turns on.
	onTopLevel map[string]bool
	shebang    bool
	// handlers are the words of the trap actions: the functions they run.
	handlers map[string]bool
	// calls tells, for each function called by name, whether every call
	// outside the function itself runs in a subshell.
	calls map[string]bool
	// effects is what each function does to the options, its own code only.
	effects map[string]optionNotRestoredEffect
}

func optionNotRestoredReadFacts(in *check.Inspector) optionNotRestoredFacts {
	f := optionNotRestoredFacts{
		onSomewhere: map[string]bool{}, onTopLevel: map[string]bool{},
		handlers: map[string]bool{}, calls: map[string]bool{}, effects: map[string]optionNotRestoredEffect{},
	}
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		f.shebang = true
		fields := strings.Fields(strings.TrimPrefix(in.Lines[0], "#!"))
		for i, w := range fields {
			if len(w) > 1 && (w[0] == '-' || w[0] == '+') && w != "--" {
				changes, _ := optionNotRestoredFlags(w, fields[i+1:])
				for _, c := range changes {
					f.onSomewhere[c.name] = f.onSomewhere[c.name] || c.on
					f.onTopLevel[c.name] = f.onTopLevel[c.name] || c.on
				}
			}
		}
	}
	for _, s := range in.Tree.Stmts {
		if c, ok := s.Cmd.(*syntax.CallExpr); ok {
			if e, ok := optionNotRestoredParse(c); ok {
				for _, ch := range e.changes {
					f.onTopLevel[ch.name] = f.onTopLevel[ch.name] || ch.on
				}
			}
		}
	}
	type site struct {
		name, in      string
		hard, lastStg bool // in a subshell; the last stage of a pipeline
	}
	var sites []site
	var stack []syntax.Node
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		if e, ok := optionNotRestoredParse(c); ok {
			for _, ch := range e.changes {
				f.onSomewhere[ch.name] = f.onSomewhere[ch.name] || ch.on
			}
		}
		name, ok := check.Static(c.Args[0])
		if !ok {
			return true
		}
		switch name {
		case "source", ".":
			f.sources = true
		case "trap":
			if len(c.Args) > 1 {
				// The action, past a --, and the signals.
				action := string(in.Src[c.Args[1].Pos().Offset():c.Args[len(c.Args)-1].End().Offset()])
				for _, word := range strings.FieldsFunc(action, func(r rune) bool {
					return !(r == '_' || r == ':' || r == '-' || r == '.' || unicode.IsLetter(r) || unicode.IsDigit(r))
				}) {
					f.handlers[word] = true
				}
			}
		}
		s := site{name: name}
		for i := len(stack) - 2; i >= 0; i-- {
			if fn, ok := stack[i].(*syntax.FuncDecl); ok && s.in == "" && fn.Name != nil {
				s.in = fn.Name.Value
			}
			if b, ok := stack[i].(*syntax.BinaryCmd); ok && (b.Op == syntax.Pipe || b.Op == syntax.PipeAll) && stack[i+1] == b.Y {
				s.lastStg = true // lastpipe keeps it in the shell
			} else if optionNotRestoredSubshell(stack[i]) {
				s.hard = true
			}
		}
		sites = append(sites, s)
		return true
	})
	lastpipe := f.onSomewhere["lastpipe"]
	for _, s := range sites {
		if s.name == s.in {
			continue // a recursive call
		}
		sub := s.hard || s.lastStg && !lastpipe
		if all, seen := f.calls[s.name]; seen {
			f.calls[s.name] = all && sub
		} else {
			f.calls[s.name] = sub
		}
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		var e optionNotRestoredEffect
		for _, ev := range optionNotRestoredEvents(fn.Body, nil, fn.Name.Value) {
			if ev.offset != math.MaxUint {
				e.merge(ev.effect)
			}
		}
		f.effects[fn.Name.Value] = e
	}
	return f
}

// optionNotRestoredHooks are the hooks of bashx: before_each and
// after_each run in the subshell of each case, before_all sets the cases
// up.
var optionNotRestoredHooks = map[string]bool{"before_all": true, "before_each": true, "after_each": true}

// optionNotRestoredRole tells which changes of a function are exempt from
// its name: main runs once for the whole script (all its changes), a
// set-up function (init, setup) sets the shell up on purpose (the options
// it turns on).
func optionNotRestoredRole(name, file string) (all, setUp bool) {
	is := func(role string) bool {
		return name == role || strings.HasSuffix(name, "::"+role) || strings.HasSuffix(name, "_"+role)
	}
	switch {
	case is("main"), optionNotRestoredHooks[name]:
		return true, true
	case strings.HasPrefix(name, "test_") && strings.HasSuffix(path.Base(file), ".test.sh"):
		return true, true // bashx runs each case in a subshell
	case is("init"), is("setup"):
		return false, true
	}
	return false, false
}

// optionNotRestoredStrict reports whether events turn the strict mode on
// (errexit, nounset or pipefail), other than to undo their own earlier
// set +e: the function sets the shell up for the script.
func optionNotRestoredStrict(events []optionNotRestoredEvent) bool {
	off := map[string]bool{}
	for _, ev := range events {
		if ev.call == nil {
			continue
		}
		for _, c := range ev.effect.changes {
			switch c.name {
			case "errexit", "nounset", "pipefail":
				if !c.on {
					off[c.name] = true
				} else if !off[c.name] {
					return true
				}
			}
		}
	}
	return false
}

// optionNotRestoredTest reports whether a statement is a test: [[ … ]],
// (( … )), [ … ], test.
func optionNotRestoredTest(s *syntax.Stmt) bool {
	switch c := s.Cmd.(type) {
	case *syntax.TestClause, *syntax.ArithmCmd:
		return true
	case *syntax.CallExpr:
		name, _ := check.Static(check.ReliabilityFirst(c))
		return name == "[" || name == "test"
	}
	return false
}

// optionNotRestoredChanges reports whether a statement holds a set or
// shopt call.
func optionNotRestoredChanges(s *syntax.Stmt) bool {
	found := false
	syntax.Walk(s, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if _, ok := optionNotRestoredParse(c); ok {
				found = true
			}
		}
		return !found
	})
	return found
}

// optionNotRestoredConfig reports whether a statement only sets the shell
// up: changes options, assigns constants, sets a trap, returns, or tests
// a condition before changing options ([[ $DEBUG ]] && set -x). After a
// change, such code does not use the option itself.
func optionNotRestoredConfig(s *syntax.Stmt) bool {
	if s.Background || s.Coprocess {
		return false
	}
	switch c := s.Cmd.(type) {
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			for _, a := range c.Assigns {
				if _, ok := check.Static(a.Value); a.Array != nil || a.Index != nil || a.Value != nil && !ok {
					return false
				}
			}
			return true
		}
		switch name, _ := check.Static(c.Args[0]); name {
		case "set", "shopt", "trap", "umask", "return", "exit", "true", ":":
			return len(c.Assigns) == 0
		}
	case *syntax.DeclClause:
		for _, a := range c.Args {
			if _, ok := check.Static(a.Value); a.Array != nil || a.Value != nil && !ok {
				return false
			}
		}
		return true
	case *syntax.Block:
		return optionNotRestoredAllConfig(c.Stmts)
	case *syntax.IfClause:
		for cl := c; cl != nil; cl = cl.Else {
			for _, cond := range cl.Cond {
				if !optionNotRestoredTest(cond) {
					return false
				}
			}
			if !optionNotRestoredAllConfig(cl.Then) {
				return false
			}
		}
		return optionNotRestoredChanges(s)
	case *syntax.BinaryCmd:
		if c.Op != syntax.AndStmt && c.Op != syntax.OrStmt {
			return false
		}
		return (optionNotRestoredTest(c.X) || optionNotRestoredConfig(c.X)) && optionNotRestoredConfig(c.Y) && optionNotRestoredChanges(s)
	}
	return false
}

func optionNotRestoredAllConfig(stmts []*syntax.Stmt) bool {
	for _, s := range stmts {
		if !optionNotRestoredConfig(s) {
			return false
		}
	}
	return true
}

// optionNotRestoredAfter returns the statements of a list that follow the
// one that is child.
func optionNotRestoredAfter(stmts []*syntax.Stmt, child syntax.Node) []*syntax.Stmt {
	for i, s := range stmts {
		if s == child {
			return stmts[i+1:]
		}
	}
	return nil
}

// optionNotRestoredLast reports whether a set or shopt call, at the end of
// path, is the last thing its function does: only set-up code runs after
// it. Such a function exists to change the option for its callers, as
// debug_on() { set -x; } does.
func optionNotRestoredLast(path []syntax.Node) bool {
	for i := 0; i+1 < len(path); i++ {
		child := path[i+1]
		var after []*syntax.Stmt
		switch p := path[i].(type) {
		case *syntax.Block:
			after = optionNotRestoredAfter(p.Stmts, child)
		case *syntax.CaseItem:
			after = optionNotRestoredAfter(p.Stmts, child)
		case *syntax.IfClause:
			for _, s := range p.Cond {
				if s == child {
					return false
				}
			}
			after = optionNotRestoredAfter(p.Then, child)
		case *syntax.WhileClause:
			after = append(append(after, p.Cond...), p.Do...) // it runs again
		case *syntax.ForClause:
			after = p.Do
		case *syntax.BinaryCmd:
			if child == p.X {
				after = []*syntax.Stmt{p.Y}
			}
		}
		if !optionNotRestoredAllConfig(after) {
			return false
		}
	}
	return true
}

// optionNotRestoredFromArguments reports whether a change is made for an
// option of the command line: in a case with options for patterns
// (-x|--trace) or in a while getopts loop. The user asks for it for the
// whole run.
func optionNotRestoredFromArguments(path []syntax.Node) bool {
	for _, n := range path {
		switch c := n.(type) {
		case *syntax.CaseClause:
			for _, item := range c.Items {
				for _, p := range item.Patterns {
					if strings.HasPrefix(check.Prefix(p), "-") {
						return true
					}
				}
			}
		case *syntax.WhileClause:
			for _, s := range c.Cond {
				if call, ok := s.Cmd.(*syntax.CallExpr); ok {
					if name, _ := check.Static(check.ReliabilityFirst(call)); name == "getopts" {
						return true
					}
				}
			}
		}
	}
	return false
}

// optionNotRestoredConditional reports whether a call runs under a
// condition: in a branch of an if or a case, or after && or ||.
func optionNotRestoredConditional(path []syntax.Node, call syntax.Node) bool {
	for i, n := range path {
		child := call
		if i+1 < len(path) {
			child = path[i+1]
		}
		switch p := n.(type) {
		case *syntax.IfClause:
			for _, s := range p.Then {
				if s == child {
					return true
				}
			}
		case *syntax.CaseItem:
			return true
		case *syntax.BinaryCmd:
			if child == p.Y && (p.Op == syntax.AndStmt || p.Op == syntax.OrStmt) {
				return true
			}
		}
	}
	return false
}

// optionNotRestoredCheck reports, in each function, the set and shopt
// calls that leave an option changed for the callers: a strict-mode
// option turned off, or an option that changes later commands turned on,
// with no restore after it in the function.
func optionNotRestoredCheck(in *check.Inspector) {
	if !in.On("option-not-restored") {
		return
	}
	facts := optionNotRestoredReadFacts(in)
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		name := fn.Name.Value
		all, setUp := optionNotRestoredRole(name, in.File.Path)
		if all || facts.handlers[name] || facts.calls[name] || optionNotRestoredExits(fn) {
			continue
		}
		events := optionNotRestoredEvents(fn.Body, facts.effects, name)
		setUp = setUp || optionNotRestoredStrict(events)
		for _, ev := range events {
			if ev.call == nil {
				continue
			}
			var off, on []string
			for _, c := range ev.effect.changes {
				opt, watched := optionNotRestoredWatched[c.name]
				switch {
				case !watched || opt.on != c.on:
					continue
				case c.on && (setUp || facts.onTopLevel[c.name]):
					continue // already on, or set up on purpose
				case !c.on && facts.shebang && !facts.onSomewhere[c.name] && !facts.sources:
					continue // never on: turning it off changes nothing
				case (c.name == "xtrace" || c.name == "verbose") && optionNotRestoredConditional(ev.path, ev.call):
					continue // a switch to trace the run: [[ $DEBUG ]] && set -x
				}
				if optionNotRestoredUndone(events, ev.offset, c, facts.onTopLevel[c.name]) {
					continue
				}
				if c.on {
					on = append(on, c.name)
				} else {
					off = append(off, c.name)
				}
			}
			if len(off)+len(on) == 0 || optionNotRestoredLast(ev.path) || optionNotRestoredFromArguments(ev.path) {
				continue
			}
			in.Add("option-not-restored", ev.call.Pos(), 1, ev.effect.text+" in "+name+" is not undone: "+
				optionNotRestoredStays(off, on)+" for the callers and the rest of the script; "+optionNotRestoredFix(ev.effect))
		}
	}
}

// optionNotRestoredExits reports whether a function never returns to its
// callers: it ends with exit, or exec of a command, and has no return.
func optionNotRestoredExits(fn *syntax.FuncDecl) bool {
	block, ok := fn.Body.Cmd.(*syntax.Block)
	if !ok || len(block.Stmts) == 0 {
		return false
	}
	last, ok := block.Stmts[len(block.Stmts)-1].Cmd.(*syntax.CallExpr)
	if !ok || len(last.Args) == 0 {
		return false
	}
	if name, _ := check.Static(last.Args[0]); name != "exit" && (name != "exec" || len(last.Args) < 2) {
		return false
	}
	returns := false
	check.WalkBody(fn, true, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if name, _ := check.Static(check.ReliabilityFirst(c)); name == "return" {
				returns = true
			}
		}
		return !returns
	})
	return !returns
}

// optionNotRestoredUndone reports whether a change made at offset is
// undone: by local - before it (set options), or by a later event. A
// change is itself a restore when an earlier change of the function turned
// the option the other way: set +x hides a secret, set -x gives the trace
// back. An option turned off after a set -e is left alone that way only
// when the file does not turn it on for good at its top level (topLevelOn):
// then it is known on, and turning it off leaks.
func optionNotRestoredUndone(events []optionNotRestoredEvent, offset uint, c optionNotRestoredChange, topLevelOn bool) bool {
	for _, ev := range events {
		switch {
		case ev.localDash && ev.offset < offset && !optionNotRestoredWatched[c.name].shopt:
			return true
		case ev.offset > offset && ev.effect.restores(c):
			return true
		case ev.offset < offset && (c.on || !topLevelOn):
			for _, o := range ev.effect.changes {
				if o.name == c.name && o.on != c.on {
					return true
				}
			}
		}
	}
	return false
}

// optionNotRestoredStays words what the callers are left with: errexit
// stays off, nullglob and dotglob stay on.
func optionNotRestoredStays(off, on []string) string {
	var parts []string
	for _, group := range []struct {
		names []string
		value string
	}{{off, "off"}, {on, "on"}} {
		switch n := len(group.names); n {
		case 0:
		case 1:
			parts = append(parts, group.names[0]+" stays "+group.value)
		default:
			parts = append(parts, strings.Join(group.names[:n-1], ", ")+" and "+group.names[n-1]+" stay "+group.value)
		}
	}
	return strings.Join(parts, ", ")
}

// optionNotRestoredFix is the advice: local - restores the options of set
// (bash 4.4), not those of shopt.
func optionNotRestoredFix(e optionNotRestoredEffect) string {
	if strings.HasPrefix(e.text, "set") {
		return "add local - before it, restore it before returning, or use a subshell"
	}
	return "restore it before returning, or use a subshell"
}
