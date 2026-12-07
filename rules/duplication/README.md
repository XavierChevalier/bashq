[Documentation](../../docs/README.md) › [Rules](../README.md) › `duplication`

# duplication

| Reports | Default |
| --- | --- |
| a block of code is a copy of another one | on |

## Why is this an issue?

A block of code was copied from one script to another. A fix made in one
copy is not made in the other: the two scripts drift apart, and the bug
fixed in `deploy.sh` stays in `rollback.sh`. The reader has twice the code
to read, and cannot tell whether the copies differ on purpose. This rule
makes no claim about bash: it measures copies.

### Noncompliant code example

`deploy.sh`:

```bash
#!/usr/bin/env bash
echo "deploying"
echo "step 1 of the release"
echo "step 2 of the release"
echo "step 3 of the release"
echo "step 4 of the release"
echo "step 5 of the release"
echo "step 6 of the release"
echo "step 7 of the release"
echo "step 8 of the release"
echo "step 9 of the release"
echo "step 10 of the release"
echo "step 11 of the release"
echo "step 12 of the release"
echo "step 13 of the release"
echo "step 14 of the release"
echo "step 15 of the release"
```

`rollback.sh`:

```bash
#!/usr/bin/env bash
echo "rolling back"
echo "to the previous release"
echo "step 1 of the release"
echo "step 2 of the release"
echo "step 3 of the release"
echo "step 4 of the release"
echo "step 5 of the release"
echo "step 6 of the release"
echo "step 7 of the release"
echo "step 8 of the release"
echo "step 9 of the release"
echo "step 10 of the release"
echo "step 11 of the release"
echo "step 12 of the release"
echo "step 13 of the release"
echo "step 14 of the release"
echo "step 15 of the release"
```

The finding is on the later copy, `rollback.sh`, and names the earlier one:

```text
rollback.sh:4 warning 15 lines duplicate deploy.sh:3-17 [duplication]
```

## How to fix it

Move the code to a function in a library both scripts source, and call it.

### Compliant solution

`lib.sh`:

```bash
# Steps shared by deploy and rollback: source this file.
release_steps() {
  echo "step 1 of the release"
  echo "step 2 of the release"
  echo "step 3 of the release"
  echo "step 4 of the release"
  echo "step 5 of the release"
  echo "step 6 of the release"
  echo "step 7 of the release"
  echo "step 8 of the release"
  echo "step 9 of the release"
  echo "step 10 of the release"
  echo "step 11 of the release"
  echo "step 12 of the release"
  echo "step 13 of the release"
  echo "step 14 of the release"
  echo "step 15 of the release"
}
```

`deploy.sh`:

```bash
#!/usr/bin/env bash
source "$(dirname "$0")/lib.sh"
echo "deploying"
release_steps
```

`rollback.sh`:

```bash
#!/usr/bin/env bash
source "$(dirname "$0")/lib.sh"
echo "rolling back"
echo "to the previous release"
release_steps
```

The scripts print what the copies printed, line for line.

## What bashq reports

A block of at least 15 commands and keywords, spanning at least 10 lines,
that appears elsewhere, in the same file or another
([how copies are found](../../docs/metrics.md#duplicated-lines)). The finding is on
the later copy and names the earlier one. Both thresholds are set in
[`duplication`](../../docs/configuration.md#duplication). SARIF and Sonar reports
carry the earlier copy as a related location: on the two copies of the
noncompliant example, the SARIF result of `rollback.sh` has a
`relatedLocations` entry for `deploy.sh`, lines 3 to 17.

A block found in three places is reported once for each pair of copies, and
`bashq duplicates` lists every block. With a third copy, `restore.sh`,
whose block starts on line 2, `bashq check` reports three findings:

```text
restore.sh:2 warning 15 lines duplicate deploy.sh:3-17 [duplication]
rollback.sh:4 warning 15 lines duplicate deploy.sh:3-17 [duplication]
rollback.sh:4 warning 15 lines duplicate restore.sh:2-16 [duplication]
```

and `bashq duplicates` lists the three pairs:

```text
15 lines, 15 units: deploy.sh:3-17 = restore.sh:2-16
15 lines, 15 units: deploy.sh:3-17 = rollback.sh:4-18
15 lines, 15 units: restore.sh:2-16 = rollback.sh:4-18
3 duplicated blocks, 45 duplicated lines in 3 files
```

## What is not reported

A block of fewer than 15 commands and keywords, or spanning fewer than 10
lines: 14 commands on 14 lines are not reported, nor 15 commands on 5
lines (three on each line, separated by `;`).

Copies with renamed variables are not detected: `"${host}"` and
`"${server}"` are different commands.

## Resources

- [Duplicated lines](../../docs/metrics.md#duplicated-lines): how bashq finds
  copies.
