[Documentation](../README.md) › [Rules](README.md) › `readonly-in-function`

# readonly-in-function

| Reports | Default |
| --- | --- |
| readonly in a function makes a global constant: the second call fails | on |

`readonly NAME=value` in a function does not make a constant of the
function: it makes `NAME` a global, read-only variable. The first call
works. The second assigns `NAME` again and fails with `NAME: readonly
variable`: a `set -e` script stops there. For an array
(`readonly -a NAME=(…)`), bash goes further, `set -e` or not: it drops
the rest of the top-level command that made the call, `main "$@"`
included. And from the first call on, no other function can use the name,
not even as a `local`.

```text
lib/config.sh:4:3 warning readonly in a function makes CONFIG_DIR a global constant: the second call fails with "readonly variable"; use local -r, or move it to the top level [readonly-in-function]
```

Reported, in the body of a function, each name given a value (`=`, `+=`,
`=(…)`, even an empty one) by:

- `readonly`, `readonly -a`, `readonly -A`;
- `declare`, `typeset` or `local` with both `-g` and `-r`, in any order:
  `declare -gr`, `declare -r -g`, `typeset -gra`.

Not reported:

- `local -r`, and `declare -r` or `typeset -r` without `-g`: they are local,
  made again at each call;
- a name without a value, `readonly NAME`: marking a variable read-only
  again does not fail;
- `readonly NAME=…` after `local NAME` in the same function: it makes the
  local read-only;
- a name tested earlier in the function, the include guard:
  `[[ -v NAME ]] || readonly NAME=…`, `if [[ -z ${NAME:-} ]]; then …`,
  `[[ -n ${NAME+x} ]] || …`, `[[ -v NAME ]] && return`;
- a run-once function: a test on a global the function sets itself, around
  the readonly or before a `return`
  (`[[ -n ${loaded:-} ]] && return; loaded=1`);
- readonly in a subshell, `( … )`, `$( … )`, a pipeline or `&`, or in a
  function whose body is a subshell, `f() ( … )`: the variable ends with it;
- in a [bashx](https://github.com/XavierChevalier/bashx) test file
  (`*.test.sh`), the `test_*` functions and the
  `before_all`, `before_each` and `after_each` hooks: bashx runs each case
  in a subshell of its own, and `before_all` once.

A readonly at the top level is where a constant belongs, and is not
reported. A function that runs once, `main`, is reported all the same: the
test or the change that calls it twice fails.

**Fix it.** Move a constant of the script to the top level, or make a
constant of the function `local -r`.

```bash
# Before
config::load() {
  readonly CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/app"
  source "${CONFIG_DIR}/app.conf"
}

# After
readonly CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/app"
config::load() {
  source "${CONFIG_DIR}/app.conf"
}
```
