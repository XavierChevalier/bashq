[Documentation](../../docs/README.md) › [Rules](../README.md) › `undefined-function`

# undefined-function

| Reports | Default |
| --- | --- |
| a function is called that no file defines | on |

## Why is this an issue?

A function in a namespace, `deploy::switch`, is called, and no file
defines it. Bash finds out only when it runs the line: the call fails with
`command not found` (status 127), often in a branch that rarely runs, after
a rename or with a typo. ShellCheck reads one file at a time and cannot see
it; bashq reads every file of the run.

### Noncompliant code example

`project/lib/deploy.sh`:

```bash
deploy::switch() {
  echo "switched to $1"
}
```

`project/bin/deploy`:

```bash
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/../lib/deploy.sh"
echo "uploaded"
if [[ ${1:-} == --switch ]]; then
  deploy::swtich v2
fi
echo "done"
```

The script runs fine until the branch that calls the misspelt name. With
`--switch`, the call fails with `deploy::swtich: command not found`, status
127, and the script goes on as if it had switched: it prints `done` and
exits with status 0.

```text
project/bin/deploy:5:3 warning deploy::swtich is not defined in any file: the call fails with command not found; did you mean deploy::switch? [undefined-function]
```

## How to fix it

Correct the name, or define the function. A hook that the scripts using a
library may define or not: call it only when it exists.

### Compliant solution

```bash
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/../lib/deploy.sh"
echo "uploaded"
if [[ ${1:-} == --switch ]]; then
  deploy::switch v2
fi
if declare -F deploy::post_hook >/dev/null; then
  deploy::post_hook
fi
echo "done"
```

`--switch` switches now. The hook runs when a caller defines it, and is
skipped otherwise.

## What bashq reports

Only names with `::` are checked: no program on the PATH is named so, so
the name can only be a function's.

A call is reported when:

- no analysed file defines a function of that name: at the top level, in
  a branch, in another function, in any file, sourced by the caller or not;
- the namespace is the project's: an analysed file defines a function
  `deploy::…` (for `a::b::c`, `a::b::…`). The API of a library left out of
  the run is not, so a test that calls bashx's `test::cases` or
  `mock::calls` without `bashx.sh` in the run is not reported.

The suggestion is the function of the same namespace one or two edits away
(Levenshtein), when there is one; among several, a swap of two letters
counts as one edit (`log::wran`: `log::warn`, not `log::run`).

Besides a command, bashq reads as calls:

| Where | Example |
| --- | --- |
| the action of a `trap` | `trap 'rm -f "$tmp"; deploy::cleanup' EXIT` |
| the code of an `eval` | `eval 'deploy::setup'` |
| an argument that a function of the project runs as a command: it runs `"$1"`, `"$2"`…, or `"$@"` after a fixed number of `shift` at the top of its body | `retry 3 deploy::fetch`, with `retry() { local n=$1; shift; …; "$@"; }` |

Bash runs each of them as a command, and here fails on each with
`command not found`; bashq reports the three:

```bash
#!/usr/bin/env bash
deploy::fetch() { echo "fetched"; }
retry() {
  local n=$1
  shift
  "$@"
}
trap 'deploy::cleanup' EXIT
eval 'deploy::setup'
retry 3 deploy::fecth
```

## What is not reported

- a name built at run time: `"deploy::$action"`, `deploy::"$step"`;
- a name written anywhere else in the analysed code, other than as the
  command: in a check that it exists
  (`declare -F deploy::hook >/dev/null && deploy::hook`, `type -t`,
  `command -v`), an argument (`mock deploy::fetch`,
  `register deploy::build`), a string, a heredoc, an
  `alias deploy::log=…`. That code may define the function, or call it
  only when it exists;
- a name that a string defines at run time:
  `eval "config::get_${key}() { …; }"` defines every `config::get_…`;
- the calls of a file that may load functions bashq does not see: it, or
  a file it sources (transitively), sources a path that is not an analysed
  file (`source "$HOME/.deployrc"`, `. /etc/os-release`, `source "$f"`,
  `source <( … )`), or evals the output of a command
  (`eval "$(tool init bash)"`); and the calls of a library (no shebang)
  that only such files source, since it runs in their shell. A test file
  that sources a test framework left out of the run is such a file, and so
  is a helper library only tests source; a library that a script sources
  too is still checked. A sourced path is matched on its literal end
  (`"$(dirname "$0")/../lib/log.sh"` is `lib/log.sh`), and `source "$0"`
  is the script itself;
- anything, in a project that defines `command_not_found_handle`: it runs
  instead of the error.

A string that defines functions at run time: `config::get_port` runs, and
prints `port value`.

```bash
#!/usr/bin/env bash
config::load() { :; }
for key in host port; do
  eval "config::get_${key}() { echo \"${key} value\"; }"
done
config::get_port
```

`command_not_found_handle` runs in place of the error: this script prints
`handled: deploy::missing`, and exits with status 0.

```bash
#!/usr/bin/env bash
deploy::run() { :; }
command_not_found_handle() { echo "handled: $1"; return 0; }
deploy::missing
```

Analyse the whole project in one run (`bashq check .`): a function defined
only in a file left out looks undefined.

## Resources

- [Bash manual: Command Search and Execution](https://www.gnu.org/software/bash/manual/bash.html#Command-Search-and-Execution):
  status 127 and `command_not_found_handle`.
