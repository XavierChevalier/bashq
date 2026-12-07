[Documentation](../../docs/README.md) › [Rules](../README.md) › `getopts-optind`

# getopts-optind

| Reports | Default |
| --- | --- |
| getopts in a function without local OPTIND: the next call parses nothing | on |

## Why is this an issue?

A function runs `getopts` without `local OPTIND`. `getopts` keeps its place
in the global `OPTIND`: the first call of the function leaves it past its
options, and the next call starts there. That call ignores its options, or
reads its operands as options: after `f -v`, `f -v` sees no `-v`, and after
`f -a file`, `f file -b` takes `-b` for an option.

### Noncompliant code example

In `lib/log.sh`:

```bash
log::say() {
  local opt newline=1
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

In `log::say -n hello; log::say -n world`, both calls ask for no newline.
The first leaves `OPTIND` at 2, past its `-n`; the second starts there, at
`world`, so it never sees its own `-n`, and prints a newline after `world`.

```text
lib/log.sh:3:9 warning getopts in log::say without local OPTIND: the next call of log::say starts where this one stopped, and ignores its options; add local OPTIND at the top of log::say [getopts-optind]
```

An operand after the options of one call shifts the next call too: in a
function `f` that runs `while getopts "ab" opt`, after `f -a file`, the call
`f file -b` starts at its second argument and takes `-b` for an option.

## How to fix it

Declare `local OPTIND` at the top of the function. It needs no value: a new
local `OPTIND` starts `getopts` over, and the caller's comes back when the
function returns.

### Compliant solution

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

Each call parses its own options now, and neither prints a newline. The
caller's `OPTIND` is back when the function returns: a caller at `OPTIND=5`
still reads 5 after a call that moved the function's own `OPTIND` to 2.

## What bashq reports

The first `getopts` of the function is reported (`command getopts` and
`builtin getopts` too), once per function, unless the function's own body
resets `OPTIND`, before or after the `getopts`:

- a declaration: `local OPTIND`, `local OPTIND=1`, `local OPTIND OPTARG opt`,
  `declare OPTIND`, `typeset OPTIND`;
- an assignment, `OPTIND=1` or `(( OPTIND = 1 ))`, or `unset OPTIND`. One
  after the loop counts too, though a `return` before it skips it, and
  leaves `OPTIND` moved: with `case $opt in v) return 0 ;; esac` in the
  loop, `f -v` returns with `OPTIND` at 2, before the `OPTIND=1` after the
  loop runs.

## What is not reported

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
  defined for [`library-side-effects`](../library-side-effects/README.md), a call from
  the top level does not count: other files call its functions too.

A function whose body is a subshell parses every call: each `f -v` here
sees its `-v`.

```bash
#!/usr/bin/env bash
f() (
  while getopts 'v' opt; do echo "option -$opt"; done
)
f -v
f -v
```

A parser called once from a function that declares `local OPTIND`, to read
it after (`shift $((OPTIND - 1))`), must not declare it itself: that is why
it is not reported. With a `local OPTIND` of its own, the parser leaves the
caller's alone: still empty, so `shift $((OPTIND - 1))` shifts by -1, which
fails, and `$1` is still the option. Below, `own -v file` prints
`parse_own: $1=-v`, and `shared -v file` prints `parse_shared: $1=file`.

```bash
#!/usr/bin/env bash
parse_own() {
  local OPTIND opt
  while getopts 'v' opt; do :; done
}
parse_shared() {
  local opt
  while getopts 'v' opt; do :; done
}
own() {
  local OPTIND
  parse_own "$@"
  shift $((OPTIND - 1))
  echo "parse_own: \$1=$1"
}
shared() {
  local OPTIND
  parse_shared "$@"
  shift $((OPTIND - 1))
  echo "parse_shared: \$1=$1"
}
own -v file
shared -v file
```

## Resources

- [Bash manual: `getopts`](https://www.gnu.org/software/bash/manual/bash.html#index-getopts)
