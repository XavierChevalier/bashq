[Documentation](../../docs/README.md) › [Rules](../README.md) › `case-branch-length`

# case-branch-length

| Reports | Default |
| --- | --- |
| a branch of a case is too long | on, max 10 |

## Why is this an issue?

A `case` reads as a table: each value, and what it does. A long branch
breaks the table: the next patterns are a screen away, and the branch is a
function without a name, that nothing else can call or test. The rule makes
no claim about what bash does; it bounds a length.

### Noncompliant code example

`cli.sh`, whose `deploy` branch runs 16 steps:

```bash
#!/usr/bin/env bash
cli() {
  case $1 in
    deploy)
      echo "step 1 of $2"
      echo "step 2 of $2"
      echo "step 3 of $2"
      echo "step 4 of $2"
      echo "step 5 of $2"
      echo "step 6 of $2"
      echo "step 7 of $2"
      echo "step 8 of $2"
      echo "step 9 of $2"
      echo "step 10 of $2"
      echo "step 11 of $2"
      echo "step 12 of $2"
      echo "step 13 of $2"
      echo "step 14 of $2"
      echo "step 15 of $2"
      echo "step 16 of $2"
      ;;
    *) return 2 ;;
  esac
}
cli "$@"
```

```text
cli.sh:4:5 warning case branch deploy) is 18 lines long (max 10) [case-branch-length]
```

## How to fix it

Move the body of the branch to a function, so that the `case` reads as a
table of what each value does: `deploy) cmd::deploy "$@" ;;`.

### Compliant solution

```bash
#!/usr/bin/env bash
cmd::deploy() {
  echo "step 1 of $1"
  echo "step 2 of $1"
  echo "step 3 of $1"
  echo "step 4 of $1"
  echo "step 5 of $1"
  echo "step 6 of $1"
  echo "step 7 of $1"
  echo "step 8 of $1"
  echo "step 9 of $1"
  echo "step 10 of $1"
  echo "step 11 of $1"
  echo "step 12 of $1"
  echo "step 13 of $1"
  echo "step 14 of $1"
  echo "step 15 of $1"
  echo "step 16 of $1"
}
cli() {
  case $1 in
    deploy) cmd::deploy "${@:2}" ;;
    *) return 2 ;;
  esac
}
cli "$@"
```

bashq reports nothing, and `bash cli.sh deploy v1.2` prints the same 16
lines as before, `step 1 of v1.2` to `step 16 of v1.2`: the function gets
the arguments after the value, so its `$1` is the branch's `$2`.

## What bashq reports

A branch longer than the max, in lines, from its pattern to its `;;`: 10
pass, 11 are reported. The finding is on the pattern, which it quotes as
written.

A branch of 9 commands is 11 lines long:

```bash
case $1 in
  deploy | ship)
    echo 1
    # ... echo 2 to echo 8
    echo 9
    ;;
esac
```

```text
over.sh:2:3 warning case branch deploy | ship) is 11 lines long (max 10) [case-branch-length]
```

With 8 commands, it is 10 lines long, and passes.

## What is not reported

The blank lines after the last branch: without its `;;`, a branch ends at
its last command, and the lines up to `esac` do not count. This one is 11
lines, from `deploy)` to `echo 10`:

```bash
case $1 in
  deploy)
    echo 1
    # ... echo 2 to echo 9
    echo 10


esac
```

```text
last.sh:2:3 warning case branch deploy) is 11 lines long (max 10) [case-branch-length]
```

## Resources

- [Bash manual: `case`](https://www.gnu.org/software/bash/manual/bash.html#index-case)
