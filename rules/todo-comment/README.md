[Documentation](../../docs/README.md) › [Rules](../README.md) › `todo-comment`

# todo-comment

| Reports | Default |
| --- | --- |
| a TODO, FIXME, XXX or HACK comment | off, note |

## Why is this an issue?

A comment holds `TODO`, `FIXME`, `XXX` or `HACK`: work left undone, that
nobody tracks. The rule makes no claim about bash, which skips comments.
It is off by default, with severity `note`: turn it on to see the work
left, or to forbid new markers with a [baseline](../../docs/baseline.md).

### Noncompliant code example

```bash file=deploy.sh
#!/usr/bin/env bash
set -euo pipefail
# TODO: retry the upload
echo "uploaded"
```

Off by default, the rule reports nothing until it is turned on, by
`--rule` or in the configuration:

```console
$ bashq check --shellcheck never deploy.sh | grep '\[todo-comment\]' || echo "no todo-comment"
no todo-comment
$ bashq check --rule todo-comment deploy.sh
deploy.sh:3:1 note TODO comment: finish the work, or track it in an issue [todo-comment]

✗ 1 issue: todo-comment 1 (1 file, 0 functions)
```

```yaml file=on/.bashq.yaml
rules:
  todo-comment: {enabled: true}
```

```console
$ cp deploy.sh on/ && cd on && bashq check --shellcheck never deploy.sh | grep '\[todo-comment\]'; cd ..
deploy.sh:3:1 note TODO comment: finish the work, or track it in an issue [todo-comment]
```

## How to fix it

Do the work, or open an issue and link it from the comment.

### Compliant solution

```bash file=deploy.sh
#!/usr/bin/env bash
set -euo pipefail
# The upload is not retried: https://github.com/example/deploy/issues/12
echo "uploaded"
```

```console
$ bashq check --rule todo-comment deploy.sh
✓ No issues (1 file, 0 functions)
```

## What bashq reports

Each of the four markers, as a word, in a comment:

```bash file=markers.sh
#!/usr/bin/env bash
# TODO: later
# FIXME: later
# XXX: later
# HACK: later
```

```console
$ bashq check --rule todo-comment markers.sh
markers.sh:2:1 note TODO comment: finish the work, or track it in an issue [todo-comment]
markers.sh:3:1 note FIXME comment: finish the work, or track it in an issue [todo-comment]
markers.sh:4:1 note XXX comment: finish the work, or track it in an issue [todo-comment]
markers.sh:5:1 note HACK comment: finish the work, or track it in an issue [todo-comment]

✗ 4 issues: todo-comment 4 (1 file, 0 functions)
```

## What is not reported

A marker inside a longer word, such as `TODOS` or `HACKING`:

```bash file=words.sh
#!/usr/bin/env bash
# TODOS are tracked in HACKING.md
```

```console
$ bashq check --rule todo-comment words.sh
✓ No issues (1 file, 0 functions)
```
