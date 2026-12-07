[Documentation](../../docs/README.md) › [Rules](../README.md) › `constant-naming`

# constant-naming

| Reports | Default |
| --- | --- |
| a readonly or exported name does not follow the naming convention | on, pattern |

## Why is this an issue?

A constant or a variable of the environment has a name that does not
follow the project's convention. Bash accepts any name, so this is a
convention, not a bug: uppercase names tell the reader that the value is
fixed for the whole script (`readonly`), or that the commands the script
runs see it (`export`), while lowercase names are the locals of a function.
The default is uppercase words separated by `_`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Lists the releases.

set -euo pipefail
readonly releases=/srv/app/releases
echo "${releases}"
```

bashq reports the lowercase constant, here in `release.sh`:

```text
release.sh:5:10 warning constant name releases does not match ^[A-Z_][A-Z0-9_]*$ [constant-naming]
```

`releases` is a constant: bash refuses to change it, which a reader of a
lowercase name does not expect. A later `releases=/tmp` stops with
`releases: readonly variable` and status 1.

## How to fix it

Rename it in uppercase, everywhere the script uses it:
`readonly RELEASES=/srv/app/releases`. The script prints the same
`/srv/app/releases`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Lists the releases.

set -euo pipefail
readonly RELEASES=/srv/app/releases
echo "${RELEASES}"
```

## What bashq reports

A constant is a name declared with `readonly` or `export`, or with
`declare -r` / `declare -x` (also `typeset`) outside functions, or with
`-g` inside one. Its name must match the pattern, by default
`^[A-Z_][A-Z0-9_]*$`; set another with `pattern`, as for
[`variable-naming`](../variable-naming/README.md). Each of the four names
below is reported:

```bash
#!/usr/bin/env bash
# Globals named in lowercase.
export app_env=prod
declare -r max_jobs=4
declare -x log_level=debug
setup() {
  declare -gx cache_dir=/var/cache/app
}
```

`export`, and `declare -gx` in a function, put the variable in the
environment of every command the script runs: once `setup` has run, a
child `bash` sees both `app_env` and `cache_dir`.

## What is not reported

None of the names below is checked:

```bash
#!/usr/bin/env bash
# Names constant-naming does not check.
greet() { echo "hello from greet"; }
export -f greet
readonly -f greet
tries() {
  local -r max_tries=3
  declare -x proxy_url=http://127.0.0.1:1
  echo "${max_tries}"
}
target=old
declare -n ref=target
```

`local -r`, and `declare -r` or `declare -x` in a function without `-g`,
declare a local: [`variable-naming`](../variable-naming/README.md) checks it. A local
constant is a constant of the call only (bash refuses to assign it in the
function), and both `max_tries` and the local `declare -x` `proxy_url` are
unset once `tries` returns.

`export -f` and `readonly -f` name functions, not variables: `greet` is a
function a child `bash` can run, and one that cannot be redefined (bash
says `greet: readonly function` and keeps the first definition).

`declare -n` names a reference to another variable, whose name is the one
that counts: `ref=new` sets `target` to `new`.

## Resources

- [Google shell style guide](https://google.github.io/styleguide/shellguide.html), naming conventions: constants and environment variables
- [Bash manual: Bash Builtins (`declare`, `export`, `readonly`)](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins)
