[Documentation](../../docs/README.md) › [Rules](../README.md) › `string-as-array`

# string-as-array

| Reports | Default |
| --- | --- |
| a list of words in a string, split unquoted: use an array | on |

## Why is this an issue?

A list of words is kept in a string and split by an unquoted expansion.
The split also expands the globs among the words, and quotes inside the
string are kept as plain characters, so an argument holding a space cannot
be written in the list at all.
[BashFAQ/050](https://mywiki.wooledge.org/BashFAQ/050) explains it at
length.

### Noncompliant code example

`args` stands for the command that takes the options (`rsync`, `tar`…): it
prints each argument it gets between brackets.

```bash
#!/usr/bin/env bash
args() { printf '[%s]\n' "$@"; }
opts="--exclude *.log --label 'my app'"
args $opts src dst
```

With two log files, `debug.log` and `error.log`, in the directory, `*.log`
becomes their names, and `'my app'` becomes two words that keep their
quotes: `args` gets `--exclude`, `debug.log`, `error.log`, `--label`,
`'my`, `app'`, `src` and `dst`.

```text
sync.sh:4:6 warning $opts splits a string of options into words: make it an array, opts=(…), and pass "${opts[@]}" [string-as-array]
```

## How to fix it

Make the list an array, `opts=(…)`, and pass it quoted, `"${opts[@]}"`:
each word stays whole.

### Compliant solution

```bash
#!/usr/bin/env bash
args() { printf '[%s]\n' "$@"; }
opts=(--exclude '*.log' --label 'my app')
args "${opts[@]}" src dst
```

`args` gets `--exclude`, `*.log`, `--label`, `my app`, `src` and `dst`,
whatever files the directory holds.

## What bashq reports

A variable assigned a string of at least two words with an option among
them (`opts="-a -v --delete"`, `cmd="ls -l"`), and expanded unquoted,
alone, as an argument (`rsync $opts src dst`) or as the command
(`$cmd /srv`):

```bash
#!/usr/bin/env bash
cmd="ls -l"
$cmd /srv
```

```text
cmd.sh:3:1 warning $cmd splits a string into a command and its options: make it an array, cmd=(…), and run "${cmd[@]}" [string-as-array]
```

## What is not reported

A quoted expansion, which passes the string as one word; an expansion with
an operator (`${opts:-}`); a value built from other variables, which bashq
cannot read.

```bash
#!/usr/bin/env bash
opts="-a -v --delete"
rsync "$opts" src dst
rsync ${opts:-} src dst
flags="$base -v"
rsync $flags src dst
```

## Resources

- [BashFAQ/050: I'm trying to put a command in a variable, but the complex cases always fail](https://mywiki.wooledge.org/BashFAQ/050)
- [ShellCheck SC2086](https://www.shellcheck.net/wiki/SC2086): double quote
  to prevent globbing and word splitting.
- [Bash manual: arrays](https://www.gnu.org/software/bash/manual/bash.html#Arrays)
  and [word splitting](https://www.gnu.org/software/bash/manual/bash.html#Word-Splitting)
