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

```bash
#!/usr/bin/env bash
set -euo pipefail
# TODO: retry the upload
echo "uploaded"
```

Off by default, the rule reports nothing until it is turned on, by
`--rule todo-comment` or in the closest `.bashq.yaml`:

```yaml
rules:
  todo-comment: {enabled: true}
```

Then bashq reports the marker:

```text
deploy.sh:3:1 note TODO comment: finish the work, or track it in an issue [todo-comment]
```

## How to fix it

Do the work, or open an issue and link it from the comment.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
# The upload is not retried: https://github.com/example/deploy/issues/12
echo "uploaded"
```

bashq does not report it.

## What bashq reports

Each of the four markers, as a word, in a comment:

```bash
#!/usr/bin/env bash
# TODO: later
# FIXME: later
# XXX: later
# HACK: later
```

bashq reports the four, each on its line, with the marker it found.

## What is not reported

A marker inside a longer word, such as `TODOS` or `HACKING`:

```bash
#!/usr/bin/env bash
# TODOS are tracked in HACKING.md
```

bashq does not report it.
