[Documentation](../README.md) › [Rules](README.md) › `missing-usage`

# missing-usage

| Reports | Default |
| --- | --- |
| a script takes arguments and has no usage | on |

A script takes arguments, and says nowhere how to call it. Whoever runs it
with no argument, the wrong one, or `--help` learns nothing.

```text
backup.sh:1 warning script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments [missing-usage]
```

A script is a file with a shebang. It takes arguments when its top level,
or its `main` function, reads `$1`… or `$#`, calls `shift`, or `getopts`.
It says how to call it when its text holds `usage` (in any case), `--help`
or a `-h` option, or `getopts` handles `h`. A wrapper that hands `"$@"` to
`exec` leaves the usage to the program it runs and is not reported.

**Fix it.**

```bash
usage() { echo "usage: backup.sh [-n] <host> <dir>" >&2; }
[[ $# -eq 2 ]] || { usage; exit 2; }
```
