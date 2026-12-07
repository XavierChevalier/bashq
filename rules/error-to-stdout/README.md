[Documentation](../../docs/README.md) › [Rules](../README.md) › `error-to-stdout`

# error-to-stdout

| Reports | Default |
| --- | --- |
| an error message is written to standard output | on |

## Why is this an issue?

Standard output is the data of a script: what a caller captures with
`$( … )`, pipes to the next command, or redirects to a file. An error
message written there becomes data: the caller reads it as a host name, a
count, a line of the report. And it does not reach the terminal when the
output is captured, so nobody sees it.

### Noncompliant code example

```bash file=deploy-db.sh
#!/usr/bin/env bash
config=$1
if [[ ! -f $config ]]; then
  echo "error: no config: ${config}"
  exit 1
fi
echo "host=db1"
```

```console
$ bashq check --rule error-to-stdout deploy-db.sh
deploy-db.sh:4:3 warning error message written to standard output: add >&2 [error-to-stdout]

✗ 1 issue: error-to-stdout 1 (1 file, 0 functions)
$ host=$(bash deploy-db.sh nope); echo "host: [$host]"
host: [error: no config: nope]
$ bash deploy-db.sh nope | grep -c .
1
```

The caller that reads the host gets the error message instead, and the
pipe counts it as a line of data.

## How to fix it

Write the message to standard error: `echo "error: no config" >&2`, or call
a `die` function that redirects once. Prefer `>&2` to `>/dev/stderr`: the
latter opens the file again, so when the caller sends standard error to a
file (`2>err.log`), each message truncates it and erases the ones before.

### Compliant solution

```bash file=deploy-db.sh
#!/usr/bin/env bash
config=$1
if [[ ! -f $config ]]; then
  echo "error: no config: ${config}" >&2
  exit 1
fi
echo "host=db1"
```

```console
$ bashq check --rule error-to-stdout deploy-db.sh
✓ No issues (1 file, 0 functions)
$ host=$(bash deploy-db.sh nope); echo "exit status: $?, host: [$host]"
error: no config: nope
exit status: 1, host: []
$ bash deploy-db.sh nope 2>/dev/null | grep -c .
0
```

The message still reaches the terminal, on standard error, and the caller
gets no host and a failure.

## What bashq reports

An `echo` or `printf` writing to standard output, when:

- its text reads as an error message: it starts with `error`, `fatal`,
  `failed`, `failure`, `cannot`, `can't`, `could not`, `couldn't` or
  `unable to` (any case, as a word), or holds `error:`;
- or it comes right before an `exit` or a `return` with a non-zero status,
  in the same block: the message of a failure, `usage:` included.

```bash file=usage.sh
#!/usr/bin/env bash
if [[ $# -eq 0 ]]; then
  echo "usage: usage.sh <file>"
  exit 2
fi
```

```console
$ bashq check --rule error-to-stdout usage.sh
usage.sh:3:3 warning error message written to standard output: add >&2 [error-to-stdout]

✗ 1 issue: error-to-stdout 1 (1 file, 0 functions)
```

## What is not reported

- output redirected to standard error (`>&2`, `1>&2`, `>/dev/stderr`) or
  elsewhere, by the command itself or around its block, loop or function
  (`die() { …; } >&2`);
- output captured by `$( … )` or piped;
- `usage:` on its own, before an `exit 0`: a `--help` rightly prints it to
  standard output.

```bash file=kept.sh
#!/usr/bin/env bash
die() {
  echo "fatal: $*"
  exit 1
} >&2
echo "error: one" 1>&2
echo "error: two" >/dev/stderr
if [[ $1 == --help ]]; then
  echo "usage: kept.sh [--help]"
  exit 0
fi
die "three"
```

```console
$ bashq check --rule error-to-stdout kept.sh
✓ No issues (1 file, 1 function)
$ bash kept.sh 2>&1 >/dev/null | cat
error: one
error: two
fatal: three
$ bash kept.sh 2>/dev/null; echo "exit status: $?"
exit status: 1
$ bash kept.sh --help 2>/dev/null; echo "exit status: $?"
usage: kept.sh [--help]
exit status: 0
```

The three messages go to standard error, which is a pipe in the first
command; nothing is left on standard output. `--help` prints its usage on
standard output and succeeds.

When standard error is a file, `>/dev/stderr` opens it again, from its
start: the message written before is lost.

```console
$ bash kept.sh 2>err.log; cat err.log
error: two
fatal: three
$ { echo "error: one" >&2; echo "error: two" >&2; } 2>err.log; cat err.log
error: one
error: two
```

## Resources

- [POSIX: stderr](https://pubs.opengroup.org/onlinepubs/9699919799/functions/stderr.html):
  "standard error (for writing diagnostic output)".
- [Google Shell Style Guide: STDOUT vs STDERR](https://google.github.io/styleguide/shellguide.html#stdout-vs-stderr):
  "All error messages should go to STDERR."
