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

```bash file=release.sh
#!/usr/bin/env bash
# Lists the releases.

set -euo pipefail
readonly releases=/srv/app/releases
echo "${releases}"
```

```console
$ bashq check --rule constant-naming release.sh
release.sh:5:10 warning constant name releases does not match ^[A-Z_][A-Z0-9_]*$ [constant-naming]

✗ 1 issue: constant-naming 1 (1 file, 0 functions)
$ bash release.sh
/srv/app/releases
```

`releases` is a constant: bash refuses to change it, which a reader of a
lowercase name does not expect.

```console
$ bash -c 'source release.sh; releases=/tmp'; echo "exit status: $?"
/srv/app/releases
…releases: readonly variable
exit status: 1
```

## How to fix it

Rename it in uppercase, everywhere the script uses it:
`readonly RELEASES=/srv/app/releases`.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
# Lists the releases.

set -euo pipefail
readonly RELEASES=/srv/app/releases
echo "${RELEASES}"
```

```console
$ bashq check --rule constant-naming release.sh
✓ No issues (1 file, 0 functions)
$ bash release.sh
/srv/app/releases
```

## What bashq reports

A constant is a name declared with `readonly` or `export`, or with
`declare -r` / `declare -x` (also `typeset`) outside functions, or with
`-g` inside one. Its name must match the pattern, by default
`^[A-Z_][A-Z0-9_]*$`; set another with `pattern`, as for
[`variable-naming`](../variable-naming/README.md).

```bash file=globals.sh
#!/usr/bin/env bash
# Globals named in lowercase.
export app_env=prod
declare -r max_jobs=4
declare -x log_level=debug
setup() {
  declare -gx cache_dir=/var/cache/app
}
```

```console
$ bashq check --rule constant-naming globals.sh
globals.sh:3:8 warning constant name app_env does not match ^[A-Z_][A-Z0-9_]*$ [constant-naming]
globals.sh:4:12 warning constant name max_jobs does not match ^[A-Z_][A-Z0-9_]*$ [constant-naming]
globals.sh:5:12 warning constant name log_level does not match ^[A-Z_][A-Z0-9_]*$ [constant-naming]
globals.sh:7:15 warning constant name cache_dir does not match ^[A-Z_][A-Z0-9_]*$ [constant-naming]

✗ 4 issues: constant-naming 4 (1 file, 1 function)
```

`export`, and `declare -gx` in a function, put the variable in the
environment of every command the script runs:

```console
$ bash -c 'source globals.sh; setup; bash -c "echo \$app_env \$cache_dir"'
prod /var/cache/app
```

## What is not reported

```bash file=others.sh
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

```console
$ bashq check --rule constant-naming others.sh
✓ No issues (1 file, 2 functions)
```

`local -r`, and `declare -r` or `declare -x` in a function without `-g`,
declare a local: [`variable-naming`](../variable-naming/README.md) checks it. A local
constant is a constant of the call only, and a local `declare -x` is gone
after the call:

```console
$ bash -c 'f() { local -r max_tries=3; max_tries=4; }; f'; echo "exit status: $?"
…max_tries: readonly variable
exit status: 1
$ bash -c 'source others.sh; tries; echo "after: ${max_tries-unset} ${proxy_url-unset}"'
3
after: unset unset
```

`export -f` and `readonly -f` name functions, not variables: a function
the child bash can run, a function that cannot be redefined.

```console
$ bash -c 'source others.sh; bash -c greet'
hello from greet
$ bash -c 'source others.sh; greet() { echo redefined; }; greet'
…greet: readonly function
hello from greet
```

`declare -n` names a reference to another variable, whose name is the one
that counts:

```console
$ bash -c 'source others.sh; ref=new; echo "${target}"'
new
```

## Resources

- [Google shell style guide](https://google.github.io/styleguide/shellguide.html), naming conventions: constants and environment variables
- [Bash manual: Bash Builtins (`declare`, `export`, `readonly`)](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins)
