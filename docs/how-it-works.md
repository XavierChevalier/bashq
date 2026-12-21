[Documentation](README.md) › How it works

# How it works

```text
paths ─▶ discover ─▶ parse (mvdan/sh) ─┬─▶ metrics ─┐
                      in parallel      ├─▶ inspect ─┤
                                       └─▶ dup ─────┼─▶ rules ─▶ baseline ─▶ report
                                       shellcheck ──┘
```

1. **Discover** (`internal/discover`): walk the paths, keep `.sh` and
   `.bash` files and files with a sh or bash shebang, and drop the excluded
   globs. With `embedded`, keep CI workflows, Dockerfiles and Makefiles
   too: `internal/embedded` extracts their shell code as snippets that keep
   the host's line numbers ([Embedded shell](embedded.md)).
2. **Parse** each file with [mvdan.cc/sh/v3/syntax](https://pkg.go.dev/mvdan.cc/sh/v3/syntax),
   the parser of shfmt, in bash mode with comments kept. Files are parsed
   in parallel, one worker per CPU.
3. **Measure** (`metrics`): one walk of the syntax tree per function. The
   walker carries the nesting level and records each increment with its
   position, which is what `bashq explain` prints, and the loops whose
   condition never ends them. The width of each line is read on the text.
4. **Inspect** (`internal/check`): the rules that read more than measures
   walk the syntax tree and the comments, once the settings are known, in
   parallel. Each family of rules lives in its own `rules_<family>.go` and
   registers its checks: one per file (a check of one script) or one per
   run (a check of every script at once: a function defined in one file
   and never called in any, two files defining the same function). They
   yield candidate findings, that the settings then filter.
5. **Find duplicates** (`dup`): print every simple command back in canonical
   form, hash windows of consecutive units, then extend each match as far as
   both copies stay equal ([details](metrics.md#duplicated-lines)).
6. **ShellCheck** (`internal/check`): `shellcheck --format=json1
   --external-sources` on each file, one process per CPU at a time. A file's
   findings depend on it and on what it sources, not on the files next to it.
   Each comment becomes a finding attributed to the function around its line.
   What ShellCheck said of a script is [cached](#the-shellcheck-cache).
7. **Rules and baseline** (`internal/check`): compare the measures and the
   candidates with the thresholds, then the findings with the baseline.
8. **Report** (`internal/report`): text, JSON, SARIF, Sonar, GitHub,
   Prometheus.

Nothing runs but ShellCheck. bashq never executes the scripts it reads.

## The ShellCheck cache

ShellCheck takes most of the time of a run, so bashq keeps what it said of
each script in the user's cache directory (`~/.cache/bashq/shellcheck` on
Linux, `~/Library/Caches/bashq/shellcheck` on macOS). An entry is named after
a hash of all that its content depends on:

- the version of ShellCheck, `shellcheck.severity`, `shellcheck.args`, the
  files these name, and `SHELLCHECK_OPTS`;
- the `.shellcheckrc` files of the script's directory, of its parents and of
  the user;
- the path and the text of the script, and of every file it may source, or
  that one of them may source.

Change one of them and ShellCheck reads the script again, with those that
source it. An entry no run has read for 30 days is deleted. `--no-cache`
neither reads nor writes the cache.

## Why a syntax tree

A line-based tool has to guess. Is `if` inside a string? Is this `}` the end
of the function or of a `${var}`? Is this line part of a heredoc, or of a
multi-line awk program in single quotes? Every guess is a false positive
for someone. The tree answers all of these exactly: a heredoc is a node, an
argument is a word, and a `case` pattern is not a command.

mvdan/sh is the parser shfmt uses on millions of scripts. It parses bash,
POSIX sh, mksh and bats. bashq uses bash mode, which accepts POSIX scripts.

## The Go API

The measures are a library. `metrics` and `dup` have no dependency on the
command line.

```go
import (
	"fmt"
	"os"

	"github.com/XavierChevalier/bashq/metrics"
)

func main() {
	src, _ := os.ReadFile("deploy.sh")
	file, err := metrics.Analyze("deploy.sh", src)
	if err != nil {
		panic(err) // a syntax error, with its position
	}
	for _, fn := range file.Functions {
		fmt.Printf("%s: cognitive %d, cyclomatic %d, %d lines\n",
			fn.Name, fn.Cognitive, fn.Cyclomatic, fn.Lines)
		for _, inc := range fn.Increments {
			fmt.Printf("  line %d: %s\n", inc.Line, inc)
		}
	}
}
```

| Package | Gives |
| --- | --- |
| [`metrics`](../metrics) | `Analyze(path, src)`, `Parse`, `Measure(path, src, tree)`; `File` (line counts, functions, top level) and `Function` (measures and increments) |
| [`dup`](../dup) | `Find(sources, Options)` → duplicated `Block`s; `DuplicatedLines(blocks)` per file |

The packages under `internal/` (discovery, configuration, rules, baseline,
reports) are the command line's. Their API may change in any release.
