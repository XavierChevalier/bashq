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

`deploy-db.sh`:

```bash
#!/usr/bin/env bash
config=$1
if [[ ! -f $config ]]; then
  echo "error: no config: ${config}"
  exit 1
fi
echo "host=db1"
```

```text
deploy-db.sh:4:3 warning error message written to standard output: add >&2 [error-to-stdout]
```

With no config, a caller that reads the host with
`host=$(bash deploy-db.sh nope)` gets the error message,
`error: no config: nope`, as its host, and a pipe counts it as a line of
data.

## How to fix it

Write the message to standard error: `echo "error: no config" >&2`, or call
a `die` function that redirects once. Prefer `>&2` to `>/dev/stderr`: the
latter opens the file again, so when the caller sends standard error to a
file (`2>err.log`), each message truncates it and erases the ones before.

### Compliant solution

```bash
#!/usr/bin/env bash
config=$1
if [[ ! -f $config ]]; then
  echo "error: no config: ${config}" >&2
  exit 1
fi
echo "host=db1"
```

The message still reaches the terminal, on standard error, and the caller
gets no host, nothing on standard output, and a failure (status 1).

## What bashq reports

An `echo` or `printf` writing to standard output, when:

- its text reads as an error message: it starts with `error`, `fatal`,
  `failed`, `failure`, `cannot`, `can't`, `could not`, `couldn't` or
  `unable to` (any case, as a word), or holds `error:`;
- or it comes right before an `exit` or a `return` with a non-zero status,
  in the same block: the message of a failure, `usage:` included.

`usage.sh`:

```bash
#!/usr/bin/env bash
if [[ $# -eq 0 ]]; then
  echo "usage: usage.sh <file>"
  exit 2
fi
```

```text
usage.sh:3:3 warning error message written to standard output: add >&2 [error-to-stdout]
```

## What is not reported

- output redirected to standard error (`>&2`, `1>&2`, `>/dev/stderr`) or
  elsewhere, by the command itself or around its block, loop or function
  (`die() { …; } >&2`);
- output captured by `$( … )` or piped;
- a text right before `return 0` or `exit 0`: the function succeeds, and the
  text is its result, `echo "ERROR no answer"; return 0`;
- `usage:` on its own, before an `exit 0`: a `--help` rightly prints it to
  standard output.

```bash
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

None of these is reported. The three messages, `error: one`,
`error: two` and `fatal: three`, go to standard error; nothing is left on
standard output, and the script fails (status 1). `--help` prints its
usage on standard output and succeeds.

When standard error is a file, `>/dev/stderr` opens it again, from its
start: the message written before is lost. Run with `2>err.log`, the
script leaves `error: two` and `fatal: three` in `err.log`, and
`error: one` is gone; two messages written with `>&2` both stay.

## Resources

- [POSIX: stderr](https://pubs.opengroup.org/onlinepubs/9699919799/functions/stderr.html):
  "standard error (for writing diagnostic output)".
- [Google Shell Style Guide: STDOUT vs STDERR](https://google.github.io/styleguide/shellguide.html#stdout-vs-stderr):
  "All error messages should go to STDERR."
