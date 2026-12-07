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

```bash file=lib/net.sh
# Fetches a URL, or fails.
net::fetch() {
  if [[ $1 != http://* ]]; then
    echo "not a URL: $1" >&2
    exit 1
  fi
  echo "fetched $1"
}
```

The script that sources it tries a mirror when the fetch fails, and removes
its work file at the end:

```bash file=main.sh
#!/usr/bin/env bash
source lib/net.sh
touch work.tmp
net::fetch "ftp://example.org" || net::fetch "http://mirror.example.org" || echo "both failed"
rm -f work.tmp
echo "cleaned up"
```

```console
$ bashq check --rule exit-in-library lib/net.sh
lib/net.sh:5:5 warning exit in a library function ends the script that sourced it, which cannot handle the error: return a status instead [exit-in-library]

✗ 1 issue: exit-in-library 1 (1 file, 1 function)
$ bash main.sh; echo "exit status: $?"
not a URL: ftp://example.org
exit status: 1
$ [[ -e work.tmp ]] && echo "work.tmp left behind"
work.tmp left behind
```

The first fetch ends the whole script: the mirror is never tried, and the
work file stays behind.

## How to fix it

Return a status, and let the caller decide what a failure means:
`net::fetch "$url" || exit 1` where the script wants to stop.

### Compliant solution

```bash file=lib/net.sh
# Fetches a URL, or fails.
net::fetch() {
  if [[ $1 != http://* ]]; then
    echo "not a URL: $1" >&2
    return 1
  fi
  echo "fetched $1"
}
```

```console
$ rm -f work.tmp
$ bashq check --rule exit-in-library lib/net.sh
✓ No issues (1 file, 1 function)
$ bash main.sh; echo "exit status: $?"
not a URL: ftp://example.org
fetched http://mirror.example.org
cleaned up
exit status: 0
$ [[ -e work.tmp ]] || echo "no work.tmp left"
no work.tmp left
```

A caller that wants to stop still can, with the status it gets back:

```console
$ bash -c 'source lib/net.sh; net::fetch ftp://example.org || exit 1; echo "not reached"'; echo "exit status: $?"
not a URL: ftp://example.org
exit status: 1
```

## What bashq reports

An `exit` in a function of a library. A library is defined as for
[`library-side-effects`](../library-side-effects/README.md): a file with no shebang
that defines at least one function and does not read the script's
arguments outside its functions.

## What is not reported

- `exit` in a subshell, `( … )` or `$( … )`: it only ends the subshell,
  and the function goes on;
- a script, a file with a shebang: it may exit from its own functions,
  `die() { echo "$1" >&2; exit 1; }` is fine there.

```bash file=lib/host.sh
# Prints the host of a URL, or "none".
net::host() {
  local host
  host="$(case $1 in http://*) echo "${1#http://}" ;; *) exit 1 ;; esac)"
  ( [[ -n ${host} ]] || exit 1 ) || host="none"
  echo "host: ${host}"
}
```

```console
$ bashq check --rule exit-in-library lib/host.sh
✓ No issues (1 file, 1 function)
$ bash -c 'source lib/host.sh; net::host ftp://x; echo "the script goes on"'
host: none
the script goes on
```

```bash file=die.sh
#!/usr/bin/env bash
die() { echo "$1" >&2; exit 1; }
[[ -n ${1:-} ]] || die "usage: die.sh <name>"
echo "hello $1"
```

```console
$ bashq check --rule exit-in-library die.sh
✓ No issues (1 file, 1 function)
$ bash die.sh; echo "exit status: $?"
usage: die.sh <name>
exit status: 1
```

## Resources

- [Bash manual: Bourne Shell Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins):
  `.` (`source`) reads and runs the file "in the current shell context",
  and `exit` exits the shell.
