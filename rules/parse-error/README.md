[Documentation](../../docs/README.md) › [Rules](../README.md) › `parse-error`

# parse-error

| Reports | Default |
| --- | --- |
| a file is not valid bash | always |

## Why is this an issue?

bash reads a compound command, a function among them, whole before it
runs it: a script that is not valid bash stops with status 2 when bash
reaches the error, and the function with the error never runs at all. bashq cannot
measure or check what it cannot parse either: the rest of its findings on
that file would be missing without a word.

### Noncompliant code example

The `if` of `deploy.sh` is never closed:

```bash
#!/usr/bin/env bash
deploy() {
  if [[ -n "$1" ]]; then
    rm -rf /tmp/build
}
deploy "$@"
```

bashq reports the position of the error:

```text
deploy.sh:5:1 error `}` can only be used to close a block [parse-error]
```

and bash rejects the file at the same line: `bash -n deploy.sh` fails with
status 2 and `syntax error near unexpected token` on line 5, and
`bash deploy.sh release` stops with status 2 without running `deploy`.

The file is not measured: no function, and none of the findings of the
other rules, here `hardcoded-tmp` on `/tmp/build`; the only finding on
the file is the parse error.

## How to fix it

Fix the syntax at the position the finding gives; `bash -n file` checks a
file without running it.

### Compliant solution

```bash
#!/usr/bin/env bash
deploy() {
  if [[ -n "$1" ]]; then
    rm -rf /tmp/build
  fi
}
deploy "$@"
```

`bash -n deploy.sh` exits with status 0, and bashq measures the file: one
function, and the findings of the other rules (`file-comment`,
`strict-mode`, `hardcoded-tmp`).

## What bashq reports

Any file bashq cannot parse as bash. The check fails until it is fixed:
neither a [baseline](../../docs/baseline.md) nor a [disable comment](../../docs/disable.md)
can tolerate a parse error. `bashq baseline` does not record it, and a
comment that tries to turn it off is itself a finding:

```bash
#!/usr/bin/env bash
deploy() {
  if [[ -n "$1" ]]; then
    rm -rf /tmp/build
# bashq-disable-next-line parse-error -- generated
}
deploy "$@"
```

```text
deploy.sh:5 error bashq-disable-next-line turns off parse-error, which no comment can turn off: remove it [disable-directive]
deploy.sh:6:1 error `}` can only be used to close a block [parse-error]
```

The check fails with status 1, with a baseline or without.

bashq parses every file as bash, `#!/bin/sh` scripts included: bash parses
what POSIX sh does. It does not parse zsh, whose syntax bash rejects too;
`list.sh`:

```bash
#!/usr/bin/env zsh
for f (*.txt) print -r -- $f
```

```text
list.sh:2:1 error `for foo` must be followed by `in`, `do`, `;`, or a newline [parse-error]
```

`bash -n list.sh` fails with status 2 at line 2, near the `(`, while
`zsh -n list.sh` accepts it.

## What is not reported

A POSIX sh script, `posix`, which parses as sh and as bash, and runs the
same:

```bash
#!/bin/sh
for f in "$@"; do
  case "$f" in
    *.txt) printf '%s\n' "$(basename "$f")" ;;
  esac
done
```

`bash -n` and `dash -n` both accept it, and `bash posix notes/todo.txt`
and `dash posix notes/todo.txt` both print `todo.txt`.

Nor bash syntax in a `#!/bin/sh` script, which bashq parses as bash
(ShellCheck reports what sh lacks, as [`shellcheck`](../shellcheck/README.md)
findings), such as `if [[ -n "$1" ]]; then echo "$1"; fi`.

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin):
  `-n` reads commands without running them.
- [POSIX: Shell Command Language](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html)
