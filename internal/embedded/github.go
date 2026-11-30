package embedded

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// github extracts the run steps of a GitHub Actions workflow (jobs.*.steps)
// or composite action (runs.steps) whose shell is bash or sh. A step
// without shell: runs the job's defaults.run.shell, else the workflow's,
// else bash.
func github(src []byte) ([]Snippet, error) {
	root, err := document(src)
	if err != nil || root == nil {
		return nil, err
	}
	hostLines := strings.Split(string(src), "\n")
	var out []Snippet
	workflowShell := defaultShell(root)
	if runs := child(root, "runs"); runs != nil {
		out = append(out, githubSteps(hostLines, child(runs, "steps"), "runs", workflowShell)...)
	}
	jobs := child(root, "jobs")
	if jobs == nil || jobs.Kind != yaml.MappingNode {
		return out, nil
	}
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		name, job := jobs.Content[i].Value, jobs.Content[i+1]
		shell := defaultShell(job)
		if shell == "" {
			shell = workflowShell
		}
		out = append(out, githubSteps(hostLines, child(job, "steps"), "jobs."+name, shell)...)
	}
	return out, nil
}

func githubSteps(hostLines []string, steps *yaml.Node, prefix, shell string) []Snippet {
	if steps == nil || steps.Kind != yaml.SequenceNode {
		return nil
	}
	var out []Snippet
	for i, step := range steps.Content {
		run := child(step, "run")
		if run == nil || run.Kind != yaml.ScalarNode {
			continue
		}
		stepShell := shell
		if s := child(step, "shell"); s != nil {
			stepShell = s.Value
		}
		if !isShell(stepShell) {
			continue
		}
		key := fmt.Sprint(i)
		if id := child(step, "id"); id != nil {
			key = id.Value
		} else if name := child(step, "name"); name != nil {
			key = name.Value
		}
		lines := scalarLines(hostLines, run)
		for j := range lines {
			lines[j].Text = expressions.ReplaceAllStringFunc(lines[j].Text, func(e string) string { return placeholder(len(e)) })
		}
		out = append(out, Snippet{Unit: fmt.Sprintf("%s.steps[%s]", prefix, key), Lines: lines})
	}
	return out
}

// expressions are the ${{ … }} of GitHub Actions, filled in before the
// shell runs.
var expressions = regexp.MustCompile(`\$\{\{.*?\}\}`)

// isShell reports whether a shell: value runs bash or sh: bash, sh,
// "bash -e {0}", /usr/bin/bash. Empty is the default, bash.
func isShell(shell string) bool {
	fields := strings.Fields(shell)
	if len(fields) == 0 {
		return true
	}
	switch path.Base(fields[0]) {
	case "bash", "sh":
		return true
	}
	return false
}

func defaultShell(n *yaml.Node) string {
	if s := child(child(child(n, "defaults"), "run"), "shell"); s != nil {
		return s.Value
	}
	return ""
}

// document parses a YAML file and returns its root mapping, or nil for an
// empty file.
func document(src []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	return resolve(doc.Content[0]), nil
}

// child returns the value of key in a mapping node, or nil.
func child(n *yaml.Node, key string) *yaml.Node {
	n = resolve(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return resolve(n.Content[i+1])
		}
	}
	return nil
}

// resolve follows an alias (*name) to its anchor.
func resolve(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

// scalarLines returns the lines of a scalar's value with their place in the
// host: a block scalar (| or >) starts on the line after its indicator, at
// the indentation of its first line; a quoted scalar one column after its
// quote.
func scalarLines(hostLines []string, n *yaml.Node) []Line {
	value := strings.TrimSuffix(n.Value, "\n")
	parts := strings.Split(value, "\n")
	line, col := n.Line, n.Column
	switch n.Style {
	case yaml.LiteralStyle, yaml.FoldedStyle:
		line++
		col = 1
		for l := line; l <= len(hostLines); l++ {
			if text := hostLines[l-1]; strings.TrimSpace(text) != "" {
				col = len(text) - len(strings.TrimLeft(text, " ")) + 1
				break
			}
		}
	case yaml.DoubleQuotedStyle, yaml.SingleQuotedStyle:
		col++
	}
	out := make([]Line, len(parts))
	for i, p := range parts {
		out[i] = Line{Host: line + i, Col: col, Text: p}
	}
	return out
}
