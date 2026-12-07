[Documentation](../../docs/README.md) › [Rules](../README.md) › `main-function`

# main-function

| Reports | Default |
| --- | --- |
| a long script runs its code without a main function | on, max 50 |

## Why is this an issue?

A script longer than the max (default 50 lines) does its work at the top
level instead of in a `main` function called on its last line. A reader
has to read the whole file to find where it starts, between the function
definitions, and the variables of the top level are globals that every
function of the file sees and can change. It is a convention: bash runs
both layouts alike.

### Noncompliant code example

The script below is short, so the example lowers the max to 10 with
`--max`:

```bash file=backup.sh
#!/usr/bin/env bash
# Backs up the databases.

set -euo pipefail

dump() {
  echo "dumping $1"
}

for db in users orders; do
  dump "${db}"
done
echo "backup done"
```

```console
$ bashq check --rule main-function --max main-function=10 backup.sh
backup.sh:1 warning script is 13 lines long and runs its code at the top level: move it into a main function, called last with main "$@" (max 10) [main-function]

✗ 1 issue: main-function 1 (1 file, 1 function)
$ bash backup.sh
dumping users
dumping orders
backup done
```

## How to fix it

Move the top-level code into `main() { … }`, its variables made `local`,
and end the script with `main "$@"`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
# Backs up the databases.

set -euo pipefail

dump() {
  echo "dumping $1"
}

main() {
  local db
  for db in users orders; do
    dump "${db}"
  done
  echo "backup done"
}

main "$@"
```

```console
$ bashq check --rule main-function --max main-function=10 backup.sh
✓ No issues (1 file, 2 functions)
$ bash backup.sh
dumping users
dumping orders
backup done
```

A variable of the top level is a global: any function of the file can
change it.

```bash file=globals.sh
#!/usr/bin/env bash
# Counts the files it backs up.
count=0
backup_one() {
  count=99
}
backup_one
echo "count=${count}"
```

```console
$ bash globals.sh
count=99
```

A local of `main` is gone once `main` returns. Bash scopes are dynamic,
so the functions `main` calls still see it while it runs.

```bash file=locals.sh
#!/usr/bin/env bash
# Counts the files it backs up.
main() {
  local count=0
  echo "in main count=${count}"
}
main "$@"
echo "after main count=${count-unset}"
```

```console
$ bash locals.sh
in main count=0
after main count=unset
```

## What bashq reports

A script (a file with a shebang) longer than the max whose top level runs
code. The count is the number of lines of the file: at the default max,
50 lines pass and 51 are reported.

```console
$ steps() { for ((i = 1; i <= $1; i++)); do echo "echo \"step $i\""; done; }
$ script() { printf '#!/usr/bin/env bash\n# Says hi.\n'; steps "$1"; }
$ script 48 >fifty.sh && bashq check --rule main-function fifty.sh
✓ No issues (1 file, 0 functions)
$ script 49 >fifty-one.sh && bashq check --rule main-function fifty-one.sh
fifty-one.sh:1 warning script is 51 lines long and runs its code at the top level: move it into a main function, called last with main "$@" (max 50) [main-function]

✗ 1 issue: main-function 1 (1 file, 0 functions)
```

The top level may hold, in any order, function definitions, assignments
and declarations (`readonly`, `export`, `declare`), and setup commands:
`set`, `shopt`, `trap`, `umask`, `source` and `.`. Its last statement may
call a function of the file: `main "$@"`, or the guarded forms
`[[ "${BASH_SOURCE[0]}" == "$0" ]] && main "$@"` and the same in an `if`.
Anything else, a command, a loop, an `if`, is code that runs at the top
level.

```bash file=guarded.sh
#!/usr/bin/env bash
# Backs up the databases.
set -euo pipefail
shopt -s nullglob
trap 'echo "exiting"' EXIT
umask 077
readonly A=1
export B=2
declare -i C=3
D=4
main() {
  echo "main ran"
}
if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
```

```console
$ bashq check --rule main-function --max main-function=10 guarded.sh
✓ No issues (1 file, 1 function)
```

The guarded call runs `main` when the file is run, and not when it is
sourced, by a test for instance. In a `set -e` script, prefer the `if`
form: when the file is sourced, the `&&` form ends with the status of the
false test, 1, and the sourcing shell, now under `set -e`, exits.

```console
$ bash guarded.sh
main ran
exiting
$ bash -c 'source guarded.sh; declare -F main'
main
exiting
$ printf '#!/usr/bin/env bash\n# Says hi.\nset -e\nmain() { echo "main ran"; }\n[[ "${BASH_SOURCE[0]}" == "$0" ]] && main "$@"\n' >and.sh
$ bashq check --rule main-function --max main-function=1 and.sh
✓ No issues (1 file, 1 function)
$ bash -c 'source ./and.sh; echo "after source"'; echo "exit status: $?"
exit status: 1
```

## What is not reported

A library (a file without a shebang) is not checked: it is sourced, not
run, and its top level defines what the script that sources it uses.

```console
$ steps 60 >steps.sh && bashq check --rule main-function steps.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Google shell style guide: `main`](https://google.github.io/styleguide/shellguide.html#main)
- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
