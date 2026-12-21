[Documentation](../../docs/README.md) › [Rules](../README.md) › `shellcheck`

# shellcheck

| Reports | Default |
| --- | --- |
| ShellCheck findings, one rule per SC code | on when installed |

## Why is this an issue?

[ShellCheck](https://www.shellcheck.net) finds the bugs of bash that a
reader misses: a `cd` that fails and leaves the script working in the
wrong directory, an unquoted `$@` that splits arguments with spaces. When
it is installed, `bashq check` runs it on the same files, so its findings
fail the same check, show in the same report and are tolerated by the same
baseline as bashq's own.

### Noncompliant code example

`deploy.sh`:

```bash
#!/usr/bin/env bash
deploy() {
  local dir=$1
  shift
  cd "$dir"
  rm -f -- *.log
  echo deploying in $dir
  retries=2
  echo "$(( $retries + 1 )) tries"
  for host in $@; do
    printf 'host: %s\n' "${host}"
  done
}
deploy "$@"
```

ShellCheck reports the `cd` and the unquoted `$@`:

```text
deploy.sh:5:3 warning Use 'cd ... || exit' or 'cd ... || return' in case cd fails. [SC2164]
deploy.sh:10:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]
```

Run as `bash deploy.sh missing "web 1"` with a directory that is missing,
`cd` fails, the script goes on in the caller's directory and deletes its
`.log` files, and the host `web 1` becomes two hosts, `web` and `1`; the
script still exits with status 0.

## How to fix it

Fix the code as each finding says: the message names the fix, and
[the ShellCheck wiki](https://www.shellcheck.net/wiki/) has a page per
code. When a finding is wrong for this line, turn it off with a
`# shellcheck disable=SC…` directive, or a
[bashq disable comment](../../docs/disable.md), with its reason.

### Compliant solution

```bash
#!/usr/bin/env bash
deploy() {
  local dir=$1
  shift
  cd "$dir" || return
  rm -f -- *.log
  echo "deploying in $dir"
  retries=2
  echo "$(( retries + 1 )) tries"
  for host in "$@"; do
    printf 'host: %s\n' "${host}"
  done
}
deploy "$@"
```

ShellCheck reports nothing on it. With a missing directory, the script
stops with status 1 before it deletes anything; with a directory that
exists, it deletes the logs there and prints `host: web 1`, one host.

## What bashq reports

Each comment of ShellCheck is a finding of a rule named after its code:
`SC2164`, `SC2068`… Its position and message are ShellCheck's, and its
level maps to a severity:

| ShellCheck level | bashq severity |
| --- | --- |
| error | error |
| warning | warning |
| info, style | note |

ShellCheck runs with `--severity=warning` by default (errors and warnings
only), so the `info` and `style` comments of the noncompliant example
were left out. The
[`shellcheck.args`](../../docs/configuration.md#shellcheck) you give it come after:
`--severity=style` brings them back, `-e SC1091` excludes a code.

bashq runs ShellCheck with `--external-sources` (`-x`): it reads the files a
script sources, when it can tell which (a constant path, or a `# shellcheck
source=…` directive), so a variable or a function they define is known.

On the noncompliant example, `--severity=style` adds two notes to the two
findings:

```text
deploy.sh:5:3 warning Use 'cd ... || exit' or 'cd ... || return' in case cd fails. [SC2164]
deploy.sh:7:21 note Double quote to prevent globbing and word splitting. [SC2086]
deploy.sh:9:13 note $/${} is unnecessary on arithmetic variables. [SC2004]
deploy.sh:10:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]
```

and `-e SC2164` leaves only `SC2068`. These are the comments ShellCheck
itself prints, at the same positions: `shellcheck --format=gcc
--severity=warning deploy.sh` prints the same two, and exits with status 1.

Each finding is attributed to the function it is in, so the
[baseline](../../docs/baseline.md) tolerates it per function: `bashq
baseline` records `SC2164` for the function `deploy` of `deploy.sh`.

## What is not reported

A comment turned off by a `# shellcheck disable=…` directive, which works
as usual:

```bash
  # shellcheck disable=SC2164 # the caller checks the directory
  cd "$dir"
```

Nothing when ShellCheck is not installed, or with `--shellcheck never`,
which turns it off for one run.

## Resources

- [ShellCheck](https://www.shellcheck.net) and
  [its wiki](https://www.shellcheck.net/wiki/): one page per code, such as
  [SC2164](https://www.shellcheck.net/wiki/SC2164) and
  [SC2068](https://www.shellcheck.net/wiki/SC2068).
