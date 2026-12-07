[Documentation](../../docs/README.md) › [Rules](../README.md) › `disable-directive`

# disable-directive

| Reports | Default |
| --- | --- |
| a bashq-disable comment with no reason, an unknown rule, or nothing to turn off | always |

## Why is this an issue?

A [disable comment](../../docs/disable.md) turns a finding off where it is, and
says why next to it. Without the reason, the reader and the reviewer cannot
tell an accepted finding from a hidden one. With a misspelled rule, the
author believes a finding is accepted when nothing is turned off. And a
comment left behind once the code no longer breaks the rule waits for the
next change to that line: a new finding there is turned off unseen. This
rule makes no claim about bash, to which these comments are comments: it
judges the comments.

### Noncompliant code example

```bash file=deploy.sh
#!/usr/bin/env bash
# bashq-disable-next-line magic-number
(( timeout = retries * 86400 ))
```

The comment has no reason: bashq reports it, and it turns nothing off.

```console
$ bashq check --rule magic-number deploy.sh
deploy.sh:2 error bashq-disable-next-line has no reason: say why after " -- ", e.g. # bashq-disable-next-line magic-number -- <why> [disable-directive]
deploy.sh:3:24 note 86400 is a magic number: name it with a readonly constant [magic-number]

✗ 2 issues: disable-directive 1, magic-number 1 (1 file, 0 functions)
```

## How to fix it

Say why after ` -- `, name a rule that exists (`bashq rules` lists them),
and remove the comments that turn nothing off.

### Compliant solution

```bash file=deploy.sh
#!/usr/bin/env bash
# bashq-disable-next-line magic-number -- 86400 is the API's own unit
(( timeout = retries * 86400 ))
```

```console
$ bashq check --rule magic-number deploy.sh; echo "exit status: $?"
✓ No issues (1 file, 0 functions; 1 disabled)
exit status: 0
```

## What bashq reports

A comment that has no reason after ` -- `; that names no rule, or a rule
that does not exist; that names a rule no comment can turn off
(`disable-directive`, [`parse-error`](../parse-error/README.md),
[`baseline-stale`](../baseline-stale/README.md)); or that turns off nothing, the code
no longer breaking the rule. Such a comment turns nothing off, and the
finding is on its line, with the severity `error`.

```console
$ sed -i 's/magic-number -- .*/magic-numbers -- the unit/' deploy.sh
$ bashq check --rule magic-number deploy.sh
deploy.sh:2 error bashq-disable-next-line turns off "magic-numbers", which is not a rule (bashq rules lists them) [disable-directive]
deploy.sh:3:24 note 86400 is a magic number: name it with a readonly constant [magic-number]

✗ 2 issues: disable-directive 1, magic-number 1 (1 file, 0 functions)
$ sed -i 's/magic-numbers -- the unit/-- the unit/' deploy.sh
$ bashq check --rule magic-number deploy.sh
deploy.sh:2 error bashq-disable-next-line names no rule: name the rules it turns off (bashq rules lists them) [disable-directive]
deploy.sh:3:24 note 86400 is a magic number: name it with a readonly constant [magic-number]

✗ 2 issues: disable-directive 1, magic-number 1 (1 file, 0 functions)
```

A comment that turns off nothing, once the code no longer breaks the rule:

```bash file=deploy.sh
#!/usr/bin/env bash
# bashq-disable-next-line magic-number -- 86400 is the API's own unit
(( timeout = retries * day ))
```

```console
$ bashq check --rule magic-number deploy.sh
deploy.sh:2 error bashq-disable-next-line turns off magic-number, but nothing here breaks it: remove it [disable-directive]

✗ 1 issue: disable-directive 1 (1 file, 0 functions)
```

Left there, it turns off the next finding on that line, unseen:

```console
$ sed -i 's/\* day/* 3600/' deploy.sh && bashq check --rule magic-number deploy.sh
✓ No issues (1 file, 0 functions; 1 disabled)
```

The rule always runs, whatever rules `--rule` chooses, and a comment cannot
turn it off:

```bash file=deploy.sh
#!/usr/bin/env bash
# bashq-disable-next-line disable-directive -- the next comment is fine
# bashq-disable-next-line magic-number
(( timeout = retries * 86400 ))
```

```console
$ bashq check --rule magic-number deploy.sh
deploy.sh:2 error bashq-disable-next-line turns off disable-directive, which no comment can turn off: remove it [disable-directive]
deploy.sh:3 error bashq-disable-next-line has no reason: say why after " -- ", e.g. # bashq-disable-next-line magic-number -- <why> [disable-directive]
deploy.sh:4:24 note 86400 is a magic number: name it with a readonly constant [magic-number]

✗ 3 issues: disable-directive 2, magic-number 1 (1 file, 0 functions)
```

## What is not reported

`--no-ratchet` skips the "turns off nothing" check for one run, as it does
for [`baseline-stale`](../baseline-stale/README.md); a comment without a reason is
still reported.

```bash file=deploy.sh
#!/usr/bin/env bash
# bashq-disable-next-line magic-number -- 86400 is the API's own unit
(( timeout = retries * day ))
```

```console
$ bashq check --rule magic-number --no-ratchet deploy.sh; echo "exit status: $?"
✓ No issues (1 file, 0 functions)
exit status: 0
$ sed -i 's/ -- .*//' deploy.sh && bashq check --rule magic-number --no-ratchet deploy.sh
deploy.sh:2 error bashq-disable-next-line has no reason: say why after " -- ", e.g. # bashq-disable-next-line magic-number -- <why> [disable-directive]

✗ 1 issue: disable-directive 1 (1 file, 0 functions)
```

A rule that did not run (turned off, excluded on that path, ShellCheck
missing, or left out by `--rule`) does not make its comments unused:

```bash file=deploy.sh
#!/usr/bin/env bash
# bashq-disable-next-line magic-number -- 86400 is the API's own unit
(( timeout = retries * day ))
```

```console
$ bashq check --rule line-length deploy.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Disable comments](../../docs/disable.md): the four comments and how they are
  checked.
