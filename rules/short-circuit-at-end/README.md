[Documentation](../../docs/README.md) › [Rules](../README.md) › `short-circuit-at-end`

# short-circuit-at-end

| Reports | Default |
| --- | --- |
| a function or a script ends with test && command: it fails when the test is false | on |

## Why is this an issue?

A function returns the status of its last command. When that command is a
`test && command` list, a false test makes the list, and so the function,
return 1: under `set -e` the caller stops, `if f` takes the wrong branch,
`f || die` dies. The author meant "run the command when the test holds",
not "fail when it does not". A `cleanup` function run by `trap … EXIT` in
a `set -e` script turns a successful run into exit status 1. The same goes
for the last line of a file: the script exits 1, and a `source` of it
returns 1, which stops a `set -e` script that sources it. A script that
ends with `[[ ${BASH_SOURCE[0]} == "$0" ]] && main "$@"` fails every
`source` of it, a test's included.

### Noncompliant code example

```bash file=lib/log.sh
log::debug() {
  [[ ${DEBUG:-} == 1 ]] && echo "debug: $*" >&2
}
```

```bash file=build.sh
#!/usr/bin/env bash
set -e
source lib/log.sh
log::debug "compiling"
echo "built"
```

Without `DEBUG`, the function prints nothing and returns 1: the `set -e`
script stops before its build, `if` takes the `else` branch, and `|| die`
dies.

```console
$ bashq check --rule short-circuit-at-end lib/log.sh
lib/log.sh:2:3 warning the function ends with a test && command: it returns 1 when the test is false, which stops a set -e caller; use if … then … fi, or add return 0 [short-circuit-at-end]

✗ 1 issue: short-circuit-at-end 1 (1 file, 1 function)
$ bash build.sh; echo "exit status: $?"
exit status: 1
$ bash -c 'source lib/log.sh; log::debug "x"; echo "status: $?"'
status: 1
$ bash -c 'source lib/log.sh; if log::debug "x"; then echo "then"; else echo "else"; fi'
else
$ bash -c 'source lib/log.sh; log::debug "x" || { echo "died" >&2; exit 2; }'; echo "exit status: $?"
died
exit status: 2
```

A `cleanup` run by `trap … EXIT` turns a successful run into a failure:

```bash file=cleanup.sh
#!/usr/bin/env bash
set -e
cleanup() {
  [[ -n ${tmp:-} ]] && rm -f "${tmp}"
}
trap cleanup EXIT
echo "built"
```

```console
$ bashq check --rule short-circuit-at-end cleanup.sh
cleanup.sh:4:3 warning the function ends with a test && command: it returns 1 when the test is false, which stops a set -e caller; use if … then … fi, or add return 0 [short-circuit-at-end]

✗ 1 issue: short-circuit-at-end 1 (1 file, 1 function)
$ bash cleanup.sh; echo "exit status: $?"
built
exit status: 1
```

## How to fix it

Use an `if`, which returns 0 when its test is false, or end the function
with `return 0`. When failing is the point, say it:
`[[ -f $f ]] || return 1`.

### Compliant solution

```bash file=lib/log.sh
log::debug() {
  if [[ ${DEBUG:-} == 1 ]]; then
    echo "debug: $*" >&2
  fi
}
```

```console
$ bashq check --rule short-circuit-at-end lib/log.sh
✓ No issues (1 file, 1 function)
$ bash build.sh; echo "exit status: $?"
built
exit status: 0
$ DEBUG=1 bash build.sh; echo "exit status: $?"
debug: compiling
built
exit status: 0
```

`return 0` at the end does the same, and `|| return 1` fails on purpose:

```console
$ bash -c 'f() { [[ -n ${x:-} ]] && echo "$x"; return 0; }; f'; echo "exit status: $?"
exit status: 0
$ bash -c 'f() { [[ -f $1 ]] || return 1; }; f /nonexistent'; echo "exit status: $?"
exit status: 1
```

## What bashq reports

The last command of a function, or of a file, that is an `&&` list whose
first command is a test and whose last command acts.

- A test is `[[ … ]]`, `[ … ]`, `test`, `(( … ))`, a negated command
  (`! grep -q x f`), a check that a command exists (`command -v`, `type`,
  `hash`, `which`), a call to a predicate (`is_ci`, below), or an `&&` or
  `||` of tests.
- A command acts unless its status is its answer: a test, `grep`, `cmp`,
  `diff`, `pgrep`, `pidof`, `getent`, `id`, `ping`, `mountpoint`, `read`,
  `wait`, `kill -0`, `nc -z`, `git rev-parse` (and `diff`, `show-ref`,
  `merge-base`, `cat-file`, `ls-files`…), `systemctl is-active` (and
  `is-enabled`, `is-failed`), a call to a predicate, a check or a lookup
  (below), `return`, `true`, `false`, `:`. An assignment (`x=1`, `local`,
  `(( n += 1 ))`) and `exit` act. A `{ … }` group acts when its last
  command does: `{ usage; exit 1; }` acts, `{ echo; return 1; }` does not.
- The last command is also looked for at the end of a `{ … }` group, a
  `( … )` subshell (an `f() ( … )` body too), and each branch of an `if`
  or a `case`. Nested functions are checked on their own.

The last line of a script exits 1 when its test is false. The
`BASH_SOURCE` guard runs `main` when the script runs, and fails every
`source` of it:

```bash file=main.sh
#!/usr/bin/env bash
main() { echo "main"; }
[[ ${BASH_SOURCE[0]} == "$0" ]] && main "$@"
```

```console
$ bashq check --rule short-circuit-at-end main.sh
main.sh:3:1 warning the script ends with a test && command: it exits 1 when the test is false, and a source of it returns 1, which stops a set -e caller; use if … then … fi [short-circuit-at-end]

✗ 1 issue: short-circuit-at-end 1 (1 file, 1 function)
$ bash main.sh; echo "exit status: $?"
main
exit status: 0
$ bash -c 'source main.sh; echo "source: $?"'
source: 1
```

```bash file=run.sh
#!/usr/bin/env bash
echo "done"
[[ -n ${VERBOSE:-} ]] && echo "verbose"
```

```console
$ bashq check --rule short-circuit-at-end run.sh
run.sh:3:1 warning the script ends with a test && command: it exits 1 when the test is false, and a source of it returns 1, which stops a set -e caller; use if … then … fi [short-circuit-at-end]

✗ 1 issue: short-circuit-at-end 1 (1 file, 0 functions)
$ bash run.sh; echo "exit status: $?"
done
exit status: 1
```

The last line of a library makes its `source` return 1, which stops a
`set -e` script:

```bash file=lib/defaults.sh
defaults::level() { echo "${LEVEL}"; }
LEVEL=info
[[ -n ${VERBOSE:-} ]] && LEVEL=debug
```

```console
$ bashq check --rule short-circuit-at-end lib/defaults.sh
lib/defaults.sh:3:1 warning the library ends with a test && command: source returns 1 when the test is false, which stops a set -e script that sources it; use if … then … fi [short-circuit-at-end]

✗ 1 issue: short-circuit-at-end 1 (1 file, 1 function)
$ bash -c 'source lib/defaults.sh; echo "source: $?"'
source: 1
$ bash -c 'set -e; source lib/defaults.sh; echo "after"'; echo "exit status: $?"
exit status: 1
```

## What is not reported

- a list that ends with a test or a query (`[[ -n $x ]] && [[ -f $x ]]`,
  `[[ -f $f ]] && grep -q x "$f"`), or with `return`
  (`[[ $x ]] && return 0`): a predicate, which returns its truth on purpose;
- a list that starts with an action: `cd "$d" && [[ -f x ]] && make` fails
  when a step fails, as it should;
- `a || b`, `a && b || c`, `a && b || true`, an `if` (it returns 0 when its
  test is false), a function that ends with `return`, a list followed by
  another command, a list in a loop body, in the background, or that runs
  a command from an expansion (`[[ $x ]] && "$@"`);
- a list that prints, with `echo`, `printf`, `cat` or a function whose
  name ends with `print`, and no redirection, a variable its test reads:
  `[[ -n $branch ]] && echo "($branch)"` prints a value when there is one,
  and fails when there is none, like `grep`;
- the functions whose status is their answer, by name: the test functions
  of bashx (`test_*`) and shunit2 (`testX`), whose status is the verdict,
  and predicates. A name is cut into words on `_`, `-`, `:`, `.`, `/` and
  camelCase; a predicate has one of the words `is`, `has`, `have`, `can`,
  `should`, `must`, `needs`, `supports`, `contains`, `does`
  (`is_ready`, `git::hasChanges`), starts with `in` or `exists`
  (`in_array`), or ends with a state: `exists`, `available`, `installed`,
  `running`, `enabled`, `present`, `ready`, `alive`, `healthy`,
  `reachable`, `valid`, `empty`, `dirty`, `readable`, `writable`,
  `executable` (`file_exists`, `db_ready`), or with `p` after another word
  (`func_lalib_p`);
- in a check or a lookup, a name with one of the words `check`, `verify`,
  `validate`, `assert`, `get`, `find`, `lookup`, `locate`, `resolve`,
  `detect`, `calc` or `list`, a list that runs a command: `check_port` may
  fail when the port is closed, `get_pid` when there is no pid file. A list
  that assigns a variable, exits, writes to standard error or calls an
  error function (a name that ends with `die`, `fatal`, `abort`, `panic`,
  `bail`, `usage`, `error`, `err`, `fail`, `warn` or `warning`) is reported
  there too: `check_root() { [[ $EUID -ne 0 ]] && die "…"; }` returns 1
  for root;
- completion functions, which read `COMPREPLY` or `COMP_*`, call
  `compgen`, `compopt`, `complete` or bash-completion's helpers (`_comp_*`,
  `_init_completion`, `_filedir`, `_get_comp_words_by_ref`), or are
  registered with `complete -F`: readline ignores their status.

```bash file=ok.sh
is_ready() { [[ -f ready ]] && grep -q yes ready; }
quit_if_done() { [[ -f done ]] && return 0; }
build() { cd "$1" && [[ -f Makefile ]] && echo "make"; }
show() { [[ -n ${x:-} ]] && echo "$x" || true; }
branch() { [[ -n ${branch:-} ]] && echo "(${branch})"; }
```

```console
$ bashq check --rule short-circuit-at-end ok.sh
✓ No issues (1 file, 5 functions)
```

A list that starts with an action fails when that step fails, as it
should; `|| true` returns 0; a list that prints what it tested fails when
there is nothing to print, as `grep` does:

```console
$ bash -c 'source ok.sh; build /nonexistent 2>/dev/null; echo "status: $?"'
status: 1
$ bash -c 'source ok.sh; show; echo "status: $?"'
status: 0
$ bash -c 'source ok.sh; branch; echo "status: $?"'
status: 1
$ bash -c 'source ok.sh; branch=main; branch; echo "status: $?"'
(main)
status: 0
```

A completion function is not run here: readline ignores its status, which
takes an interactive shell to show.

## Resources

- [Bash manual: Lists of commands](https://www.gnu.org/software/bash/manual/bash.html#Lists):
  "The return status of AND and OR lists is the exit status of the last
  command executed in the list."
- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin),
  `-e`
