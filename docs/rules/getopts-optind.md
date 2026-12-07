[Documentation](../README.md) › [Rules](README.md) › `getopts-optind`

# getopts-optind

| Reports | Default |
| --- | --- |
| getopts in a function without local OPTIND: the next call parses nothing | on |

A function runs `getopts` without `local OPTIND`. `getopts` keeps its place
in the global `OPTIND`: the first call of the function leaves it past its
options, and the next call starts there. That call ignores its options, or
reads its operands as options: after `f -v`, `f -v` sees no `-v`, and after
`f -a file`, `f file -b` takes `-b` for an option.

```text
lib/log.sh:6:9 warning getopts in log::say without local OPTIND: the next call of log::say starts where this one stopped, and ignores its options; add local OPTIND at the top of log::say [getopts-optind]
```

The first `getopts` of the function is reported (`command getopts` and
`builtin getopts` too), once per function, unless the function's own body
resets `OPTIND`, before or after the `getopts`:

- a declaration: `local OPTIND`, `local OPTIND=1`, `local OPTIND OPTARG opt`,
  `declare OPTIND`, `typeset OPTIND`;
- an assignment, `OPTIND=1` or `(( OPTIND = 1 ))`, or `unset OPTIND`. One
  after the loop counts too, though a `return` before it skips it.

Not reported:

- `getopts` at the top level, which runs once, and `getopts` in a subshell,
  `f() ( … )`, `( … )` or `$( … )`, whose `OPTIND` dies with it. A function
  declared inside another is checked on its own.
- A function the script runs once: the file calls it once, outside any
  loop, from the top level of a script (`main "$@"`, a branch of a `case`,
  a dispatch such as `"cmd_$1" "$@"`), from a function that resets
  `OPTIND`, or from a function that runs once itself. It is reported when
  `OPTIND` may have moved before that call: the script runs `getopts` at its
  top level too, or calls another such function before it in the same list
  of commands (`parse_global "$@"; parse_cmd "$@"`). In a library, as
  defined for [`library-side-effects`](library-side-effects.md), a call from
  the top level does not count: other files call its functions too.

A parser called once from a function that declares `local OPTIND`, to read
it after (`shift $((OPTIND - 1))`), must not declare it itself: that is why
it is not reported.

**Fix it.** Declare it at the top of the function. It needs no value: a new
local `OPTIND` starts `getopts` over, and the caller's comes back when the
function returns.

```bash
log::say() {
  local OPTIND opt newline=1
  while getopts 'n' opt; do
    case "${opt}" in
    n) newline=0 ;;
    *) return 2 ;;
    esac
  done
  shift $((OPTIND - 1))
  printf '%s' "$*" >&2
  ((newline == 0)) || printf '\n' >&2
}
```
