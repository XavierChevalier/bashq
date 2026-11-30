package embedded

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var (
	dockerInstruction = regexp.MustCompile(`^\s*([A-Za-z]+)(\s+|$)`)
	dockerFrom        = regexp.MustCompile(`(?i)^\s*FROM\s+(?:--\S+\s+)*\S+(?:\s+AS\s+(\S+))?`)
	dockerFlag        = regexp.MustCompile(`^--[a-z-]+(=\S*)?\s+`)
	dockerHeredoc     = regexp.MustCompile(`<<(-?)(["']?)([A-Za-z_][A-Za-z0-9_]*)(["']?)`)
	dockerEscape      = regexp.MustCompile("(?i)^#\\s*escape\\s*=\\s*`")
)

// dockerfile extracts the RUN instructions in shell form of a Dockerfile,
// with their \ continuations (comment and blank lines inside one are
// dropped, as Docker does) and their heredocs (RUN <<EOF … EOF runs the
// body). A RUN in exec form (RUN ["…"]) or after a SHELL that is not sh or
// bash is left out. A file whose escape directive is ` (Windows images) has
// none.
//
// A RUN is named after its stage (AS name, else stageN from 0) and its rank
// among the RUN instructions of the stage: build/RUN#2.
func dockerfile(src []byte) ([]Snippet, error) {
	lines := strings.Split(strings.TrimSuffix(string(src), "\n"), "\n")
	for _, l := range lines {
		if !strings.HasPrefix(l, "#") {
			break
		}
		if dockerEscape.MatchString(l) {
			return nil, nil
		}
	}
	var out []Snippet
	stage, stageIndex, runs, shell := "stage0", -1, 0, true
	for i := 0; i < len(lines); i++ {
		m := dockerInstruction.FindStringSubmatchIndex(lines[i])
		if m == nil || strings.HasPrefix(strings.TrimSpace(lines[i]), "#") {
			continue
		}
		keyword := strings.ToUpper(lines[i][m[2]:m[3]])
		switch keyword {
		case "FROM":
			stageIndex++
			stage, runs, shell = fmt.Sprintf("stage%d", stageIndex), 0, true
			if f := dockerFrom.FindStringSubmatch(lines[i]); f != nil && f[1] != "" {
				stage = f[1]
			}
		case "SHELL":
			var argv []string
			if json.Unmarshal([]byte(strings.TrimSpace(lines[i][m[1]:])), &argv) == nil && len(argv) > 0 {
				shell = isShell(argv[0])
			}
		case "RUN":
			runs++
			snippet, next := dockerRun(lines, i, m[1])
			if shell && snippet != nil {
				snippet.Unit = fmt.Sprintf("%s/RUN#%d", stage, runs)
				out = append(out, *snippet)
			}
			i = next
			continue
		}
		// Skip the continuation lines of other instructions.
		for i < len(lines) && continues(lines[i]) {
			i++
		}
	}
	return out, nil
}

func continues(line string) bool {
	return strings.HasSuffix(strings.TrimRight(line, " \t"), `\`)
}

// dockerRun returns the snippet of the RUN instruction on line i, whose
// arguments start at byte start, and the last line of the instruction.
func dockerRun(lines []string, i, start int) (*Snippet, int) {
	rest := lines[i][start:]
	col := start + 1
	for {
		f := dockerFlag.FindString(rest)
		if f == "" {
			break
		}
		rest, col = rest[len(f):], col+len(f)
	}
	if strings.HasPrefix(strings.TrimSpace(rest), "[") {
		last := i
		for last < len(lines) && continues(lines[last]) {
			last++
		}
		return nil, last
	}
	s := &Snippet{}
	// RUN <<EOF … EOF: the body is the script.
	if h := dockerHeredoc.FindStringSubmatch(rest); h != nil {
		body := strings.TrimSpace(rest) == h[0]
		if !body {
			s.Lines = append(s.Lines, Line{Host: i + 1, Col: col, Text: rest})
		}
		j := i + 1
		for ; j < len(lines); j++ {
			text := lines[j]
			if h[1] == "-" {
				text = strings.TrimLeft(text, "\t")
			}
			if text == h[3] {
				break
			}
			s.Lines = append(s.Lines, Line{Host: j + 1, Col: 1, Text: lines[j]})
		}
		if !body && j < len(lines) {
			s.Lines = append(s.Lines, Line{Host: j + 1, Col: 1, Text: lines[j]})
		}
		return s, j
	}
	s.Lines = append(s.Lines, Line{Host: i + 1, Col: col, Text: rest})
	j := i
	going := continues(lines[j])
	for going && j+1 < len(lines) {
		j++
		text := lines[j]
		if t := strings.TrimSpace(text); t == "" || strings.HasPrefix(t, "#") {
			// Docker drops these lines; a lone \ keeps the command going.
			s.Lines = append(s.Lines, Line{Host: j + 1, Col: 1, Text: `\`})
			continue
		}
		s.Lines = append(s.Lines, Line{Host: j + 1, Col: 1, Text: text})
		going = continues(text)
	}
	return s, j
}
