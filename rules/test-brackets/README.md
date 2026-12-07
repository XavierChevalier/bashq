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

```bash file=backup.sh
#!/usr/bin/env bash
x="$1"
if [ -n $x ]; then
  echo set
else
  echo empty
fi
```

An empty value is found set (`[ -n ]` tests that the word `-n` is not
empty), and a value with a space breaks the test:

```console
$ bashq check --rule test-brackets backup.sh
backup.sh:3:4 note [ in a bash script: use [[ … ]], which does not split words nor expand globs [test-brackets]

✗ 1 issue: test-brackets 1 (1 file, 0 functions)
$ bash backup.sh ""
set
$ bash backup.sh "two words"
backup.sh: line 3: [: two: binary operator expected
empty
```

## How to fix it

Write `[[ … ]]`; replace `-a` and `-o` with `&&` and `||` inside it.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
x="$1"
if [[ -n $x ]]; then
  echo set
else
  echo empty
fi
```

```console
$ bashq check --rule test-brackets backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh ""
empty
$ bash backup.sh "two words"
set
```

`[` expands a glob in its operands; `[[` compares the text:

```console
$ touch a.log b.log
$ bash -c '[ $1 = "*.log" ]' _ '*.log'; echo "exit status: $?"
_: line 1: [: too many arguments
exit status: 2
$ bash -c '[[ $1 = "*.log" ]]' _ '*.log'; echo "exit status: $?"
exit status: 0
```

`[[` knows `&&`, `||`, a pattern after `==` and a regular expression after
`=~`; `[` fails on them or compares plain text:

```console
$ bash -c '[[ -n a && -z "" ]] && [[ -z a || -n b ]]'; echo "exit status: $?"
exit status: 0
$ bash -c '[ -n a && -z "" ]'; echo "exit status: $?"
bash: line 1: [: missing `]'
exit status: 2
$ bash -c '[[ backup.tgz == *.tgz ]]'; echo "exit status: $?"
exit status: 0
$ bash -c '[ backup.tgz == "*.tgz" ]'; echo "exit status: $?"
exit status: 1
$ bash -c '[[ v1.2 =~ ^v[0-9]+ ]]'; echo "exit status: $?"
exit status: 0
$ bash -c '[ v1.2 =~ "^v[0-9]+" ]'; echo "exit status: $?"
bash: line 1: [: =~: binary operator expected
exit status: 2
```

## What bashq reports

`[ … ]` and `test …`:

```bash file=t.sh
#!/bin/bash
test -n "$1"
```

```console
$ bashq check --rule test-brackets t.sh
t.sh:2:1 note test in a bash script: use [[ … ]], which does not split words nor expand globs [test-brackets]

✗ 1 issue: test-brackets 1 (1 file, 0 functions)
```

in a script that has `[[ … ]]`: its shebang names bash, ksh, zsh or mksh
(`#!/bin/bash`, `#!/usr/bin/env bash`, `#!/usr/bin/env -S bash -e`), or,
without a shebang, its name ends in `.bash`:

```console
$ for shebang in '#!/bin/bash' '#!/usr/bin/env bash' '#!/usr/bin/env -S bash -e' \
>   '#!/bin/ksh' '#!/usr/bin/zsh' '#!/bin/mksh'; do
>   printf '%s\n[ -n "$1" ]\n' "$shebang" >s.sh
>   echo "$shebang: $(bashq check --rule test-brackets s.sh | grep -c '\[test-brackets\]')"
> done
#!/bin/bash: 1
#!/usr/bin/env bash: 1
#!/usr/bin/env -S bash -e: 1
#!/bin/ksh: 1
#!/usr/bin/zsh: 1
#!/bin/mksh: 1
$ printf '[ -n "$1" ]\n' >lib.bash
$ bashq check --rule test-brackets lib.bash | grep -c '\[test-brackets\]'
1
```

## What is not reported

A `#!/bin/sh` or `#!/bin/dash` script: `[[` is not POSIX. Nor a `.sh` file
without a shebang, which may be a POSIX library.

```console
$ for shebang in '#!/bin/sh' '#!/bin/dash'; do
>   printf '%s\n[ -n "$1" ]\n' "$shebang" >s.sh
>   echo "$shebang: $(bashq check --rule test-brackets s.sh | grep -c '\[test-brackets\]')"
> done
#!/bin/sh: 0
#!/bin/dash: 0
$ printf '[ -n "$1" ]\n' >lib.sh
$ bashq check --rule test-brackets lib.sh
✓ No issues (1 file, 0 functions)
```

dash, a POSIX sh, has no `[[`: it looks for a command of that name.

```console requires=dash
$ dash -c '[[ -n x ]]' 2>/dev/null; echo "exit status: $?"
exit status: 127
```

## Resources

- [Bash manual: conditional constructs, `[[ … ]]`](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
  and [conditional expressions](https://www.gnu.org/software/bash/manual/bash.html#Bash-Conditional-Expressions)
- [BashFAQ/031: what is the difference between `test`, `[` and `[[`?](https://mywiki.wooledge.org/BashFAQ/031)
- [POSIX: `test`](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/test.html)
