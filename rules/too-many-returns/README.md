[Documentation](../../docs/README.md) › [Rules](../README.md) › `too-many-returns`

# too-many-returns

| Reports | Default |
| --- | --- |
| a function has too many return and exit | on, max 5 |

## Why is this an issue?

Each `return` and `exit` is a way out of the function that a reader has to
keep in mind, and a place where the code at the end of the function does
not run. With many of them, the cleanup at the end (a temporary directory
to remove, a lock to release) is skipped on most of the failures, and
nobody notices until the disk fills up.

### Noncompliant code example

The function removes its work directory at the end, but each of its seven
ways out leaves before it:

```bash
#!/usr/bin/env bash
install::run() {
  local work
  work="$(mktemp -d)"
  echo "${work}" >work.txt
  [[ -n $1 ]] || return 2
  [[ -f $1 ]] || return 1
  tar -xzf "$1" -C "${work}" 2>/dev/null || return 1
  [[ -x ${work}/configure ]] || return 1
  (cd "${work}" && ./configure) || return 1
  make -C "${work}" || return 1
  if [[ -n ${2:-} ]]; then exit 3; fi
  rm -rf "${work}"
}
```

bashq reports it:

```text
lib.sh:2 warning install::run has 7 return and exit statements (max 5) [too-many-returns]
```

Given a file that is not an archive, `tar` fails, the function returns 1
there, and the `rm -rf` at its end never runs: the work directory that
`mktemp -d` made is left behind.

## How to fix it

Validate the arguments once at the top, move the steps that each fail in
their own way to a function, and keep one way out after the cleanup. Where
a check only passes an error on, `set -e` can stop the script instead.

### Compliant solution

```bash
#!/usr/bin/env bash
install::build() {
  tar -xzf "$1" -C "$2" 2>/dev/null && [[ -x $2/configure ]] &&
    (cd "$2" && ./configure) && make -C "$2"
}
install::run() {
  [[ -f ${1:-} ]] || { echo "usage: install::run <archive>" >&2; return 2; }
  local work status=0
  work="$(mktemp -d)"
  echo "${work}" >work.txt
  install::build "$1" "${work}" || status=$?
  rm -rf "${work}"
  return "${status}"
}
```

bashq reports nothing. With the same archive, the function still fails,
but it removes its work directory first: the failure only sets `status`,
which the function returns after the cleanup.

## What bashq reports

A function with more `return` and `exit` statements than the max: 5 pass,
6 are reported. Every `return` and `exit` in the body counts, in guards
(`|| return 1`) too. The finding is on the line of the function's name.

```bash
f() {
  a || return 1; b || return 2; c || return 3; d || exit 4; e || exit 5; return 0
}
```

```text
six.sh:1 warning f has 6 return and exit statements (max 5) [too-many-returns]
```

Without `e || exit 5`, the function has 5, and passes.

## What is not reported

- the `return`s of a function declared inside another one: they count for
  that function, not for the one around it;
- the code outside functions.

With a max of 1, bashq reports `outer` with 2, on line 1, and `inner` with
3, on line 3; the three `exit`s of the top level are not counted.

```bash
outer() {
  a || return 1
  inner() { return 1; return 2; return 3; }
  return 0
}
[[ -n $1 ]] || exit 1
[[ -n $2 ]] || exit 2
exit 0
```

## Resources

- [Bash manual: `return`](https://www.gnu.org/software/bash/manual/bash.html#index-return)
  and [`exit`](https://www.gnu.org/software/bash/manual/bash.html#index-exit)
