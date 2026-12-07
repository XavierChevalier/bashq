[Documentation](../README.md) › [Rules](README.md) › `short-circuit-at-end`

# short-circuit-at-end

| Reports | Default |
| --- | --- |
| a function or a script ends with test && command: it fails when the test is false | on |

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

```text
lib/log.sh:5:3 warning the function ends with a test && command: it returns 1 when the test is false, which stops a set -e caller; use if … then … fi, or add return 0 [short-circuit-at-end]
```

Reported: the last command of a function, or of a file, that is an `&&`
list whose first command is a test and whose last command acts.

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

Not reported:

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

**Fix it.** Use an `if`, which returns 0 when its test is false, or end
the function with `return 0`. When failing is the point, say it:
`[[ -f $f ]] || return 1`.

```bash
# Before
log::debug() {
  [[ ${DEBUG:-} == 1 ]] && echo "debug: $*" >&2
}

# After
log::debug() {
  if [[ ${DEBUG:-} == 1 ]]; then
    echo "debug: $*" >&2
  fi
}
```
