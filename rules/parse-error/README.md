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

The `if` is never closed:

```bash file=deploy.sh
#!/usr/bin/env bash
deploy() {
  if [[ -n "$1" ]]; then
    rm -rf /tmp/build
}
deploy "$@"
```

bashq reports the position of the error, and bash rejects the file at the
same line:

```console
$ bashq check --rule parse-error deploy.sh
deploy.sh:5:1 error `}` can only be used to close a block [parse-error]

✗ 1 issue: parse-error 1 (1 file, 0 functions)
$ bash -n deploy.sh 2>&1; echo "exit status: $?"
deploy.sh: line 5: syntax error near unexpected token `}'
…
exit status: 2
$ bash deploy.sh release >/dev/null 2>&1; echo "exit status: $?"
exit status: 2
```

The file is not measured: no function, and none of the findings of the
other rules, here `hardcoded-tmp` on `/tmp/build`:

```console
$ bashq check --shellcheck never --format json deploy.sh | grep -E '"(functions|rule)"'
  "functions": 0,
      "rule": "parse-error",
```

## How to fix it

Fix the syntax at the position the finding gives; `bash -n file` checks a
file without running it.

### Compliant solution

```bash file=deploy.sh
#!/usr/bin/env bash
deploy() {
  if [[ -n "$1" ]]; then
    rm -rf /tmp/build
  fi
}
deploy "$@"
```

```console
$ bashq check --rule parse-error deploy.sh
✓ No issues (1 file, 1 function)
$ bash -n deploy.sh; echo "exit status: $?"
exit status: 0
$ bashq check --shellcheck never --format json deploy.sh | grep -E '"(functions|rule)"'
  "functions": 1,
      "rule": "file-comment",
      "rule": "strict-mode",
      "rule": "hardcoded-tmp",
```

## What bashq reports

Any file bashq cannot parse as bash. The check fails until it is fixed:
neither a [baseline](../../docs/baseline.md) nor a [disable comment](../../docs/disable.md)
can tolerate a parse error. `bashq baseline` does not record it, and a
comment that tries to turn it off is itself a finding:

```bash file=deploy.sh
#!/usr/bin/env bash
deploy() {
  if [[ -n "$1" ]]; then
    rm -rf /tmp/build
# bashq-disable-next-line parse-error -- generated
}
deploy "$@"
```

```console
$ bashq baseline --shellcheck never --baseline baseline.tsv deploy.sh >/dev/null; grep -c parse-error baseline.tsv
0
$ bashq check --shellcheck never --baseline baseline.tsv deploy.sh; echo "exit status: $?"
deploy.sh:5 error bashq-disable-next-line turns off parse-error, which no comment can turn off: remove it [disable-directive]
deploy.sh:6:1 error `}` can only be used to close a block [parse-error]

✗ 2 issues: disable-directive 1, parse-error 1 (1 file, 0 functions)
exit status: 1
```

bashq parses every file as bash, `#!/bin/sh` scripts included: bash parses
what POSIX sh does. It does not parse zsh, whose syntax bash rejects too:

```bash file=list.sh
#!/usr/bin/env zsh
for f (*.txt) print -r -- $f
```

```console
$ bashq check --rule parse-error list.sh
list.sh:2:1 error `for foo` must be followed by `in`, `do`, `;`, or a newline [parse-error]

✗ 1 issue: parse-error 1 (1 file, 0 functions)
$ bash -n list.sh 2>&1; echo "exit status: $?"
list.sh: line 2: syntax error near unexpected token `('
…
exit status: 2
```

```console requires=zsh
$ zsh -n list.sh; echo "exit status: $?"
exit status: 0
```

## What is not reported

A POSIX sh script, which parses as sh and as bash, and runs the same:

```bash file=posix
#!/bin/sh
for f in "$@"; do
  case "$f" in
    *.txt) printf '%s\n' "$(basename "$f")" ;;
  esac
done
```

```console
$ bashq check --rule parse-error posix
✓ No issues (1 file, 0 functions)
$ bash -n posix; echo "exit status: $?"
exit status: 0
$ bash posix notes/todo.txt
todo.txt
```

```console requires=dash
$ dash -n posix; echo "exit status: $?"
exit status: 0
$ dash posix notes/todo.txt
todo.txt
```

Nor bash syntax in a `#!/bin/sh` script, which bashq parses as bash
(ShellCheck reports what sh lacks, as [`shellcheck`](../shellcheck/README.md)
findings):

```console
$ printf '#!/bin/sh\nif [[ -n "$1" ]]; then echo "$1"; fi\n' >posix
$ bashq check --rule parse-error posix
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin):
  `-n` reads commands without running them.
- [POSIX: Shell Command Language](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html)
