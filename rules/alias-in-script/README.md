[Documentation](../../docs/README.md) › [Rules](../README.md) › `alias-in-script`

# alias-in-script

| Reports | Default |
| --- | --- |
| an alias in a script: use a function | on |

## Why is this an issue?

A script defines an alias. Aliases are not expanded in a non-interactive
shell unless `shopt -s expand_aliases` is set. With it, an alias is expanded
when a line is read rather than when it runs, so not on the line that
defines it, nor in a function read before it. And an alias takes no
arguments: they are only appended to its text.

### Noncompliant code example

```bash
#!/usr/bin/env bash
alias ll='ls -l'
ll "$1"
```

The script does not expand the alias: bash looks for a command `ll`, finds
none, and the script fails with `ll: command not found` and status 127.

```text
build.sh:2:1 warning alias ll: a script does not expand aliases by default; define a function [alias-in-script]
```

`shopt -s expand_aliases` makes it work, but only when the alias is read on
an earlier line than its use. `alias ll='ls -l'; ll dist` on one line still
fails with `command not found`: bash read the whole line before the alias
existed. So does a function defined before the alias and called after it:
its body was read with the plain name `ll`.

The arguments of an alias are not `$1`: they come after its text. With
`alias greet='echo "hello, $1!"'`, `greet world` prints `hello, ! world`.

## How to fix it

Define a function: `ll() { ls -l "$@"; }`. It runs wherever it is called
after its definition, and takes its arguments as `$1`, `$2`, `$@`.

### Compliant solution

```bash
#!/usr/bin/env bash
ll() { ls -l "$@"; }
ll "$1"
```

The script lists the directory it is given. And
`greet() { echo "hello, $1!"; }` makes `greet world` print `hello, world!`.

## What bashq reports

A call to `alias` that defines one or more aliases, `alias name=value`.

## What is not reported

`alias` alone, which lists the aliases, `alias name`, which prints one, and
`unalias`: they define nothing.

```bash
#!/usr/bin/env bash
alias
alias ll
unalias ll
```

## Resources

- [Bash manual: aliases](https://www.gnu.org/software/bash/manual/bash.html#Aliases):
  "Aliases are not expanded when the shell is not interactive, unless the
  `expand_aliases` shell option is set", and "For almost every purpose,
  aliases are superseded by shell functions."
