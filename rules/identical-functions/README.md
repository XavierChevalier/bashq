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

`tools/release.sh`:

```bash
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

`tools/rollback.sh`:

```bash
#!/usr/bin/env bash
# Switches the current release back to the version of $1.

# The version to go back to.
readonly PREVIOUS="$1"

# Points current at the release of a version.
rollback_switch() { local version="$1"; rm -f current; ln -s "releases/${version}" current; }

rollback_switch "${PREVIOUS}"
```

Both scripts do the same: given `1.2`, each points `current` at
`releases/1.2`. The finding is on the later function and names the first,
even though one is written on one line:

```text
tools/rollback.sh:8:1 warning rollback_switch has the same body as switch_release at tools/release.sh:5: keep one, in a library both source [identical-functions]
```

## How to fix it

Keep one function in a library that both scripts source.

### Compliant solution

`tools/lib/release.sh`:

```bash
# Points current at the release of a version.
switch_release() {
  local version="$1"
  rm -f current
  ln -s "releases/${version}" current
}
```

`tools/release.sh` and `tools/rollback.sh`, which still point `current` at
the release:

```bash
#!/usr/bin/env bash
source "$(dirname "$0")/lib/release.sh"
switch_release "$1"
```

## What bashq reports

Bodies are compared once printed in canonical form, one command per line:
`{ a; b; c; }` and the same commands over three lines are the same body.
Larger copies are also [`duplication`](../duplication/README.md) findings; this rule
finds the short ones it misses, and names the function.

## What is not reported

Quoting counts, as it changes what a body does: unquoted, `$v` is split
into words, and `f` prints `a b` where `g` prints `a  b`.

```bash
f() { local v="a  b"; echo $v; echo; }
g() { local v="a  b"; echo "$v"; echo; }
```

Comments count too:

```bash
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

Bodies of fewer than 3 commands are not compared: two one-line wrappers
alike are no copy worth a library.

```bash
f() { echo a; echo b; }
g() { echo a; echo b; }
```

A function with a `( … )` body runs in a subshell, and never matches one
with a `{ … }` body: its changes to variables and to the directory do not
last. After `f`, `n` is 1 and the directory is `/`; after `g`, `n` is unset
and the directory is the one before.

```bash
f() { n=1; cd /; echo "$n"; }
g() ( n=1; cd /; echo "$n"; )
```

The same function defined twice in one file is
[`duplicate-function`](../duplicate-function/README.md)'s finding, not this one's:

```bash
f() { echo a; echo b; echo c; }
f() { echo a; echo b; echo c; }
```

```text
twice.sh:2:1 warning f is already defined at twice.sh:1: this definition replaces it [duplicate-function]
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
