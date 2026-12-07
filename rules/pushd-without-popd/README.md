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

```bash file=build.sh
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

```console
$ bashq check --rule pushd-without-popd build.sh
build.sh:4:3 warning pushd with no popd: the caller is left in another directory; popd before returning, or cd in a subshell [pushd-without-popd]

✗ 1 issue: pushd-without-popd 1 (1 file, 1 function)
$ bash build.sh
ends in: ./src
$ ls src
build.log
out.txt
```

The script ends in `src`, and its `build.log` went there with it.

## How to fix it

Pair each `pushd` with a `popd` before the function returns,
`pushd "$dir" >/dev/null || return` … `popd >/dev/null`, or change
directory in a subshell, which cannot leak: `( cd "$dir" && make )`.

### Compliant solution

```bash file=build.sh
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

```console
$ rm -rf src build.log
$ bashq check --rule pushd-without-popd build.sh
✓ No issues (1 file, 1 function)
$ bash build.sh
ends in: .
$ ls src; ls build.log
out.txt
build.log
```

The same with `cd` in a subshell:

```bash file=build.sh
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

```console
$ rm -rf src build.log
$ bashq check --rule pushd-without-popd build.sh
✓ No issues (1 file, 1 function)
$ bash build.sh
ends in: .
$ ls src; ls build.log
out.txt
build.log
```

## What bashq reports

Each function, and the code outside functions, is counted on its own. The
`pushd` calls left over are reported: with two `pushd` and one `popd`, the
second, the one the `popd` does not undo.

```bash file=nested.sh
#!/usr/bin/env bash
top="$PWD"
mkdir -p a/b
pushd a >/dev/null
pushd b >/dev/null
popd >/dev/null
echo "ends in: .${PWD#"$top"}"
```

```console
$ bashq check --rule pushd-without-popd nested.sh
nested.sh:5:1 warning pushd with no popd: the caller is left in another directory; popd before returning, or cd in a subshell [pushd-without-popd]

✗ 1 issue: pushd-without-popd 1 (1 file, 0 functions)
$ bash nested.sh
ends in: ./a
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
