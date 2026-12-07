[Documentation](../../docs/README.md) › [Rules](../README.md) › `variable-naming`

# variable-naming

| Reports | Default |
| --- | --- |
| a local variable name does not follow the naming convention | on, pattern |

## Why is this an issue?

A variable a function declares with `local`, `declare` or `typeset` has a
name that does not follow the project's convention. Bash accepts any name,
so this is a convention, not a bug: one way to write names lets a reader
tell at a glance a local of the function (`host_name`) from a constant or
a variable of the environment (`MAX_TRIES`, `PATH`). The default is
lowercase words separated by `_`, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#variable-names).

### Noncompliant code example

```bash file=sync.sh
#!/usr/bin/env bash
# Syncs a host.
sync_host() {
  local hostName="$1"
  echo "syncing ${hostName}"
}
sync_host "$@"
```

```console
$ bashq check --rule variable-naming sync.sh
sync.sh:4:9 warning variable name hostName does not match ^[a-z_][a-z0-9_]*$ [variable-naming]

✗ 1 issue: variable-naming 1 (1 file, 1 function)
$ bash sync.sh web1
syncing web1
```

## How to fix it

Rename the variable, everywhere the function uses it: `local host_name`.
The script runs the same.

### Compliant solution

```bash file=sync.sh
#!/usr/bin/env bash
# Syncs a host.
sync_host() {
  local host_name="$1"
  echo "syncing ${host_name}"
}
sync_host "$@"
```

```console
$ bashq check --rule variable-naming sync.sh
✓ No issues (1 file, 1 function)
$ bash sync.sh web1
syncing web1
```

## What bashq reports

The names declared in a function by `local`, `declare` or `typeset` that do
not match the pattern, by default `^[a-z_][a-z0-9_]*$`. An exported or
read-only local is reported too when its name follows neither convention,
this rule's nor [`constant-naming`](../constant-naming/README.md)'s:

```bash file=exported.sh
#!/usr/bin/env bash
# Runs a tool with a local exported to it.
f() {
  declare -x hostName="$1"
  tool
}
```

```console
$ bashq check --rule variable-naming exported.sh
exported.sh:4:14 warning variable name hostName does not match ^[a-z_][a-z0-9_]*$ [variable-naming]

✗ 1 issue: variable-naming 1 (1 file, 1 function)
```

Set your own convention with `pattern`, here camelCase:

```bash file=camel.yaml
rules:
  variable-naming:
    pattern: '^[a-z][a-zA-Z0-9]*$'
```

```console
$ sed -i 's/host_name/hostName/g' sync.sh && bashq check --config camel.yaml --rule variable-naming sync.sh
✓ No issues (1 file, 1 function)
```

## What is not reported

```bash file=shell.sh
#!/usr/bin/env bash
# The variables the rule leaves alone.
join() {
  local IFS=,
  echo "$*"
}
run_from() {
  local PATH="$1"
  tool
}
tries() {
  local -r MAX_TRIES=3
  echo "${MAX_TRIES}"
}
child_sees() {
  local -x LOG_LEVEL=debug
  bash -c 'echo "child LOG_LEVEL=${LOG_LEVEL-unset}"'
}
remember() {
  declare -g Last_host="$1"
}
```

```console
$ bashq check --rule variable-naming shell.sh
✓ No issues (1 file, 5 functions)
```

The variables of the shell and of the environment that a function makes
local to change its behaviour for a while: `local IFS=,`, `local LC_ALL=C`,
`PATH`, `OPTIND`, `OPTARG`, `REPLY`, `TMOUT`, `TMPDIR`, `TZ`, `LANG`,
`HOME`, `PS4`… and every `LC_*` and `BASH_*`. Their names are bash's, not
the script's, and the local changes how bash runs for the time of the
call only:

```console
$ bash -c 'source shell.sh; join a b c; set -- a b c; echo "$*"'
a,b,c
a b c
$ mkdir -p tools && printf '#!/bin/sh\necho "tool from tools"\n' >tools/tool && chmod +x tools/tool
$ bash -c 'source shell.sh; run_from "$PWD/tools"; command -v tool || echo "no tool after the call"'
tool from tools
no tool after the call
```

A local constant (`local -r MAX_TRIES=3`, `declare -r`) or a local
exported to the commands the function runs (`local -x LOG_LEVEL=debug`,
`declare -x`) named like a constant (`constant-naming`'s pattern):
either convention fits. `local -r` is a constant of the call only, and
`local -x` reaches the commands of the function only:

```console
$ bash -c 'source shell.sh; tries; echo "after: ${MAX_TRIES-unset}"'
3
after: unset
$ bash -c 'f() { local -r MAX_TRIES=3; MAX_TRIES=4; }; f'; echo "exit status: $?"
…MAX_TRIES: readonly variable
exit status: 1
$ bash -c 'source shell.sh; child_sees; bash -c "echo after: \${LOG_LEVEL-unset}"'
child LOG_LEVEL=debug
after: unset
```

Globals: `declare -g`, `export`, `readonly`, and every variable outside
functions, whose names `constant-naming` checks when they are constants.
`declare -g` in a function sets a global:

```console
$ bash -c 'source shell.sh; remember web1; echo "${Last_host}"'
web1
```

## Resources

- [Google shell style guide: variable names](https://google.github.io/styleguide/shellguide.html#variable-names)
- [Bash manual: Bash Builtins (`local`, `declare`)](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins)
