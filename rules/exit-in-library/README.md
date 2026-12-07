[Documentation](../../docs/README.md) › [Rules](../README.md) › `exit-in-library`

# exit-in-library

| Reports | Default |
| --- | --- |
| a library function exits the script that sourced it | on |

## Why is this an issue?

A function of a library calls `exit`. A library runs in the shell of the
script that sources it, so `exit` ends that script, not just the function.
The script cannot handle the error: it cannot try something else, report
it its own way, or clean up what it started.

### Noncompliant code example

The library `lib/net.sh`:

```bash
# Fetches a URL, or fails.
net::fetch() {
  if [[ $1 != http://* ]]; then
    echo "not a URL: $1" >&2
    exit 1
  fi
  echo "fetched $1"
}
```

The script that sources it, `main.sh`, tries a mirror when the fetch fails,
and removes its work file at the end:

```bash
#!/usr/bin/env bash
source lib/net.sh
touch work.tmp
net::fetch "ftp://example.org" || net::fetch "http://mirror.example.org" || echo "both failed"
rm -f work.tmp
echo "cleaned up"
```

The first fetch ends the whole script with status 1, after printing
`not a URL: ftp://example.org`: the mirror is never tried, and
`work.tmp` stays behind.

## How to fix it

Return a status, and let the caller decide what a failure means:
`net::fetch "$url" || exit 1` where the script wants to stop.

### Compliant solution

```bash
# Fetches a URL, or fails.
net::fetch() {
  if [[ $1 != http://* ]]; then
    echo "not a URL: $1" >&2
    return 1
  fi
  echo "fetched $1"
}
```

`main.sh` now gets the failure back: it fetches from the mirror, removes
`work.tmp`, and ends with status 0. A caller that wants to stop still can,
with the status it gets back: in
`net::fetch ftp://example.org || exit 1`, the script ends with status 1.

## What bashq reports

An `exit` in a function of a library. A library is defined as for
[`library-side-effects`](../library-side-effects/README.md): a file with no shebang
that defines at least one function and does not read the script's
arguments outside its functions.

```text
lib/net.sh:5:5 warning exit in a library function ends the script that sourced it, which cannot handle the error: return a status instead [exit-in-library]
```

## What is not reported

- `exit` in a subshell, `( … )` or `$( … )`: it only ends the subshell,
  and the function goes on;
- a script, a file with a shebang: it may exit from its own functions,
  `die() { echo "$1" >&2; exit 1; }` is fine there.

In this library, both `exit`s end a subshell only: `net::host ftp://x`
prints `host: none`, and the script that called it goes on.

```bash
# Prints the host of a URL, or "none".
net::host() {
  local host
  host="$(case $1 in http://*) echo "${1#http://}" ;; *) exit 1 ;; esac)"
  ( [[ -n ${host} ]] || exit 1 ) || host="none"
  echo "host: ${host}"
}
```

This script exits from its own function: run with no argument, it prints
its usage and ends with status 1, which is what it means to do.

```bash
#!/usr/bin/env bash
die() { echo "$1" >&2; exit 1; }
[[ -n ${1:-} ]] || die "usage: die.sh <name>"
echo "hello $1"
```

## Resources

- [Bash manual: Bourne Shell Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins):
  `.` (`source`) reads and runs the file "in the current shell context",
  and `exit` exits the shell.
