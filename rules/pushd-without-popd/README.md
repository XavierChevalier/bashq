[Documentation](../../docs/README.md) › [Rules](../README.md) › `pushd-without-popd`

# pushd-without-popd

| Reports | Default |
| --- | --- |
| a pushd without popd in the same function | on |

## Why is this an issue?

A function, or the code outside functions, calls `pushd` more often than
`popd`. A function runs in the shell of its caller, so the caller is left
in the directory the function went to, and every relative path it uses
after the call points somewhere else: files are written, read or removed
in the wrong place.

### Noncompliant code example

```bash
#!/usr/bin/env bash
top="$PWD"
build() {
  pushd "$1" >/dev/null || return
  echo "built" >out.txt
}
mkdir -p src
build src
echo "done" >build.log
echo "ends in: .${PWD#"$top"}"
```

The script ends in `src`, where `build` left it: `out.txt` and the
script's own `build.log` are both written in `src`.

## How to fix it

Pair each `pushd` with a `popd` before the function returns,
`pushd "$dir" >/dev/null || return` … `popd >/dev/null`, or change
directory in a subshell, which cannot leak: `( cd "$dir" && make )`.

### Compliant solution

With `popd`, the script ends where it started: `out.txt` is in `src`,
`build.log` beside the script.

```bash
#!/usr/bin/env bash
top="$PWD"
build() {
  pushd "$1" >/dev/null || return
  echo "built" >out.txt
  popd >/dev/null
}
mkdir -p src
build src
echo "done" >build.log
echo "ends in: .${PWD#"$top"}"
```

The same with `cd` in a subshell, which leaves the script where it was:

```bash
#!/usr/bin/env bash
top="$PWD"
build() {
  ( cd "$1" && echo "built" >out.txt )
}
mkdir -p src
build src
echo "done" >build.log
echo "ends in: .${PWD#"$top"}"
```

## What bashq reports

Each function, and the code outside functions, is counted on its own. The
`pushd` calls left over are reported: with two `pushd` and one `popd`, the
second, the one the `popd` does not undo. In `nested.sh`:

```bash
#!/usr/bin/env bash
top="$PWD"
mkdir -p a/b
pushd a >/dev/null
pushd b >/dev/null
popd >/dev/null
echo "ends in: .${PWD#"$top"}"
```

bashq reports the `pushd b` of line 5:

```text
nested.sh:5:1 warning pushd with no popd: the caller is left in another directory; popd before returning, or cd in a subshell [pushd-without-popd]
```

The script ends one directory down, in `a`, where the first `pushd` left
it.

## What is not reported

Code in a subshell is not counted, nor the functions declared inside the
function, which count for themselves.

## Resources

- [Bash manual: The Directory Stack](https://www.gnu.org/software/bash/manual/bash.html#The-Directory-Stack)
- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions):
  "Shell functions are executed in the current shell context".
