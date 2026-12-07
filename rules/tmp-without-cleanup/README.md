[Documentation](../../docs/README.md) › [Rules](../README.md) › `tmp-without-cleanup`

# tmp-without-cleanup

| Reports | Default |
| --- | --- |
| a temporary file with no trap to remove it | on |

## Why is this an issue?

A variable is assigned a file or directory made by `mktemp`, and no trap
removes it when the script ends. An error, `set -e`, or Ctrl-C between
the `mktemp` and the `rm` leaves it behind, in `/tmp`, run after run.

### Noncompliant code example

The script runs the step it is given between the `mktemp` and the `rm`:

```bash
#!/usr/bin/env bash
set -e
work="$(mktemp -d)"
"$@"
rm -rf "${work}"
```

A step that succeeds leaves nothing. A step that fails under `set -e`, a
step that exits (with 3, say: the script exits 3), and Ctrl-C (the script
exits 130) each end the script before the `rm`, and leave the directory
behind. bashq reports the `mktemp`:

```text
build.sh:3:1 warning work holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf "$work"' EXIT [tmp-without-cleanup]
```

## How to fix it

Remove it in a trap on `EXIT`, set right after the `mktemp`: the trap runs
however the script ends, on an error, an `exit` or Ctrl-C.

### Compliant solution

```bash
#!/usr/bin/env bash
set -e
work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
"$@"
rm -rf "${work}"
```

A failing step still ends the script with 1, and Ctrl-C with 130, but the
trap removes the directory both times.

## What bashq reports

A trap counts when it runs on every exit, `EXIT` (or `0`), anywhere in
the file, before or after the `mktemp`, and when its action mentions the
variable, runs `rm`, or calls a function of the file that does
(`trap cleanup EXIT`). A trap whose action is a variable
(`trap "$cleanup" EXIT`) cannot be read and is given the benefit of the
doubt. Each variable is reported once, on its first `mktemp`.

bashq reports neither of these scripts, and each removes its file when
`false` stops it:

```bash
#!/usr/bin/env bash
set -e
cleanup() { rm -rf "${work}"; }
trap cleanup EXIT
work="$(mktemp -d)"
false
```

```bash
#!/usr/bin/env bash
set -e
tmp=$(mktemp)
trap 'rm -f "${tmp}"' 0
false
```

A trap on `INT` or `TERM` alone misses the normal exit and does not count.
A trap on `RETURN` misses the others: an `exit`, `set -e` or Ctrl-C in the
function ends the script without running it; it only runs when the
function returns. A `rm` at the end of the function does not count
either: it is exactly what an error skips.

```bash
#!/usr/bin/env bash
tmp=$(mktemp)
trap 'rm -f "$tmp"' INT TERM
echo "done"
```

This script prints `done`, exits 0, and leaves its file behind.

```bash
#!/usr/bin/env bash
f() {
  local dir
  dir=$(mktemp -d)
  trap 'rm -rf "$dir"' RETURN
  "$@"
}
f "$@"
```

The `RETURN` trap removes the directory when `f` returns, and only then:
when the step fails under `set -e`, exits, or is cut by Ctrl-C, the script
ends with 1, 1 or 130, and the directory stays. bashq reports both
scripts:

```text
int.sh:2:1 warning tmp holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf "$tmp"' EXIT [tmp-without-cleanup]
return.sh:4:3 warning dir holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf "$dir"' EXIT [tmp-without-cleanup]
```

## Resources

- [Bash manual: `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap):
  "If a sigspec is EXIT (0), the command arg is executed on exit from the
  shell."
- [GNU coreutils: `mktemp`](https://www.gnu.org/software/coreutils/manual/html_node/mktemp-invocation.html)
