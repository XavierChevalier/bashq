[Documentation](../README.md) › [Rules](README.md) › `tmp-without-cleanup`

# tmp-without-cleanup

| Reports | Default |
| --- | --- |
| a temporary file with no trap to remove it | on |

A variable is assigned a file or directory made by `mktemp`, and no trap
removes it when the script ends. An error, `set -e`, or Ctrl-C between
the `mktemp` and the `rm` leaves it behind, in `/tmp`, run after run.

```text
build.sh:8:3 warning work holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf "$work"' EXIT [tmp-without-cleanup]
```

A trap counts when it runs on every exit, `EXIT` (or `0`), anywhere in
the file, before or after the `mktemp`, and when its action mentions the
variable, runs `rm`, or calls a function of the file that does
(`trap cleanup EXIT`). A trap whose action is a variable
(`trap "$cleanup" EXIT`) cannot be read and is given the benefit of the
doubt. A trap on `INT` or `TERM` alone misses the normal exit and does not
count. A trap on `RETURN` misses the others: an `exit`, `set -e` or
Ctrl-C in the function ends the script without running it. A `rm` at the
end of the function does not count either: it is exactly what an error
skips. Each variable is reported once, on its first
`mktemp`.

**Fix it.**

```bash
work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
```
