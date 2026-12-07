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

A script and the library it sources:

```bash file=project/run.sh
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"
fetch https://example.org
```

```bash file=project/lib/net.sh
# Network helpers.
fetch() {
  echo "fetch $1"
}
fetch_retry() {
  fetch "$1" || fetch "$1"
}
```

```console
$ bashq check --rule unused-function project
project/lib/net.sh:5:1 warning fetch_retry is never called, in any file: remove it [unused-function]

✗ 1 issue: unused-function 1 (2 files, 2 functions)
$ bash project/run.sh
fetch https://example.org
```

## How to fix it

Delete the function. Version control keeps it.

### Compliant solution

```bash file=project/lib/net.sh
# Network helpers.
fetch() {
  echo "fetch $1"
}
```

Removing it changes nothing:

```console
$ bashq check --rule unused-function project
✓ No issues (2 files, 1 function)
$ bash project/run.sh
fetch https://example.org
```

## What bashq reports

A function that no file analysed in the same run names, in its own file
or any other. A use inside the function itself (recursion) does not count,
nor does a comment:

```bash file=recursion.sh
#!/usr/bin/env bash
# countdown() was the old loop.
countdown() {
  (( $1 > 0 )) || return 0
  countdown $(( $1 - 1 ))
}
```

```console
$ bashq check --rule unused-function recursion.sh
recursion.sh:3:1 warning countdown is never called, in any file: remove it [unused-function]

✗ 1 issue: unused-function 1 (1 file, 1 function)
```

Analyse the whole project in one run (`bashq check .`): a function called
only from a file left out looks unused.

```bash file=split/common.sh
#!/usr/bin/env bash
log() {
  echo "deploy: $*"
}
```

```bash file=split/deploy.sh
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"
log "done"
```

```console
$ bashq check --rule unused-function split/common.sh
split/common.sh:2:1 warning log is never called, in any file: remove it [unused-function]

✗ 1 issue: unused-function 1 (1 file, 1 function)
$ bashq check --rule unused-function split/common.sh split/deploy.sh
✓ No issues (2 files, 1 function)
$ bash split/deploy.sh
deploy: done
```

## What is not reported

Any word of the code that names the function counts as a use, not only a
call, since bash can run a function from a word that does not look like a
call. A `trap '…'` string runs it:

```bash file=trap.sh
#!/usr/bin/env bash
cleanup() {
  touch cleaned
}
trap 'cleanup; echo done' EXIT
```

```console
$ bashq check --rule unused-function trap.sh
✓ No issues (1 file, 1 function)
$ bash trap.sh && ls cleaned
done
cleaned
```

A callback passed as an argument (`with_retry ping_host`) is run by the
function it is passed to:

```bash file=callback.sh
#!/usr/bin/env bash
ping_host() {
  echo "ping $1"
}
with_retry() {
  "$@" || "$@"
}
with_retry ping_host example.org
```

```console
$ bashq check --rule unused-function callback.sh
✓ No issues (1 file, 2 functions)
$ bash callback.sh
ping example.org
```

`export -f f` lets a `bash -c f` run it:

```bash file=exported.sh
#!/usr/bin/env bash
work() {
  echo "work $1"
}
export -f work
printf '%s\n' a b | xargs -n1 bash -c 'work "$1"' _
```

```console
$ bashq check --rule unused-function exported.sh
✓ No issues (1 file, 1 function)
$ bash exported.sh
work a
work b
```

`complete -F _comp` counts too: bash calls the function in an interactive
shell, on <kbd>Tab</kbd> (not shown: the examples here do not run
interactively). Even a word that cannot call the function counts:
`xargs -n1 f` and `timeout 5 f` run a program named `f`, never the
function, exported or not. bashq stays silent, though the script fails
(127: command not found; the messages vary with the coreutils):

```bash file=program.sh
#!/usr/bin/env bash
work() {
  echo "work $1"
}
export -f work
echo a | xargs -n1 work
timeout 5 work a
```

```console
$ bashq check --rule unused-function program.sh
✓ No issues (1 file, 1 function)
$ bash -c 'work() { echo "work $1"; }; export -f work; echo a | xargs -n1 work' 2>/dev/null; echo "exit status: $?"
exit status: 127
$ bash -c 'work() { echo "work $1"; }; export -f work; timeout 5 work a' 2>/dev/null; echo "exit status: $?"
exit status: 127
```

`main "$@"` at the bottom of a script is a call like any other:

```bash file=main.sh
#!/usr/bin/env bash
main() {
  echo "main $#"
}
main "$@"
```

```console
$ bashq check --rule unused-function main.sh
✓ No issues (1 file, 1 function)
```

The rule stays silent where it cannot be sure. On a file that runs a
command whose name is built at run time (`"$cmd"`, `$1`, `"cmd_${action}"`,
`eval "$x"`), and on the files it sources, any of their functions may be
the one called:

```bash file=dispatch.sh
#!/usr/bin/env bash
cmd_start() {
  echo started
}
cmd_stop() {
  echo stopped
}
"cmd_$1"
```

```console
$ bashq check --rule unused-function dispatch.sh
✓ No issues (1 file, 2 functions)
$ bash dispatch.sh stop
stopped
```

On a library (a file without a shebang) that no analysed file sources,
its functions are an API for scripts bashq does not see:

```bash file=api/strings.sh
# String helpers, for scripts of other projects.
strings::upper() {
  tr '[:lower:]' '[:upper:]' <<<"$1"
}
```

```console
$ bashq check --rule unused-function api/strings.sh
✓ No issues (1 file, 1 function)
```

In a [bashx](https://github.com/XavierChevalier/bashx) test file
(`*.test.sh`), the cases (`test_*`) and the hooks `before_all`,
`before_each` and `after_each` are not reported: bashx runs them.

```bash file=calc.test.sh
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

```console
$ bashq check --rule unused-function calc.test.sh
✓ No issues (1 file, 4 functions)
```

bashx runs the hooks around the case:

```console requires=bashx
$ RAN="$PWD/ran" bash calc.test.sh >/dev/null; echo "exit status: $?"; cat ran
exit status: 0
before_all
before_each
test_should_add
after_each
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions).
- [Bash manual: `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap)
  and [`complete`](https://www.gnu.org/software/bash/manual/bash.html#index-complete).
