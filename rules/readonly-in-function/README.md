[Documentation](../../docs/README.md) › [Rules](../README.md) › `readonly-in-function`

# readonly-in-function

| Reports | Default |
| --- | --- |
| readonly in a function makes a global constant: the second call fails | on |

## Why is this an issue?

`readonly NAME=value` in a function does not make a constant of the
function: it makes `NAME` a global, read-only variable. The first call
works. The second assigns `NAME` again and fails with `NAME: readonly
variable`: a `set -e` script stops there. For an array
(`readonly -a NAME=(…)`), bash goes further, `set -e` or not: it drops
the rest of the top-level command that made the call, `main "$@"`
included. And from the first call on, no other function can use the name,
not even as a `local`.

### Noncompliant code example

```bash file=lib/config.sh
#!/usr/bin/env bash
set -e
config::load() {
  readonly CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/app"
  source "${CONFIG_DIR}/app.conf"
}
config::load
echo "loaded: ${PORT}"
config::load
echo "reloaded: ${PORT}"
```

The second call fails, and `set -e` stops the script:

```console
$ export XDG_CONFIG_HOME="$PWD/conf"; mkdir -p conf/app; echo 'PORT=8080' >conf/app/app.conf
$ bashq check --rule readonly-in-function lib/config.sh
lib/config.sh:4:3 warning readonly in a function makes CONFIG_DIR a global constant: the second call fails with "readonly variable"; use local -r, or move it to the top level [readonly-in-function]

✗ 1 issue: readonly-in-function 1 (1 file, 1 function)
$ bash lib/config.sh; echo "exit status: $?"
loaded: 8080
…: CONFIG_DIR: readonly variable
exit status: 1
```

After the call, the name is a global constant:

```console
$ bash -c 'f() { readonly NAME=1; }; f; echo "global: $NAME"; declare -p NAME'
global: 1
declare -r NAME="1"
```

Without `set -e`, the second call fails and the script goes on; for an
array, bash drops the rest of the top-level command, here `main`:

```console
$ bash -c 'f() { readonly NAME=1; echo "call"; }; f; f; echo "status: $?"' 2>/dev/null
call
call
status: 0
$ bash -c 'f() { readonly -a NAMES=(a b); echo "call"; }
> main() {
>   f
>   f
>   echo "end of main"
> }
> main
> echo "next line"' 2>/dev/null
call
next line
```

No other function can use the name, not even as a `local`:

```console
$ bash -c 'f() { readonly NAME=1; }; g() { local NAME=2; echo "g: $NAME"; }; f; g'
…local: NAME: readonly variable
g: 1
```

## How to fix it

Move a constant of the script to the top level, or make a constant of the
function `local -r`.

### Compliant solution

```bash file=lib/config.sh
#!/usr/bin/env bash
set -e
readonly CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/app"
config::load() {
  source "${CONFIG_DIR}/app.conf"
}
config::load
echo "loaded: ${PORT}"
config::load
echo "reloaded: ${PORT}"
```

```console
$ bashq check --rule readonly-in-function lib/config.sh
✓ No issues (1 file, 1 function)
$ bash lib/config.sh; echo "exit status: $?"
loaded: 8080
reloaded: 8080
exit status: 0
```

## What bashq reports

In the body of a function, each name given a value (`=`, `+=`, `=(…)`,
even an empty one) by:

- `readonly`, `readonly -a`, `readonly -A`;
- `declare`, `typeset` or `local` with both `-g` and `-r`, in any order:
  `declare -gr`, `declare -r -g`, `typeset -gra`.

```bash file=gr.sh
#!/usr/bin/env bash
set -e
f() { declare -gr NAME="$1"; echo "call $1"; }
f 1
f 2
```

```console
$ bashq check --rule readonly-in-function gr.sh
gr.sh:3:7 warning declare -gr in a function makes NAME a global constant: the second call fails with "readonly variable"; use local -r, or move it to the top level [readonly-in-function]

✗ 1 issue: readonly-in-function 1 (1 file, 1 function)
$ bash gr.sh; echo "exit status: $?"
call 1
…declare: NAME: readonly variable
exit status: 1
```

A readonly at the top level is where a constant belongs, and is not
reported. A function that runs once, `main`, is reported all the same: the
test or the change that calls it twice fails.

## What is not reported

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

```bash file=ok.sh
#!/usr/bin/env bash
set -e
a() { local -r NAME="$1"; echo "a $NAME"; }
b() { declare -r NAME="$1"; echo "b $NAME"; }
a 1; a 2; b 1; b 2
echo "outside: ${NAME:-unset}"
NAME=1
c() { readonly NAME; }
c; c
echo "readonly NAME twice: ok"
d() { local LEVEL; readonly LEVEL="$1"; echo "d $LEVEL"; }
d 1; d 2
LEVEL=3
echo "global LEVEL: $LEVEL"
e() { [[ -v PORT ]] || readonly PORT=1; echo "e $PORT"; }
e; e
g() { [[ -n ${loaded:-} ]] && return; loaded=1; readonly MODE=1; echo "g loaded"; }
g; g
h() ( readonly USER_ID=1; echo "h $USER_ID" )
h; h
USER_ID=2
echo "global USER_ID: $USER_ID"
```

Each of them can be called twice, under `set -e`:

```console
$ bashq check --rule readonly-in-function ok.sh
✓ No issues (1 file, 7 functions)
$ bash ok.sh; echo "exit status: $?"
a 1
a 2
b 1
b 2
outside: unset
readonly NAME twice: ok
d 1
d 2
global LEVEL: 3
e 1
e 1
g loaded
h 1
h 1
global USER_ID: 2
exit status: 0
```

## Resources

- [Bash manual: Bash Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins):
  `declare` (`-g`, `-r`), `local` and `readonly`
