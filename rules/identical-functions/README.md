[Documentation](../../docs/README.md) › [Rules](../README.md) › `identical-functions`

# identical-functions

| Reports | Default |
| --- | --- |
| two functions have the same body | on |

## Why is this an issue?

Two functions have the same body, in any files of the project: they do the
same thing, under two names. A fix made to one will not reach the other,
and the copies drift apart.

### Noncompliant code example

```bash file=tools/release.sh
#!/usr/bin/env bash
# Switches the current release to the version of $1.

# Points current at the release of a version.
switch_release() {
  local version="$1"
  rm -f current
  ln -s "releases/${version}" current
}

switch_release "$1"
```

```bash file=tools/rollback.sh
#!/usr/bin/env bash
# Switches the current release back to the version of $1.

# The version to go back to.
readonly PREVIOUS="$1"

# Points current at the release of a version.
rollback_switch() { local version="$1"; rm -f current; ln -s "releases/${version}" current; }

rollback_switch "${PREVIOUS}"
```

The finding is on the later function and names the first, even though one
is written on one line. Both do the same:

```console
$ bashq check --rule identical-functions tools
tools/rollback.sh:8:1 warning rollback_switch has the same body as switch_release at tools/release.sh:5: keep one, in a library both source [identical-functions]

✗ 1 issue: identical-functions 1 (2 files, 2 functions)
$ mkdir -p a/releases/1.2 b/releases/1.2
$ (cd a && bash ../tools/release.sh 1.2) && readlink a/current
releases/1.2
$ (cd b && bash ../tools/rollback.sh 1.2) && readlink b/current
releases/1.2
```

## How to fix it

Keep one function in a library that both scripts source.

### Compliant solution

```bash file=tools/lib/release.sh
# Points current at the release of a version.
switch_release() {
  local version="$1"
  rm -f current
  ln -s "releases/${version}" current
}
```

```bash file=tools/release.sh
#!/usr/bin/env bash
source "$(dirname "$0")/lib/release.sh"
switch_release "$1"
```

```bash file=tools/rollback.sh
#!/usr/bin/env bash
source "$(dirname "$0")/lib/release.sh"
switch_release "$1"
```

```console
$ bashq check --rule identical-functions tools
✓ No issues (3 files, 1 function)
$ mkdir -p c/releases/1.2
$ (cd c && bash ../tools/rollback.sh 1.2) && readlink c/current
releases/1.2
```

## What bashq reports

Bodies are compared once printed in canonical form, one command per line:
`{ a; b; c; }` and the same commands over three lines are the same body.
Larger copies are also [`duplication`](../duplication/README.md) findings; this rule
finds the short ones it misses, and names the function.

## What is not reported

Quoting counts, as it changes what a body does: unquoted, `$v` is split
into words.

```bash file=quoted.sh
f() { local v="a  b"; echo $v; echo; }
g() { local v="a  b"; echo "$v"; echo; }
```

```console
$ bashq check --rule identical-functions quoted.sh
✓ No issues (1 file, 2 functions)
$ bash -c 'f() { local v="a  b"; echo $v; }; f'
a b
$ bash -c 'g() { local v="a  b"; echo "$v"; }; g'
a  b
```

Comments count too:

```bash file=commented.sh
f() {
  echo a
  echo b
  echo c
}
g() {
  # the steps
  echo a
  echo b
  echo c
}
```

```console
$ bashq check --rule identical-functions commented.sh
✓ No issues (1 file, 2 functions)
```

Bodies of fewer than 3 commands are not compared: two one-line wrappers
alike are no copy worth a library.

```bash file=short.sh
f() { echo a; echo b; }
g() { echo a; echo b; }
```

```console
$ bashq check --rule identical-functions short.sh
✓ No issues (1 file, 2 functions)
```

A function with a `( … )` body runs in a subshell, and never matches one
with a `{ … }` body: its changes to variables and to the directory do not
last.

```bash file=sub.sh
f() { n=1; cd /; echo "$n"; }
g() ( n=1; cd /; echo "$n"; )
```

```console
$ bashq check --rule identical-functions sub.sh
✓ No issues (1 file, 2 functions)
$ bash -c 'cd /tmp; f() { n=1; cd /; }; f; echo "${n:-unset} $PWD"'
1 /
$ bash -c 'cd /tmp; g() ( n=1; cd /; ); g; echo "${n:-unset} $PWD"'
unset /tmp
```

The same function defined twice in one file is
[`duplicate-function`](../duplicate-function/README.md)'s finding, not this one's:

```bash file=twice.sh
f() { echo a; echo b; echo c; }
f() { echo a; echo b; echo c; }
```

```console
$ bashq check --rule identical-functions twice.sh
✓ No issues (1 file, 2 functions)
$ bashq check --rule duplicate-function twice.sh
twice.sh:2:1 warning f is already defined at twice.sh:1: this definition replaces it [duplicate-function]

✗ 1 issue: duplicate-function 1 (1 file, 2 functions)
```
