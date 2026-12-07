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

```bash file=cli.sh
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

```console
$ bashq check --rule case-branch-length cli.sh
cli.sh:4:5 warning case branch deploy) is 18 lines long (max 10) [case-branch-length]

✗ 1 issue: case-branch-length 1 (1 file, 1 function)
$ bash cli.sh deploy v1.2 >before.txt; tail -n 1 before.txt
step 16 of v1.2
```

## How to fix it

Move the body of the branch to a function, so that the `case` reads as a
table of what each value does: `deploy) cmd::deploy "$@" ;;`.

### Compliant solution

```bash file=cli.sh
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

The branch moved to a function prints the same 16 lines:

```console
$ bashq check --rule case-branch-length cli.sh
✓ No issues (1 file, 2 functions)
$ bash cli.sh deploy v1.2 | cmp - before.txt && echo "same output"
same output
```

## What bashq reports

A branch longer than the max, in lines, from its pattern to its `;;`: 10
pass, 11 are reported. The finding is on the pattern, which it quotes as
written.

```console
$ { echo 'case $1 in'; echo '  deploy)'; for i in $(seq 8); do echo "    echo $i"; done; echo '    ;;'; echo 'esac'; } >at.sh
$ bashq check --rule case-branch-length at.sh
✓ No issues (1 file, 0 functions)
$ { echo 'case $1 in'; echo '  deploy | ship)'; for i in $(seq 9); do echo "    echo $i"; done; echo '    ;;'; echo 'esac'; } >over.sh
$ bashq check --rule case-branch-length over.sh
over.sh:2:3 warning case branch deploy | ship) is 11 lines long (max 10) [case-branch-length]

✗ 1 issue: case-branch-length 1 (1 file, 0 functions)
```

## What is not reported

The blank lines after the last branch: without its `;;`, a branch ends at
its last command, and the lines up to `esac` do not count. This one is 11
lines:

```console
$ { echo 'case $1 in'; echo '  deploy)'; for i in $(seq 10); do echo "    echo $i"; done; printf '\n\nesac\n'; } >last.sh
$ bashq check --rule case-branch-length last.sh
last.sh:2:3 warning case branch deploy) is 11 lines long (max 10) [case-branch-length]

✗ 1 issue: case-branch-length 1 (1 file, 0 functions)
```

## Resources

- [Bash manual: `case`](https://www.gnu.org/software/bash/manual/bash.html#index-case)
