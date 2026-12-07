[Documentation](../../docs/README.md) › [Rules](../README.md) › `nested-case`

# nested-case

| Reports | Default |
| --- | --- |
| a case inside a case | on |

## Why is this an issue?

A `case` inside a branch of another `case` makes the reader hold two sets
of patterns at once, and the `;;` and `esac` of both mix: which `;;` ends
which branch is a matter of indentation. The inner choice also has no
name, so nothing says what it decides. This is a convention of layout:
both forms run the same way in bash.

### Noncompliant code example

```bash
#!/usr/bin/env bash
case "$1" in
  deploy)
    case "$2" in
      prod) echo "deploy to production" ;;
      *) echo "deploy to staging" ;;
    esac
    ;;
  *) echo "usage: cli.sh deploy [prod]" >&2; exit 2 ;;
esac
```

`cli.sh deploy prod` prints `deploy to production`, `cli.sh deploy` prints
`deploy to staging`, and any other command prints the usage and exits with
status 2. bashq reports the inner `case`:

```text
cli.sh:4:5 warning case inside a case: move the inner one to a function [nested-case]
```

## How to fix it

Move the inner `case` to a function named after what it decides, and call
it from the branch.

### Compliant solution

```bash
#!/usr/bin/env bash
deploy_target() {
  case "$1" in
    prod) echo "deploy to production" ;;
    *) echo "deploy to staging" ;;
  esac
}
case "$1" in
  deploy) deploy_target "$2" ;;
  *) echo "usage: cli.sh deploy [prod]" >&2; exit 2 ;;
esac
```

The function decides as the inner `case` did, for every argument: same
output, same status.

## What bashq reports

A `case` in a branch of another `case`, directly or in a `$( … )` of the
branch:

```bash
#!/usr/bin/env bash
case "$1" in
  deploy) target="$(case "$2" in prod) echo production ;; *) echo staging ;; esac)" ;;
  *) exit 2 ;;
esac
echo "${target}"
```

Each inner `case` is reported once: three levels give two findings, on
the `case` of line 4 and on the one of line 6.

```bash
#!/usr/bin/env bash
case "$1" in
  a)
    case "$2" in
      b)
        case "$3" in
          c) echo abc ;;
        esac
        ;;
    esac
    ;;
esac
```

## What is not reported

A `case` in a function declared inside a branch is that function's: it is
not reported.

```bash
#!/usr/bin/env bash
case "$1" in
  deploy)
    target() {
      case "$1" in prod) echo production ;; *) echo staging ;; esac
    }
    target "$2"
    ;;
esac
```

## Resources

- [Bash manual: Conditional Constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
  (`case`).
