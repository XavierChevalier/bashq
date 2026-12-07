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

```bash file=lib.sh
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

bashq reports it; given a file that is not an archive, the function fails
and leaves its work directory behind:

```console
$ bashq check --rule too-many-returns lib.sh
lib.sh:2 warning install::run has 7 return and exit statements (max 5) [too-many-returns]

✗ 1 issue: too-many-returns 1 (1 file, 1 function)
$ echo "not an archive" >app.tar.gz
$ TMPDIR=$PWD bash -c 'source lib.sh; install::run app.tar.gz'; echo "exit status: $?"
exit status: 1
$ [[ -d $(cat work.txt) ]] && echo "work directory left behind"
work directory left behind
```

## How to fix it

Validate the arguments once at the top, move the steps that each fail in
their own way to a function, and keep one way out after the cleanup. Where
a check only passes an error on, `set -e` can stop the script instead.

### Compliant solution

```bash file=lib.sh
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

The same failure, and the work directory is gone:

```console
$ bashq check --rule too-many-returns lib.sh
✓ No issues (1 file, 2 functions)
$ TMPDIR=$PWD bash -c 'source lib.sh; install::run app.tar.gz' || echo "failed"
failed
$ [[ -d $(cat work.txt) ]] || echo "work directory removed"
work directory removed
```

## What bashq reports

A function with more `return` and `exit` statements than the max: 5 pass,
6 are reported. Every `return` and `exit` in the body counts, in guards
(`|| return 1`) too. The finding is on the line of the function's name.

```console
$ printf 'f() {\n  a || return 1; b || return 2; c || return 3; d || exit 4; return 0\n}\n' >five.sh
$ bashq check --rule too-many-returns five.sh
✓ No issues (1 file, 1 function)
$ printf 'f() {\n  a || return 1; b || return 2; c || return 3; d || exit 4; e || exit 5; return 0\n}\n' >six.sh
$ bashq check --rule too-many-returns six.sh
six.sh:1 warning f has 6 return and exit statements (max 5) [too-many-returns]

✗ 1 issue: too-many-returns 1 (1 file, 1 function)
```

## What is not reported

- the `return`s of a function declared inside another one: they count for
  that function, not for the one around it;
- the code outside functions.

With a max of 1, bashq prints each count: `outer` has 2, `inner` 3, and the
three `exit`s of the top level are not counted.

```bash file=nested.sh
outer() {
  a || return 1
  inner() { return 1; return 2; return 3; }
  return 0
}
[[ -n $1 ]] || exit 1
[[ -n $2 ]] || exit 2
exit 0
```

```console
$ bashq check --rule too-many-returns --max too-many-returns=1 nested.sh
nested.sh:1 warning outer has 2 return and exit statements (max 1) [too-many-returns]
nested.sh:3 warning inner has 3 return and exit statements (max 1) [too-many-returns]

✗ 2 issues: too-many-returns 2 (1 file, 2 functions)
```

## Resources

- [Bash manual: `return`](https://www.gnu.org/software/bash/manual/bash.html#index-return)
  and [`exit`](https://www.gnu.org/software/bash/manual/bash.html#index-exit)
