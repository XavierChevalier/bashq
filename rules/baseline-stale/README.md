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

`clean` writes to two fixed paths in `/tmp`, and the baseline tolerates
both:

```bash file=clean.sh
#!/usr/bin/env bash
clean() {
  rm -rf /tmp/build
  rm -rf /tmp/cache
}
clean
```

```console
$ bashq baseline --rule hardcoded-tmp --baseline baseline.tsv clean.sh >/dev/null && grep clean baseline.tsv
hardcoded-tmp	clean.sh	clean	2
$ bashq check --rule hardcoded-tmp --baseline baseline.tsv clean.sh; echo "exit status: $?"
✓ No issues (1 file, 1 function; 2 baselined)
exit status: 0
```

Then one of them goes, and the baseline still tolerates two:

```bash file=clean.sh
#!/usr/bin/env bash
clean() {
  rm -rf /tmp/build
}
clean
```

```console
$ bashq check --rule hardcoded-tmp --baseline baseline.tsv clean.sh; echo "exit status: $?"
clean.sh:3 error clean: baseline tolerates hardcoded-tmp at 2, the code is now at 1: lower the row (bashq baseline) [baseline-stale]

✗ 1 issue: baseline-stale 1 (1 file, 1 function; 1 baselined)
exit status: 1
```

## How to fix it

Run `bashq baseline` to rewrite the baseline, and commit it with the
improvement.

### Compliant solution

```console
$ bashq baseline --rule hardcoded-tmp --baseline baseline.tsv clean.sh >/dev/null && grep clean baseline.tsv
hardcoded-tmp	clean.sh	clean	1
$ bashq check --rule hardcoded-tmp --baseline baseline.tsv clean.sh; echo "exit status: $?"
✓ No issues (1 file, 1 function; 1 baselined)
exit status: 0
```

The debt paid off cannot come back: the second path, back in the code,
fails the check.

```bash file=clean.sh
#!/usr/bin/env bash
clean() {
  rm -rf /tmp/build
  rm -rf /tmp/cache
}
clean
```

```console
$ bashq check --rule hardcoded-tmp --baseline baseline.tsv clean.sh; echo "exit status: $?"
clean.sh:3:10 warning /tmp/build is a fixed path in /tmp, where any user can create it first: make it with mktemp (baseline allows 1) [hardcoded-tmp]
clean.sh:4:10 warning /tmp/cache is a fixed path in /tmp, where any user can create it first: make it with mktemp (baseline allows 1) [hardcoded-tmp]

✗ 2 issues: hardcoded-tmp 2 (1 file, 1 function)
exit status: 1
```

## What bashq reports

A row that tolerates more than the code needs: a count of findings that
went down (lower the row), a finding that is gone (remove the row), a
measure the function is now under (lower the row). The finding names the
function (`file` for a file-wide row) and is on the line of the first
finding the row still covers, or on line 1 when none is left; its severity
is `error`, and it fails the check.

```bash file=clean.sh
#!/usr/bin/env bash
clean() {
  :
}
clean
```

```console
$ bashq check --rule hardcoded-tmp --baseline baseline.tsv clean.sh; echo "exit status: $?"
clean.sh:1 error clean: baseline tolerates hardcoded-tmp, the code no longer needs it: remove the row (bashq baseline) [baseline-stale]

✗ 1 issue: baseline-stale 1 (1 file, 1 function)
exit status: 1
```

A function that got simpler:

```bash file=check.sh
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

```console
$ bashq baseline --rule cognitive-complexity --max cognitive-complexity=1 --baseline measures.tsv check.sh >/dev/null && grep check measures.tsv
cognitive-complexity	check.sh	check	3
$ printf '#!/usr/bin/env bash\ncheck() {\n  if [[ -z "$1" && -z "$2" ]]; then\n    return 1\n  fi\n}\ncheck "$@"\n' >check.sh
$ bashq check --rule cognitive-complexity --max cognitive-complexity=1 --baseline measures.tsv check.sh; echo "exit status: $?"
check.sh:2 error check: baseline tolerates cognitive-complexity at 3, the code is now at 2: lower the row (bashq baseline) [baseline-stale]

✗ 1 issue: baseline-stale 1 (1 file, 1 function; 1 baselined)
exit status: 1
```

The rule always runs when there is a baseline, and a
[disable comment](../../docs/disable.md) cannot turn it off: the comment is itself
reported.

```bash file=clean.sh
#!/usr/bin/env bash
# bashq-disable-next-line baseline-stale -- later
clean() {
  :
}
clean
```

```console
$ bashq check --rule hardcoded-tmp --baseline baseline.tsv clean.sh; echo "exit status: $?"
clean.sh:1 error clean: baseline tolerates hardcoded-tmp, the code no longer needs it: remove the row (bashq baseline) [baseline-stale]
clean.sh:2 error bashq-disable-next-line turns off baseline-stale, which no comment can turn off: remove it [disable-directive]

✗ 2 issues: baseline-stale 1, disable-directive 1 (1 file, 1 function)
exit status: 1
```

## What is not reported

- a run with `--no-ratchet`, which turns the rule off for that run;
- a run with no baseline (`--no-baseline`, or none configured);
- a row of a rule that did not run (turned off, or left out by `--rule`),
  of a path that was not analysed, or of a path the rule excludes.

```bash file=clean.sh
#!/usr/bin/env bash
clean() {
  :
}
clean
```

```console
$ bashq check --rule hardcoded-tmp --baseline baseline.tsv --no-ratchet clean.sh; echo "exit status: $?"
✓ No issues (1 file, 1 function)
exit status: 0
$ bashq check --rule hardcoded-tmp --no-baseline clean.sh; echo "exit status: $?"
✓ No issues (1 file, 1 function)
exit status: 0
$ bashq check --rule magic-number --baseline baseline.tsv clean.sh; echo "exit status: $?"
✓ No issues (1 file, 1 function)
exit status: 0
$ bashq check --rule hardcoded-tmp --baseline baseline.tsv check.sh; echo "exit status: $?"
✓ No issues (1 file, 1 function)
exit status: 0
```

## Resources

- [Baseline and ratchet](../../docs/baseline.md): what a row holds, and what fails
  the check.
