[Documentation](README.md) › Embedded shell

# Embedded shell

Much of a project's bash is not in `.sh` files: it sits in CI workflows,
Dockerfiles and Makefiles, where no linter looks. bashq finds it there and
analyses it like a script, with every rule that applies to a piece of code,
and reports each issue at its real place in the host file.

```console
$ bashq check .
.github/workflows/release.yml:42:11 warning eval runs a string built at run time as code: … [dynamic-code]
Dockerfile:12:5 error downloaded code runs unread: … [remote-code]
```

## What is analysed

| Host file | Found as | The shell code |
| --- | --- | --- |
| GitHub Actions | `.github/workflows/*.yml`, `*.yaml`; `action.yml`, `action.yaml` anywhere (composite actions) | every `run:` of `jobs.*.steps` and `runs.steps` whose shell is bash or sh |
| GitLab CI | `.gitlab-ci.yml`, `*.gitlab-ci.yml` | the `before_script`, `script` and `after_script` lists of each job (hidden `.jobs` included) and of `default:` |
| Dockerfile | `Dockerfile`, `Dockerfile.*`, `*.Dockerfile`, `Containerfile` | every `RUN` in shell form |
| Makefile | `Makefile`, `makefile`, `GNUmakefile`, `*.mk` | every recipe |

**GitHub Actions.** A step's shell is its `shell:`, else the job's
`defaults.run.shell`, else the workflow's, else bash. Steps in `pwsh`,
`powershell`, `cmd`, `python` or any other shell are left out; `bash`,
`sh`, `/usr/bin/bash` and custom forms such as `bash -e {0}` are analysed.
A `${{ … }}` expression becomes an expansion of the same length,
`${_____}`: the columns after it stay right, and rules read it as a value
that comes from elsewhere, never as a literal. So `TOKEN=${{ secrets.TOKEN }}`
is no hard-coded secret, while `eval "${{ inputs.cmd }}"` is
`dynamic-code`, an injection GitHub warns about too.

**GitLab CI.** The items of a list are joined, one per line, at their own
lines; nested lists and `*aliases` are flattened (an aliased item is reported
at its anchor). Items on one line (`script: [a, b]`) are joined with `; `.

**Dockerfile.** `\` continuations are kept, and the comment and blank
lines inside a continuation, which Docker drops, are dropped. Flags
(`RUN --mount=… cmd`) are skipped. `RUN <<EOF … EOF` runs its body, which
is analysed; a heredoc given to a command (`RUN cat <<EOF > /etc/motd`) is
text. `RUN ["…"]` (exec form) is not shell. A `SHELL` instruction sets the
shell of the RUN instructions after it, in its stage: `pwsh` or `cmd`
leaves them out. A Dockerfile whose `# escape=` directive is a backtick
(Windows images) is left out.

**Makefile.** A recipe is the tab-indented lines after a rule line
(`target: prerequisites`), and the text after `;` on the rule line. Make
drops the tab and the `@`, `-` and `+` prefixes of each line, and so does
bashq; `$$` becomes `$`; a make expansion (`$(VAR)`, `${VAR}`,
`$(shell …)`, `$@`, `$<`) becomes an expansion of the same length. Blank
lines, comment lines and conditionals (`ifeq` … `endif`) between recipe
lines do not end the recipe; `define … endef` blocks are skipped.

## Where issues are reported

Each piece of code is a *unit*, analysed as a script of its own, and its
issues carry the host file's path, line and column. The function of an
issue, which the [baseline](baseline.md) keys on, is the unit's name, so
that the key does not move when lines are added elsewhere in the host:

| Host | Unit | Example |
| --- | --- | --- |
| GitHub Actions | `jobs.<job>.steps[<id, else name, else index from 0>]`, `runs.steps[…]` | `jobs.test.steps[build]` |
| GitLab CI | `<job>.<list>` | `test.script`, `default.before_script` |
| Dockerfile | `<stage>/RUN#<rank in the stage>`; the stage is its `AS` name, else `stage<N>` from 0 | `build/RUN#2` |
| Makefile | the first target of the rule; a second recipe of the same name is `#2` | `install`, `%.o` |

A function declared in a unit is `<unit>/<name>`: `jobs.test.steps[0]/retry`.
In `bashq metrics`, units are listed as `<host>#<unit>`.

Duplicated code is found across units and scripts alike: the same 15
commands in two workflow steps are reported, at the later one, naming the
earlier.

[ShellCheck](../rules/shellcheck/README.md) runs on the units too, as bash, and its
findings are reported at the host's lines.

## Rules that do not apply

A unit is a piece of a host file, not a script. These rules are skipped on
units, because they are about a whole file, about how a script starts,
about libraries, or about the layout of the text, which follows the host's
conventions (YAML indentation, Dockerfile continuations):

`strict-mode` (CI runners start bash with `-e` and `-o pipefail`; Make and
Docker use `sh -c`, where a failing command fails the step already),
`file-length`, `functions-per-file`, `file-comment`, `file-extension`,
`shebang-style`, `setuid`, `main-function`, `final-newline`,
`missing-usage`, `library-side-effects`, `exit-in-library`, `formatting`,
`indentation`, `line-length`, `trailing-whitespace`, `then-do-same-line`,
`functions-first`, `global-variables`, `missing-readonly`,
`duplicate-function`.

Every other rule applies.

## Turning it off

```yaml
embedded:
  enabled: false
```

Directories then yield scripts only. A host file named on the command line
(`bashq check Dockerfile`) is still analysed. To leave out some host files
only, use [`exclude`](configuration.md#exclude): `exclude: [Makefile]`.

## Limitations

- **Make runs each line of a recipe in a shell of its own**, unless the
  Makefile says `.ONESHELL:`. bashq reads a recipe as one script, so a
  variable set on one line and read on the next looks fine to it, while
  Make would lose it.
- **Columns**: they are exact except after a `$$` in a Makefile (one column
  less per `$$` before it on the line), for the second item of a GitLab
  flow list, and in a folded YAML scalar (`run: >`), whose lines are
  joined and reported on its first line.
- **Dockerfile units are named by rank** in their stage: adding a `RUN`
  before another renames it in the baseline.
- **GitLab `include:`** files and **reusable GitHub workflows** from other
  repositories are not followed: only the files in the project are read.
- ShellCheck reads every unit as bash, even a Dockerfile's `/bin/sh` RUN.
