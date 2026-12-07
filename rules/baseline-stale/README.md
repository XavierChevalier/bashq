[Documentation](../../docs/README.md) › [Rules](../README.md) › `baseline-stale`

# baseline-stale

| Reports | Default |
| --- | --- |
| a baseline row tolerates more than the code needs: lower it | always, with a baseline |

## Why is this an issue?

A [baseline](../../docs/baseline.md) row tolerates the debt a function had when the
baseline was written. When the function gets better, a finding gone or a
measure lower, the row still tolerates the old debt: the next change can
bring it back, and the check passes. The debt paid off comes back
unnoticed. This rule makes no claim about bash: it judges bashq's own
baseline file.

### Noncompliant code example

`clean`, in `clean.sh`, writes to two fixed paths in `/tmp`, and the
baseline tolerates both:

```bash
#!/usr/bin/env bash
clean() {
  rm -rf /tmp/build
  rm -rf /tmp/cache
}
clean
```

`bashq baseline --rule hardcoded-tmp` writes the row

```text
hardcoded-tmp	clean.sh	clean	2
```

and the check passes, with the two findings baselined.

Then one of them goes, and the baseline still tolerates two:

```bash
#!/usr/bin/env bash
clean() {
  rm -rf /tmp/build
}
clean
```

The check fails, with status 1:

```text
clean.sh:3 error clean: baseline tolerates hardcoded-tmp at 2, the code is now at 1: lower the row (bashq baseline) [baseline-stale]
```

## How to fix it

Run `bashq baseline` to rewrite the baseline, and commit it with the
improvement.

### Compliant solution

`bashq baseline --rule hardcoded-tmp` lowers the row to 1:

```text
hardcoded-tmp	clean.sh	clean	1
```

and the check passes again. The debt paid off cannot come back: with the
second path back in the code, the check fails with status 1, and reports
both paths, since the row allows one:

```text
clean.sh:3:10 warning /tmp/build is a fixed path in /tmp, where any user can create it first: make it with mktemp (baseline allows 1) [hardcoded-tmp]
clean.sh:4:10 warning /tmp/cache is a fixed path in /tmp, where any user can create it first: make it with mktemp (baseline allows 1) [hardcoded-tmp]
```

## What bashq reports

A row that tolerates more than the code needs: a count of findings that
went down (lower the row), a finding that is gone (remove the row), a
measure the function is now under (lower the row). The finding names the
function (`file` for a file-wide row) and is on the line of the first
finding the row still covers, or on line 1 when none is left; its severity
is `error`, and it fails the check. With both paths gone from `clean`:

```bash
#!/usr/bin/env bash
clean() {
  :
}
clean
```

the row is reported on line 1:

```text
clean.sh:1 error clean: baseline tolerates hardcoded-tmp, the code no longer needs it: remove the row (bashq baseline) [baseline-stale]
```

A function that got simpler, `check` in `check.sh`:

```bash
#!/usr/bin/env bash
check() {
  if [[ -z "$1" ]]; then
    if [[ -z "$2" ]]; then
      return 1
    fi
  fi
}
check "$@"
```

baselined with `--max cognitive-complexity=1` at 3, then rewritten:

```bash
#!/usr/bin/env bash
check() {
  if [[ -z "$1" && -z "$2" ]]; then
    return 1
  fi
}
check "$@"
```

```text
check.sh:2 error check: baseline tolerates cognitive-complexity at 3, the code is now at 2: lower the row (bashq baseline) [baseline-stale]
```

The rule always runs when there is a baseline, and a
[disable comment](../../docs/disable.md) cannot turn it off: the comment is itself
reported, and the row still is.

```bash
#!/usr/bin/env bash
# bashq-disable-next-line baseline-stale -- later
clean() {
  :
}
clean
```

```text
clean.sh:1 error clean: baseline tolerates hardcoded-tmp, the code no longer needs it: remove the row (bashq baseline) [baseline-stale]
clean.sh:2 error bashq-disable-next-line turns off baseline-stale, which no comment can turn off: remove it [disable-directive]
```

## What is not reported

- a run with `--no-ratchet`, which turns the rule off for that run;
- a run with no baseline (`--no-baseline`, or none configured);
- a row of a rule that did not run (turned off, or left out by `--rule`),
  of a path that was not analysed, or of a path the rule excludes.

With the row of `clean` above and the `clean` that needs none, the check
passes with `--no-ratchet`, with `--no-baseline`, with `--rule
magic-number`, and on `check.sh` alone.

## Resources

- [Baseline and ratchet](../../docs/baseline.md): what a row holds, and what fails
  the check.
