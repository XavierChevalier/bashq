[Documentation](../README.md) › [Rules](README.md) › `case-without-default`

# case-without-default

| Reports | Default |
| --- | --- |
| a case on an argument has no *) branch | on |

A `case` on an argument (`$1`, `${2}`, `"$@"`…) has no `*)` branch: an
unexpected value, a typo of the user, passes silently.

```text
backup.sh:41 warning case on an argument with no *) branch: an unexpected value passes silently; add *) with an error [case-without-default]
```

A `*` pattern anywhere counts, alone or among others (`c|*)`). A quoted
`'*'` is a literal and does not. Not reported: a `case` on another variable,
on `$0`, or on the output of a command (`case $(kind "$1") in`).

**Fix it.**

```bash
case "$1" in
  start) start ;;
  stop) stop ;;
  *) echo "unknown command: $1" >&2; exit 2 ;;
esac
```
