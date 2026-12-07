package xtracewithsecrets

import (
	"fmt"
	"sort"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "xtrace-with-secrets",
		Summary:        "set -x prints the secrets the script handles",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetXtrace)
}

// securitynetXtrace reports xtrace-with-secrets: a set -x still on, in
// source order, where a secret variable is read or assigned. Bash then
// prints the expanded command, secret included, on standard error.
func securitynetXtrace(in *check.Inspector) {
	if !in.On("xtrace-with-secrets") {
		return
	}
	type event struct {
		offset uint
		pos    syntax.Pos
		trace  int // 1: set -x, -1: set +x, 0: a secret
		secret string
	}
	var events []event
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CallExpr:
			if name, args := check.Command(c); name == "set" {
				if on, ok := securitynetXtraceSet(args); ok {
					trace := -1
					if on {
						trace = 1
					}
					events = append(events, event{offset: c.Pos().Offset(), pos: c.Pos(), trace: trace})
				}
			}
		case *syntax.ParamExp:
			if c.Param != nil && check.SecretName.MatchString(c.Param.Value) {
				events = append(events, event{offset: c.Pos().Offset(), pos: c.Pos(), secret: c.Param.Value})
			}
		case *syntax.Assign:
			if c.Name != nil && check.SecretName.MatchString(c.Name.Value) {
				events = append(events, event{offset: c.Pos().Offset(), pos: c.Pos(), secret: c.Name.Value})
			}
		}
		return true
	})
	sort.SliceStable(events, func(i, j int) bool { return events[i].offset < events[j].offset })
	var on *event
	reported := false
	// A shebang with -x (#!/bin/bash -x) traces from the first line.
	shebang := &event{trace: 1}
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		var flags []*syntax.Word
		for _, f := range strings.Fields(in.Lines[0][2:]) {
			flags = append(flags, &syntax.Word{Parts: []syntax.WordPart{&syntax.Lit{Value: f}}})
		}
		if traced, ok := securitynetXtraceSet(flags); ok && traced {
			on = shebang
		}
	}
	for i := range events {
		e := &events[i]
		switch {
		case e.trace == 1:
			if on == nil {
				on, reported = e, false
			}
		case e.trace == -1:
			on = nil
		case on != nil && !reported:
			reported = true
			msg := fmt.Sprintf("set -x prints the commands it runs, %s included: turn it off (set +x) around the secrets", e.secret)
			if on == shebang {
				in.AddFile("xtrace-with-secrets", 1, "the -x of the shebang"+strings.TrimPrefix(msg, "set -x"))
			} else {
				in.Add("xtrace-with-secrets", on.pos, 1, msg)
			}
		}
	}
}

// securitynetXtraceSet tells whether set arguments turn xtrace on or off.
func securitynetXtraceSet(args []*syntax.Word) (on, changed bool) {
	for i, w := range args {
		v, _ := check.Static(w)
		if len(v) < 2 || (v[0] != '-' && v[0] != '+') || v == "--" {
			continue
		}
		if (v == "-o" || v == "+o") && i+1 < len(args) {
			if next, _ := check.Static(args[i+1]); next == "xtrace" {
				on, changed = v[0] == '-', true
			}
			continue
		}
		if v[1] != '-' && strings.ContainsRune(v[1:], 'x') {
			on, changed = v[0] == '-', true
		}
	}
	return on, changed
}
