[Documentation](../README.md) › [Rules](README.md) › `pushd-without-popd`

# pushd-without-popd

| Reports | Default |
| --- | --- |
| a pushd without popd in the same function | on |

A function, or the code outside functions, calls `pushd` more often than
`popd`. The caller is left in another directory, and its relative paths
point somewhere else.

```text
build.sh:9:3 warning pushd with no popd: the caller is left in another directory; popd before returning, or cd in a subshell [pushd-without-popd]
```

The `pushd` calls left over are reported: with two `pushd` and one `popd`,
the second. Code in a subshell is not counted, nor the functions declared
inside the function, which count for themselves.

**Fix it.** Pair them, `pushd "$dir" >/dev/null || return` … `popd >/dev/null`,
or change directory in a subshell, which cannot leak: `( cd "$dir" && make )`.
