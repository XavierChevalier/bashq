[Documentation](../../docs/README.md) › [Rules](../README.md) › `missing-usage`

# missing-usage

| Reports | Default |
| --- | --- |
| a script takes arguments and has no usage | on |

## Why is this an issue?

A script takes arguments, and says nowhere how to call it. Whoever runs it
with no argument, the wrong one, or `--help` learns nothing: the script
runs with what it got, empty values or `--help` taken as a host, and
succeeds.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
host="$1"
dir="$2"
echo "backing up ${dir} to ${host}"
```

```console
$ bashq check --rule missing-usage backup.sh
backup.sh:1 warning script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments [missing-usage]

✗ 1 issue: missing-usage 1 (1 file, 0 functions)
$ bash backup.sh --help; echo "exit status: $?"
backing up  to --help
exit status: 0
$ bash backup.sh; echo "exit status: $?"
backing up  to
exit status: 0
```

## How to fix it

Print how to call the script on `-h`, `--help` and bad arguments, on
standard error, and exit 2 on bad arguments.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
usage() { echo "usage: backup.sh [-n] <host> <dir>" >&2; }
[[ $# -eq 2 ]] || { usage; exit 2; }
host="$1"
dir="$2"
echo "backing up ${dir} to ${host}"
```

```console
$ bashq check --rule missing-usage backup.sh
✓ No issues (1 file, 1 function)
$ bash backup.sh --help; echo "exit status: $?"
usage: backup.sh [-n] <host> <dir>
exit status: 2
$ bash backup.sh; echo "exit status: $?"
usage: backup.sh [-n] <host> <dir>
exit status: 2
$ bash backup.sh db1; echo "exit status: $?"
usage: backup.sh [-n] <host> <dir>
exit status: 2
$ bash backup.sh db1 /var/lib; echo "exit status: $?"
backing up /var/lib to db1
exit status: 0
```

## What bashq reports

A script, a file with a shebang, that takes arguments and says nowhere how
to call it. It takes arguments when its top level, or its `main` function,
reads `$1`… or `$#`, calls `shift`, or `getopts`. It says how to call it
when its text holds `usage` (in any case), `--help` or a `-h` option, or
`getopts` handles `h`. The finding is on line 1.

## What is not reported

A wrapper that hands `"$@"` to `exec` leaves the usage to the program it
runs:

```bash file=wrapper.sh
#!/usr/bin/env bash
export LC_ALL=C
echo "cat of $# files" >&2
exec cat "$@"
```

```console
$ bashq check --rule missing-usage wrapper.sh
✓ No issues (1 file, 0 functions)
$ bash wrapper.sh --help 2>&1 | grep -q 'sage: cat' && echo "cat printed its usage"
cat printed its usage
```

Without `exec`, the same script is reported:

```console
$ sed 's/^exec //' wrapper.sh >no-exec.sh
$ bashq check --rule missing-usage no-exec.sh
no-exec.sh:1 warning script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments [missing-usage]

✗ 1 issue: missing-usage 1 (1 file, 0 functions)
```

## Resources

- [POSIX: Utility Conventions](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap12.html)
