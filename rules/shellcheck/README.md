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

```bash file=deploy.sh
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

```console requires=shellcheck
$ bashq check --rule shellcheck deploy.sh
deploy.sh:5:3 warning Use 'cd ... || exit' or 'cd ... || return' in case cd fails. [SC2164]
deploy.sh:10:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]

✗ 2 issues: shellcheck 2 (1 file, 1 function, ShellCheck)
```

The directory is missing: `cd` fails, the script goes on in the caller's
directory and deletes its logs, and the host `web 1` becomes two hosts:

```console requires=shellcheck
$ touch keep.log && bash deploy.sh missing "web 1" 2>/dev/null; [[ -e keep.log ]] || echo "keep.log is gone"
deploying in missing
3 tries
host: web
host: 1
keep.log is gone
```

## How to fix it

Fix the code as each finding says: the message names the fix, and
[the ShellCheck wiki](https://www.shellcheck.net/wiki/) has a page per
code. When a finding is wrong for this line, turn it off with a
`# shellcheck disable=SC…` directive, or a
[bashq disable comment](../../docs/disable.md), with its reason.

### Compliant solution

```bash file=deploy.sh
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

```console requires=shellcheck
$ bashq check --rule shellcheck deploy.sh
✓ No issues (1 file, 1 function, ShellCheck)
$ touch keep.log && bash deploy.sh missing "web 1" 2>/dev/null; echo "exit status: $?"; ls keep.log
exit status: 1
keep.log
$ mkdir release && bash deploy.sh release "web 1"
deploying in release
3 tries
host: web 1
```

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
only), so the `info` and `style` comments above were left out. The
[`shellcheck.args`](../../docs/configuration.md#shellcheck) you give it come after:
`--severity=style` brings them back, `-e SC1091` excludes a code, `-x`
follows sources.

```bash file=deploy.sh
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

```console requires=shellcheck
$ printf 'shellcheck:\n  args: ["--severity=style"]\n' >.bashq.yaml
$ bashq check --rule shellcheck deploy.sh
deploy.sh:5:3 warning Use 'cd ... || exit' or 'cd ... || return' in case cd fails. [SC2164]
deploy.sh:7:21 note Double quote to prevent globbing and word splitting. [SC2086]
deploy.sh:9:13 note $/${} is unnecessary on arithmetic variables. [SC2004]
deploy.sh:10:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]

✗ 4 issues: shellcheck 4 (1 file, 1 function, ShellCheck)
$ printf 'shellcheck:\n  args: ["-e", "SC2164"]\n' >.bashq.yaml
$ bashq check --rule shellcheck deploy.sh
deploy.sh:10:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]

✗ 1 issue: shellcheck 1 (1 file, 1 function, ShellCheck)
$ rm .bashq.yaml
```

These are the comments ShellCheck itself prints, at the same positions:

```console requires=shellcheck
$ shellcheck --format=gcc --severity=warning deploy.sh; echo "exit status: $?"
deploy.sh:5:3: warning: Use 'cd ... || exit' or 'cd ... || return' in case cd fails. [SC2164]
deploy.sh:10:15: error: Double quote array expansions to avoid re-splitting elements. [SC2068]
exit status: 1
```

Each finding is attributed to the function it is in, so the
[baseline](../../docs/baseline.md) tolerates it per function:

```console requires=shellcheck
$ bashq baseline --rule shellcheck --baseline baseline.tsv deploy.sh >/dev/null && grep SC2164 baseline.tsv
SC2164	deploy.sh	deploy	1
```

## What is not reported

A comment turned off by a `# shellcheck disable=…` directive, which works
as usual:

```console requires=shellcheck
$ sed -i 's/^  cd "\$dir"$/  # shellcheck disable=SC2164 # the caller checks the directory\n&/' deploy.sh
$ bashq check --rule shellcheck deploy.sh
deploy.sh:11:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]

✗ 1 issue: shellcheck 1 (1 file, 1 function, ShellCheck)
```

Nothing when ShellCheck is not installed, or with `--shellcheck never`,
which turns it off for one run:

```console requires=shellcheck
$ bashq check --rule shellcheck --shellcheck never deploy.sh
✓ No issues (1 file, 1 function)
```

## Resources

- [ShellCheck](https://www.shellcheck.net) and
  [its wiki](https://www.shellcheck.net/wiki/): one page per code, such as
  [SC2164](https://www.shellcheck.net/wiki/SC2164) and
  [SC2068](https://www.shellcheck.net/wiki/SC2068).
