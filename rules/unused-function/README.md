[Documentation](../../docs/README.md) › [Rules](../README.md) › `unused-function`

# unused-function

| Reports | Default |
| --- | --- |
| a function is never called, in any file | on |

## Why is this an issue?

A function that no file calls never runs. It still misleads: a reader
assumes it matters, reads it, keeps it working through changes, and it
rots unnoticed, since no run ever tests it.

### Noncompliant code example

A script, `project/run.sh`, and the library it sources,
`project/lib/net.sh`:

```bash
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"
fetch https://example.org
```

```bash
# Network helpers.
fetch() {
  echo "fetch $1"
}
fetch_retry() {
  fetch "$1" || fetch "$1"
}
```

The script prints `fetch https://example.org`: `fetch_retry` never runs.
bashq reports it:

```text
project/lib/net.sh:5:1 warning fetch_retry is never called, in any file: remove it [unused-function]
```

## How to fix it

Delete the function. Version control keeps it.

### Compliant solution

```bash
# Network helpers.
fetch() {
  echo "fetch $1"
}
```

Removing it changes nothing: the script prints the same line.

## What bashq reports

A function that no file analysed in the same run names, in its own file
or any other. A use inside the function itself (recursion) does not count,
nor does a comment:

```bash
#!/usr/bin/env bash
# countdown() was the old loop.
countdown() {
  (( $1 > 0 )) || return 0
  countdown $(( $1 - 1 ))
}
```

```text
recursion.sh:3:1 warning countdown is never called, in any file: remove it [unused-function]
```

Analyse the whole project in one run (`bashq check .`): a function called
only from a file left out looks unused. Here `split/common.sh` defines
`log`, and `split/deploy.sh` sources it and calls it:

```bash
#!/usr/bin/env bash
log() {
  echo "deploy: $*"
}
```

```bash
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"
log "done"
```

Checked alone, `split/common.sh` gets a finding, though `split/deploy.sh`
runs `log` and prints `deploy: done`:

```text
split/common.sh:2:1 warning log is never called, in any file: remove it [unused-function]
```

Checked together, the two files give no finding.

## What is not reported

Any word of the code that names the function counts as a use, not only a
call, since bash can run a function from a word that does not look like a
call. A `trap '…'` string runs it:

```bash
#!/usr/bin/env bash
cleanup() {
  touch cleaned
}
trap 'cleanup; echo done' EXIT
```

On exit, the trap runs `cleanup`, which creates `cleaned`, then prints
`done`.

A callback passed as an argument (`with_retry ping_host`) is run by the
function it is passed to:

```bash
#!/usr/bin/env bash
ping_host() {
  echo "ping $1"
}
with_retry() {
  "$@" || "$@"
}
with_retry ping_host example.org
```

`with_retry` runs `ping_host`, which prints `ping example.org`.

`export -f f` lets a `bash -c f` run it:

```bash
#!/usr/bin/env bash
work() {
  echo "work $1"
}
export -f work
printf '%s\n' a b | xargs -n1 bash -c 'work "$1"' _
```

Each `bash -c` finds `work` in its environment and prints `work a`, then
`work b`.

`complete -F _comp` counts too: bash calls the function in an interactive
shell, on <kbd>Tab</kbd> (not shown: the examples here do not run
interactively). Even a word that cannot call the function counts:
`xargs -n1 f` and `timeout 5 f` run a program named `f`, never the
function, exported or not. bashq stays silent, though each of them fails
with status 127, command not found (the messages vary with the
coreutils):

```bash
#!/usr/bin/env bash
work() {
  echo "work $1"
}
export -f work
echo a | xargs -n1 work
timeout 5 work a
```

`main "$@"` at the bottom of a script is a call like any other:

```bash
#!/usr/bin/env bash
main() {
  echo "main $#"
}
main "$@"
```

The rule stays silent where it cannot be sure. On a file that runs a
command whose name is built at run time (`"$cmd"`, `$1`, `"cmd_${action}"`,
`eval "$x"`), and on the files it sources, any of their functions may be
the one called:

```bash
#!/usr/bin/env bash
cmd_start() {
  echo started
}
cmd_stop() {
  echo stopped
}
"cmd_$1"
```

`dispatch.sh stop` runs `cmd_stop`, which prints `stopped`.

On a library (a file without a shebang) that no analysed file sources,
its functions are an API for scripts bashq does not see, as in
`api/strings.sh`:

```bash
# String helpers, for scripts of other projects.
strings::upper() {
  tr '[:lower:]' '[:upper:]' <<<"$1"
}
```

In a [bashx](https://github.com/XavierChevalier/bashx) test file
(`*.test.sh`), the cases (`test_*`) and the hooks `before_all`,
`before_each` and `after_each` are not reported: bashx runs them.

```bash
#!/usr/bin/env bash
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
before_all() { echo before_all >>"${RAN}"; }
before_each() { echo before_each >>"${RAN}"; }
after_each() { echo after_each >>"${RAN}"; }
test_should_add() {
  echo test_should_add >>"${RAN}"
  assert "$(( 2 + 3 ))" == 5
}
```

bashx runs the hooks around the case, in this order: `before_all`,
`before_each`, `test_should_add`, `after_each`; the file exits with
status 0.

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions).
- [Bash manual: `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap)
  and [`complete`](https://www.gnu.org/software/bash/manual/bash.html#index-complete).
