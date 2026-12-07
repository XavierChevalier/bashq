[Documentation](../../docs/README.md) › [Rules](../README.md) › `one-statement-per-line`

# one-statement-per-line

| Reports | Default |
| --- | --- |
| several commands on one line, separated by ; | on, note |

## Why is this an issue?

Two commands of the same list stand on one line, separated by `;` or `&`:
`cd build; make`, a loop body `do a; b; done`. One command per line is
easier to read, to change and to blame. And `;` hides a mistake: the second
command runs whatever the first returned, so `cd build; touch built` writes
in the wrong directory when `cd` fails.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
cd build; touch built
```

There is no `build` directory: `cd` fails, `touch` runs anyway, in the
current directory, and the script succeeds.

```console
$ bashq check --rule one-statement-per-line backup.sh
backup.sh:2:11 note several commands on one line: put each on its own line [one-statement-per-line]

✗ 1 issue: one-statement-per-line 1 (1 file, 0 functions)
$ bash backup.sh; echo "exit status: $?"
backup.sh: line 2: cd: build: …
exit status: 0
$ ls built
built
```

## How to fix it

Put each command on its own line. If the second needs the first, join them
with `&&`, so that it does not run when the first failed.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
cd build && touch built
```

```console
$ rm built
$ bashq check --rule one-statement-per-line backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh 2>/dev/null; echo "exit status: $?"
exit status: 1
$ ls built 2>/dev/null || echo "no built here"
no built here
$ mkdir build && bash backup.sh; echo "exit status: $?"
exit status: 0
$ ls build; ls built 2>/dev/null || echo "no built here"
built
no built here
```

## What bashq reports

Two commands of one list on one line, separated by `;` or `&`. One finding
per line, on its second command:

```bash file=loop.sh
#!/usr/bin/env bash
a=1; b=2; c=3
for f in x; do echo "$f"; echo "$a$b$c"; done
```

```console
$ bashq check --rule one-statement-per-line loop.sh
loop.sh:2:6 note several commands on one line: put each on its own line [one-statement-per-line]
loop.sh:3:27 note several commands on one line: put each on its own line [one-statement-per-line]

✗ 2 issues: one-statement-per-line 2 (1 file, 0 functions)
```

## What is not reported

`a && b` and `a | b`, which are one statement. Nor a group that fits on one
line, read as one unit:

- a one-line function, `die() { echo "$*" >&2; exit 1; }`;
- a one-line `{ …; }` or `( …; )`, as in `cd "$dir" || { log "no dir"; return 1; }`;
- a case branch, `-h) usage; exit 0 ;;`;
- a command substitution, `$(cd "$dir"; pwd)`.

```bash file=groups.sh
#!/usr/bin/env bash
die() { echo "$*" >&2; exit 1; }
cd "$1" || { echo "no dir" >&2; return 1; }
(cd /; pwd; ls)
case "$1" in
  -h) echo usage; exit 0 ;;
esac
here="$(cd "$1"; pwd)"
make && make install
ls | wc -l
```

```console
$ bashq check --rule one-statement-per-line groups.sh
✓ No issues (1 file, 1 function)
```

## Resources

- [Bash manual: lists of commands](https://www.gnu.org/software/bash/manual/bash.html#Lists):
  "Commands separated by a `;` are executed sequentially"; with `&&`, the
  second "is executed if, and only if, command1 returns an exit status of
  zero".
