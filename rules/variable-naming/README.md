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

```bash
#!/usr/bin/env bash
# Syncs a host.
sync_host() {
  local hostName="$1"
  echo "syncing ${hostName}"
}
sync_host "$@"
```

bashq reports the camelCase local, here in `sync.sh`:

```text
sync.sh:4:9 warning variable name hostName does not match ^[a-z_][a-z0-9_]*$ [variable-naming]
```

## How to fix it

Rename the variable, everywhere the function uses it: `local host_name`.
The script runs the same: given `web1`, both versions print `syncing web1`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Syncs a host.
sync_host() {
  local host_name="$1"
  echo "syncing ${host_name}"
}
sync_host "$@"
```

## What bashq reports

The names declared in a function by `local`, `declare` or `typeset` that do
not match the pattern, by default `^[a-z_][a-z0-9_]*$`. An exported or
read-only local is reported too when its name follows neither convention,
this rule's nor [`constant-naming`](../constant-naming/README.md)'s, as
`hostName` on line 4 here:

```bash
#!/usr/bin/env bash
# Runs a tool with a local exported to it.
f() {
  declare -x hostName="$1"
  tool
}
```

Set your own convention with `pattern`. With camelCase, the noncompliant
example above passes:

```yaml
rules:
  variable-naming:
    pattern: '^[a-z][a-zA-Z0-9]*$'
```

## What is not reported

None of the functions below is reported:

```bash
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

The variables of the shell and of the environment that a function makes
local to change its behaviour for a while: `local IFS=,`, `local LC_ALL=C`,
`PATH`, `OPTIND`, `OPTARG`, `REPLY`, `TMOUT`, `TMPDIR`, `TZ`, `LANG`,
`HOME`, `PS4`… and every `LC_*` and `BASH_*`. Their names are bash's, not
the script's, and the local changes how bash runs for the time of the
call only: `join a b c` prints `a,b,c`, while `"$*"` outside the function
still joins with spaces; `run_from` runs the `tool` of the directory it is
given, and once it returns, that `tool` is no longer found.

A local constant (`local -r MAX_TRIES=3`, `declare -r`) or a local
exported to the commands the function runs (`local -x LOG_LEVEL=debug`,
`declare -x`) named like a constant (`constant-naming`'s pattern):
either convention fits. `local -r` is a constant of the call only: bash
refuses to assign it again in the function (`MAX_TRIES: readonly
variable`, status 1), and it is unset once the function returns.
`local -x` reaches the commands of the function only: the `bash` that
`child_sees` runs prints `child LOG_LEVEL=debug`, and a command run after
the call does not see the variable.

Globals: `declare -g`, `export`, `readonly`, and every variable outside
functions, whose names `constant-naming` checks when they are constants.
`declare -g` in a function sets a global: after `remember web1`, the
caller reads `web1` in `Last_host`.

## Resources

- [Google shell style guide: variable names](https://google.github.io/styleguide/shellguide.html#variable-names)
- [Bash manual: Bash Builtins (`local`, `declare`)](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins)
