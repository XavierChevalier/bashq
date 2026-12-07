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

```bash file=build.sh
#!/usr/bin/env bash
alias ll='ls -l'
ll "$1"
```

The script does not expand the alias, and finds no command `ll`:

```console
$ mkdir dist && touch dist/app.tgz
$ bashq check --rule alias-in-script build.sh
build.sh:2:1 warning alias ll: a script does not expand aliases by default; define a function [alias-in-script]

✗ 1 issue: alias-in-script 1 (1 file, 0 functions)
$ bash build.sh dist; echo "exit status: $?"
build.sh: line 3: ll: command not found
exit status: 127
```

`expand_aliases` makes it work, but only when the alias is read on an
earlier line than its use:

```console
$ bash -c "shopt -s expand_aliases
> alias ll='ls -l'
> ll dist" | grep -c app.tgz
1
$ bash -c "shopt -s expand_aliases
> alias ll='ls -l'; ll dist"; echo "exit status: $?"
…: line 2: ll: command not found
exit status: 127
$ bash -c "shopt -s expand_aliases
> list() { ll dist; }
> alias ll='ls -l'
> list"; echo "exit status: $?"
…: line 2: ll: command not found
exit status: 127
```

The arguments of an alias are not `$1`: they come after its text.

```console
$ bash -c "shopt -s expand_aliases
> alias greet='echo \"hello, \$1!\"'
> greet world"
hello, ! world
```

## How to fix it

Define a function: `ll() { ls -l "$@"; }`. It runs wherever it is called
after its definition, and takes its arguments as `$1`, `$2`, `$@`.

### Compliant solution

```bash file=build.sh
#!/usr/bin/env bash
ll() { ls -l "$@"; }
ll "$1"
```

```console
$ bashq check --rule alias-in-script build.sh
✓ No issues (1 file, 1 function)
$ bash build.sh dist | grep -c app.tgz
1
$ bash -c 'greet() { echo "hello, $1!"; }; greet world'
hello, world!
```

## What bashq reports

A call to `alias` that defines one or more aliases, `alias name=value`.

## What is not reported

`alias` alone, which lists the aliases, `alias name`, which prints one, and
`unalias`: they define nothing.

```bash file=list.sh
#!/usr/bin/env bash
alias
alias ll
unalias ll
```

```console
$ bashq check --rule alias-in-script list.sh
✓ No issues (1 file, 0 functions)
$ bash -c "alias ll='ls -l' la='ls -a'; alias"
alias la='ls -a'
alias ll='ls -l'
$ bash -c "alias ll='ls -l' la='ls -a'; alias ll"
alias ll='ls -l'
```

## Resources

- [Bash manual: aliases](https://www.gnu.org/software/bash/manual/bash.html#Aliases):
  "Aliases are not expanded when the shell is not interactive, unless the
  `expand_aliases` shell option is set", and "For almost every purpose,
  aliases are superseded by shell functions."
