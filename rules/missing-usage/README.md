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

```bash
#!/usr/bin/env bash
host="$1"
dir="$2"
echo "backing up ${dir} to ${host}"
```

`backup.sh --help` prints `backing up  to --help`, and `backup.sh` with no
argument `backing up  to`: both succeed, with status 0.

## How to fix it

Print how to call the script on `-h`, `--help` and bad arguments, on
standard error, and exit 2 on bad arguments.

### Compliant solution

```bash
#!/usr/bin/env bash
usage() { echo "usage: backup.sh [-n] <host> <dir>" >&2; }
[[ $# -eq 2 ]] || { usage; exit 2; }
host="$1"
dir="$2"
echo "backing up ${dir} to ${host}"
```

With `--help`, no argument or one argument, it prints
`usage: backup.sh [-n] <host> <dir>` on standard error and exits 2. With a
host and a directory, `backup.sh db1 /var/lib`, it prints
`backing up /var/lib to db1` and succeeds.

## What bashq reports

A script, a file with a shebang, that takes arguments and says nowhere how
to call it. It takes arguments when its top level, or its `main` function,
reads `$1`… or `$#`, calls `shift`, or `getopts`. It says how to call it
when its text holds `usage` (in any case), `--help` or a `-h` option, or
`getopts` handles `h`. The finding is on line 1:

```text
backup.sh:1 warning script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments [missing-usage]
```

## What is not reported

A wrapper that hands `"$@"` to `exec` leaves the usage to the program it
runs. Here, `wrapper.sh --help` prints the usage of `cat`:

```bash
#!/usr/bin/env bash
export LC_ALL=C
echo "cat of $# files" >&2
exec cat "$@"
```

Without `exec`, the same script is reported.

## Resources

- [POSIX: Utility Conventions](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap12.html)
