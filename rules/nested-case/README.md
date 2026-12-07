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
bash runs both forms the same way.

### Noncompliant code example

```bash file=cli.sh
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

```console
$ bashq check --rule nested-case cli.sh
cli.sh:4:5 warning case inside a case: move the inner one to a function [nested-case]

✗ 1 issue: nested-case 1 (1 file, 0 functions)
$ bash cli.sh deploy prod
deploy to production
$ bash cli.sh deploy
deploy to staging
$ bash cli.sh build; echo "exit status: $?"
usage: cli.sh deploy [prod]
exit status: 2
```

## How to fix it

Move the inner `case` to a function named after what it decides, and call
it from the branch.

### Compliant solution

```bash file=cli.sh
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

The function decides as the inner `case` did, for every argument:

```console
$ bashq check --rule nested-case cli.sh
✓ No issues (1 file, 1 function)
$ bash cli.sh deploy prod
deploy to production
$ bash cli.sh deploy
deploy to staging
$ bash cli.sh build; echo "exit status: $?"
usage: cli.sh deploy [prod]
exit status: 2
```

## What bashq reports

A `case` in a branch of another `case`, directly or in a `$( … )` of the
branch:

```bash file=subst.sh
#!/usr/bin/env bash
case "$1" in
  deploy) target="$(case "$2" in prod) echo production ;; *) echo staging ;; esac)" ;;
  *) exit 2 ;;
esac
echo "${target}"
```

```console
$ bashq check --rule nested-case subst.sh
subst.sh:3:21 warning case inside a case: move the inner one to a function [nested-case]

✗ 1 issue: nested-case 1 (1 file, 0 functions)
```

Each inner `case` is reported once: three levels give two findings.

```bash file=deep.sh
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

```console
$ bashq check --rule nested-case deep.sh
deep.sh:4:5 warning case inside a case: move the inner one to a function [nested-case]
deep.sh:6:9 warning case inside a case: move the inner one to a function [nested-case]

✗ 2 issues: nested-case 2 (1 file, 0 functions)
```

## What is not reported

A `case` in a function declared inside a branch is that function's: it is
not reported.

```bash file=define.sh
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

```console
$ bashq check --rule nested-case define.sh
✓ No issues (1 file, 1 function)
```

## Resources

- [Bash manual: Conditional Constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
  (`case`).
