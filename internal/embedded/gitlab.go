package embedded

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// gitlabReserved are the top-level keys of .gitlab-ci.yml that are not
// jobs.
var gitlabReserved = map[string]bool{
	"stages": true, "variables": true, "include": true, "workflow": true, "image": true,
	"services": true, "cache": true, "spec": true,
}

// gitlabScripts are the keys of a job that hold shell commands.
var gitlabScripts = []string{"before_script", "script", "after_script"}

// gitlab extracts the before_script, script and after_script lists of the
// jobs of a GitLab CI file, of its default: section and of the deprecated
// global keys. Each list is one snippet: its items, one after the other,
// nested lists and *aliases flattened, each at its own line.
func gitlab(src []byte) ([]Snippet, error) {
	root, err := document(src)
	if err != nil || root == nil || root.Kind != yaml.MappingNode {
		return nil, err
	}
	hostLines := strings.Split(string(src), "\n")
	var out []Snippet
	for i := 0; i+1 < len(root.Content); i += 2 {
		name, value := root.Content[i].Value, resolve(root.Content[i+1])
		switch {
		case gitlabReserved[name]:
			continue
		case value.Kind == yaml.SequenceNode:
			// The deprecated global before_script and after_script.
			if name == "before_script" || name == "after_script" {
				out = append(out, gitlabList(hostLines, name, value)...)
			}
			continue
		}
		for _, key := range gitlabScripts {
			if list := child(value, key); list != nil {
				out = append(out, gitlabList(hostLines, name+"."+key, list)...)
			}
		}
	}
	return out, nil
}

func gitlabList(hostLines []string, unit string, list *yaml.Node) []Snippet {
	var lines []Line
	var flatten func(n *yaml.Node)
	flatten = func(n *yaml.Node) {
		n = resolve(n)
		switch n.Kind {
		case yaml.SequenceNode:
			for _, item := range n.Content {
				flatten(item)
			}
		case yaml.ScalarNode:
			lines = append(lines, scalarLines(hostLines, n)...)
		}
	}
	flatten(list)
	if len(lines) == 0 {
		return nil
	}
	return []Snippet{{Unit: unit, Lines: lines}}
}
