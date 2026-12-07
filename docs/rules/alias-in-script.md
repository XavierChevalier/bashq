[Documentation](../README.md) › [Rules](README.md) › `alias-in-script`

# alias-in-script

| Reports | Default |
| --- | --- |
| an alias in a script: use a function | on |

A script defines an alias. Aliases are not expanded in a non-interactive
shell unless `shopt -s expand_aliases` is set, they are expanded when a
line is read rather than when it runs, and they take no arguments.

```text
build.sh:8:1 warning alias ll: a script does not expand aliases by default; define a function [alias-in-script]
```

`alias` alone (which lists them), `alias ll` (which prints one) and
`unalias` are not reported.

**Fix it.** Define a function: `ll() { ls -l "$@"; }`.
