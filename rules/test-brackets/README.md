[Documentation](../../docs/README.md) › [Rules](../README.md) › `test-brackets`

# test-brackets

| Reports | Default |
| --- | --- |
| [ … ] or test in a bash script instead of [[ … ]] | on, note |

## Why is this an issue?

A `[ … ]` or `test …` in a script whose shell has `[[ … ]]`. `[` is a
command: its operands are split into words and their globs expanded before
it sees them, so `[ -n $x ]` is true when `$x` is empty, and fails when
`$x` holds a space or a glob. `[[ … ]]` is syntax: it does neither, and it
knows `&&`, `||`, pattern `==` and `=~`, which `[` does not.

### Noncompliant code example

```bash
#!/usr/bin/env bash
x="$1"
if [ -n $x ]; then
  echo set
else
  echo empty
fi
```

An empty value is found set: `$x` expands to no word at all, and `[ -n ]`
tests that the word `-n` is not empty. A value with a space breaks the
test: `[ -n two words ]` fails with `binary operator expected`, and the
script prints `empty`.

```text
backup.sh:3:4 note [ in a bash script: use [[ … ]], which does not split words nor expand globs [test-brackets]
```

## How to fix it

Write `[[ … ]]`; replace `-a` and `-o` with `&&` and `||` inside it.

### Compliant solution

```bash
#!/usr/bin/env bash
x="$1"
if [[ -n $x ]]; then
  echo set
else
  echo empty
fi
```

An empty value prints `empty`, and `two words` prints `set`, with no error.

`[` expands a glob in its operands; `[[` compares the text. With `a.log`
and `b.log` in the directory and `$1` set to `*.log`, `[ $1 = "*.log" ]`
gets both names, fails with `too many arguments` and status 2, while
`[[ $1 = "*.log" ]]` is true.

`[[` knows `&&`, `||`, a pattern after `==` and a regular expression after
`=~`; `[` fails on them or compares plain text:

- `[[ -n a && -z "" ]]` is true; `[ -n a && -z "" ]` fails with
  ``missing `]'`` and status 2, since `&&` ends the `[` command;
- `[[ backup.tgz == *.tgz ]]` is true; `[ backup.tgz == "*.tgz" ]`
  compares the text `*.tgz` and is false;
- `[[ v1.2 =~ ^v[0-9]+ ]]` is true; `[ v1.2 =~ "^v[0-9]+" ]` fails with
  `binary operator expected` and status 2.

## What bashq reports

`[ … ]` and `test …`, such as `test -n "$1"`:

```text
t.sh:2:1 note test in a bash script: use [[ … ]], which does not split words nor expand globs [test-brackets]
```

in a script that has `[[ … ]]`: its shebang names bash, ksh, zsh or mksh
(`#!/bin/bash`, `#!/usr/bin/env bash`, `#!/usr/bin/env -S bash -e`,
`#!/bin/ksh`, `#!/usr/bin/zsh`, `#!/bin/mksh`), or, without a shebang, its
name ends in `.bash`.

## What is not reported

A `#!/bin/sh` or `#!/bin/dash` script: `[[` is not POSIX. Nor a `.sh` file
without a shebang, which may be a POSIX library.

dash, a POSIX sh, has no `[[`: it looks for a command of that name, finds
none, and exits with status 127.

## Resources

- [Bash manual: conditional constructs, `[[ … ]]`](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
  and [conditional expressions](https://www.gnu.org/software/bash/manual/bash.html#Bash-Conditional-Expressions)
- [BashFAQ/031: what is the difference between `test`, `[` and `[[`?](https://mywiki.wooledge.org/BashFAQ/031)
- [POSIX: `test`](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/test.html)
