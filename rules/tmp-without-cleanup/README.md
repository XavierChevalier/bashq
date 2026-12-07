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

```bash file=build.sh
#!/usr/bin/env bash
set -e
work="$(mktemp -d)"
"$@"
rm -rf "${work}"
```

`TMPDIR` points `mktemp` at `tmp/`, to count what is left there. A step
that succeeds leaves nothing; a step that fails under `set -e`, one that
exits, and Ctrl-C (here a SIGINT the step sends to the script) each leave
the directory behind:

```console
$ export TMPDIR="$PWD/tmp"; mkdir tmp
$ bashq check --rule tmp-without-cleanup build.sh
build.sh:3:1 warning work holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf "$work"' EXIT [tmp-without-cleanup]

✗ 1 issue: tmp-without-cleanup 1 (1 file, 0 functions)
$ bash build.sh true; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 0, left: 0
$ rm -rf tmp/*; bash build.sh false; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 1, left: 1
$ rm -rf tmp/*; bash build.sh bash -c 'exit 3'; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 3, left: 1
$ rm -rf tmp/*; bash build.sh eval 'kill -INT $$'; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 130, left: 1
```

## How to fix it

Remove it in a trap on `EXIT`, set right after the `mktemp`: bash runs it
however the script ends, on an error, an `exit` or Ctrl-C.

### Compliant solution

```bash file=build.sh
#!/usr/bin/env bash
set -e
work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
"$@"
rm -rf "${work}"
```

```console
$ rm -rf tmp/*
$ bashq check --rule tmp-without-cleanup build.sh
✓ No issues (1 file, 0 functions)
$ rm -rf tmp/*; bash build.sh false; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 1, left: 0
$ rm -rf tmp/*; bash build.sh eval 'kill -INT $$'; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 130, left: 0
```

## What bashq reports

A trap counts when it runs on every exit, `EXIT` (or `0`), anywhere in
the file, before or after the `mktemp`, and when its action mentions the
variable, runs `rm`, or calls a function of the file that does
(`trap cleanup EXIT`). A trap whose action is a variable
(`trap "$cleanup" EXIT`) cannot be read and is given the benefit of the
doubt. Each variable is reported once, on its first `mktemp`.

```bash file=cleanup.sh
#!/usr/bin/env bash
set -e
cleanup() { rm -rf "${work}"; }
trap cleanup EXIT
work="$(mktemp -d)"
false
```

```bash file=zero.sh
#!/usr/bin/env bash
set -e
tmp=$(mktemp)
trap 'rm -f "${tmp}"' 0
false
```

```console
$ bashq check --rule tmp-without-cleanup cleanup.sh zero.sh
✓ No issues (2 files, 1 function)
$ bash cleanup.sh; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 1, left: 0
$ bash zero.sh; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 1, left: 0
```

A trap on `INT` or `TERM` alone misses the normal exit and does not count.
A trap on `RETURN` misses the others: an `exit`, `set -e` or Ctrl-C in the
function ends the script without running it; it only runs when the
function returns. A `rm` at the end of the function does not count
either: it is exactly what an error skips.

```bash file=int.sh
#!/usr/bin/env bash
tmp=$(mktemp)
trap 'rm -f "$tmp"' INT TERM
echo "done"
```

```bash file=return.sh
#!/usr/bin/env bash
f() {
  local dir
  dir=$(mktemp -d)
  trap 'rm -rf "$dir"' RETURN
  "$@"
}
f "$@"
```

```console
$ rm -rf tmp/*
$ bashq check --rule tmp-without-cleanup int.sh return.sh
int.sh:2:1 warning tmp holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf "$tmp"' EXIT [tmp-without-cleanup]
return.sh:4:3 warning dir holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf "$dir"' EXIT [tmp-without-cleanup]

✗ 2 issues: tmp-without-cleanup 2 (2 files, 1 function)
$ bash int.sh; echo "exit status: $?, left: $(ls tmp | wc -l)"
done
exit status: 0, left: 1
$ rm -rf tmp/*; bash return.sh true; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 0, left: 0
$ rm -rf tmp/*; bash -e return.sh false; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 1, left: 1
$ rm -rf tmp/*; bash return.sh exit 1; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 1, left: 1
$ rm -rf tmp/*; bash return.sh eval 'kill -INT $$'; echo "exit status: $?, left: $(ls tmp | wc -l)"
exit status: 130, left: 1
```

The `RETURN` trap removes the directory when `f` returns, and only then.

## Resources

- [Bash manual: `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap):
  "If a sigspec is EXIT (0), the command arg is executed on exit from the
  shell."
- [GNU coreutils: `mktemp`](https://www.gnu.org/software/coreutils/manual/html_node/mktemp-invocation.html)
