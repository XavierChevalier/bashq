[Documentation](../README.md) › [Rules](README.md) › `one-statement-per-line`

# one-statement-per-line

| Reports | Default |
| --- | --- |
| several commands on one line, separated by ; | on, note |

Two commands of the same list stand on one line, separated by `;` or `&`:
`cd build; make`, a loop body `do a; b; done`. One command per line is
easier to read, to change and to blame.

```text
backup.sh:9:11 note several commands on one line: put each on its own line [one-statement-per-line]
```

`a && b` and `a | b` are one statement and are not reported. Neither is a
group that fits on one line, read as one unit:

- a one-line function, `die() { echo "$*" >&2; exit 1; }`;
- a one-line `{ …; }` or `( …; )`, as in `cd "$dir" || { log "no dir"; return 1; }`;
- a case branch, `-h) usage; exit 0 ;;`;
- a command substitution, `$(cd "$dir"; pwd)`.

One finding per line, on its second command.

**Fix it.** Put each command on its own line. If the commands belong
together, join them with `&&`, so that the second does not run when the
first failed.
