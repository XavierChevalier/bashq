[Documentation](../../docs/README.md) › [Rules](../README.md) › `functions-first`

# functions-first

| Reports | Default |
| --- | --- |
| a function is defined after code that runs | on, note |

## Why is this an issue?

A function is defined, at the top level, after code that runs. A reader
has to look for the definitions between the steps, and bash defines a
function only when it reaches its definition: a step that runs before the
definition cannot call it.

### Noncompliant code example

```bash file=sync.sh
#!/usr/bin/env bash
# Syncs the build to the server.
readonly TARGET=/srv/www
echo "syncing to ${TARGET}"
upload
upload() {
  echo "uploaded"
}
notify() {
  echo "notified"
}
```

```console
$ bashq check --rule functions-first sync.sh
sync.sh:6 note upload is defined after code that runs (line 4): define the functions first, after the constants [functions-first]
sync.sh:9 note notify is defined after code that runs (line 4): define the functions first, after the constants [functions-first]

✗ 2 issues: functions-first 2 (1 file, 2 functions)
$ bash sync.sh; echo "exit status: $?"
syncing to /srv/www
…upload: command not found
exit status: 0
```

The upload never happens, and the script still exits with 0.

## How to fix it

Move the functions up, after the constants, and the code that runs to the
end of the file, ideally in a [`main`](../main-function/README.md) function.

### Compliant solution

```bash file=sync.sh
#!/usr/bin/env bash
# Syncs the build to the server.
readonly TARGET=/srv/www
upload() {
  echo "uploaded"
}
echo "syncing to ${TARGET}"
upload
```

```console
$ bashq check --rule functions-first sync.sh
✓ No issues (1 file, 1 function)
$ bash sync.sh; echo "exit status: $?"
syncing to /srv/www
uploaded
exit status: 0
```

## What bashq reports

Every function defined at the top level after the first statement that
runs code, with the line of that statement.

## What is not reported

Assignments, declarations, `set`, `shopt`, `trap`, `umask`, `source`, `.`
and `:` do not count as code that runs: constants and setup may come
first. They call no function of the file, so the functions after them
are defined before any step needs them:

```bash file=setup.sh
#!/usr/bin/env bash
# Syncs the build to the server.
set -euo pipefail
shopt -s nullglob
trap 'echo "bye"' EXIT
umask 077
readonly TARGET=/srv/www
export MODE=fast
declare -i TRIES=3
SRC=build
source /dev/null
. /dev/null
upload() {
  echo "uploaded"
}
upload
```

```console
$ bashq check --rule functions-first setup.sh
✓ No issues (1 file, 1 function)
$ bash setup.sh; echo "exit status: $?"
uploaded
bye
exit status: 0
```

Functions defined inside other functions are not checked:

```bash file=nested.sh
#!/usr/bin/env bash
# Syncs the build to the server.
main() {
  echo "syncing"
  upload() {
    echo "uploaded"
  }
  upload
}
main "$@"
```

```console
$ bashq check --rule functions-first nested.sh
✓ No issues (1 file, 2 functions)
$ bash nested.sh
syncing
uploaded
```

## Resources

- [Google shell style guide: function location](https://google.github.io/styleguide/shellguide.html#function-location)
- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
