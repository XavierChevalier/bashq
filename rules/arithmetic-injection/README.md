[Documentation](../../docs/README.md) › [Rules](../README.md) › `arithmetic-injection`

# arithmetic-injection

| Reports | Default |
| --- | --- |
| an argument evaluated as arithmetic unchecked: a[$(cmd)] runs cmd | on |

## Why is this an issue?

A value from outside the script reaches arithmetic without a check that it
is a number. Bash evaluates the content of variables as arithmetic, and
expands the array subscripts it finds there: a value such as
`a[$(touch /tmp/pwned)]` runs the command the moment it is evaluated. A
script that does `(( $1 > 0 ))` on its argument, or on a line read from a
file, runs whatever code that input holds.

### Noncompliant code example

```bash
#!/usr/bin/env bash
if (( $1 > 0 )); then
  echo "positive"
fi
```

Given the argument `'a[$(touch injected)]'`, a subscript, bash expands
its `$( )` while it evaluates the condition: the file `injected` is
created, and the script exits 0.

## How to fix it

Check the value where it enters the script or the function, before any
arithmetic: `[[ $n =~ ^[0-9]+$ ]] || return 1`.

### Compliant solution

```bash
#!/usr/bin/env bash
[[ $1 =~ ^[0-9]+$ ]] || { echo "not a number: $1" >&2; exit 2; }
if (( $1 > 0 )); then
  echo "positive"
fi
```

The value is refused before any arithmetic: the script prints
`not a number: a[$(touch injected)]`, exits 2, and runs nothing; given
`5`, it prints `positive`.

The same check in a function:

```bash
height_of() {
  local width=$1
  [[ $width =~ ^[0-9]+$ ]] || return 1
  echo $(( width * 3 / 4 ))
}
```

## What bashq reports

The finding points at the value in the arithmetic, once per value and
function.

| Reported: bash evaluates the value | Not reported |
| --- | --- |
| `(( … ))`, `$(( … ))`, `let`, `for (( … ))` | `[ "$n" -eq 1 ]`, `test "$n" -gt 0`: the test builtin fails on anything but an integer, and runs nothing |
| `-eq -ne -lt -le -gt -ge` in `[[ … ]]` | `==`, `<`, `>` in `[[ … ]]`: string comparisons |
| a value assigned to a `declare -i` or `local -i` variable | `shift`, `return`, `exit`, `printf %d`: they reject a value that is not a number |
| the subscript of an indexed array, `${arr[$n]}`, `arr[$n]=…` (declared `-a`, or filled by `arr=(…)`, `read -a`, `mapfile`) | the key of an associative array (`declare -A`), or of an array the file does not declare |
| the offset and length of `${s:$n:$len}` | `${#n}`, `${n//[!0-9]/}`: a length, or digits, hold no subscript |

Given `a[$(touch ran)]`, each form of the left column runs the command of
the value, and none of the right column does. The test builtin, `shift`,
`return`, `exit` and `printf %d` reject the value and fail (the status, 1
or 2, depends on the command and the bash version).

```bash
#!/usr/bin/env bash
f1() { (( $1 > 0 )); }
f2() { echo $(( $1 * 2 )); }
f3() { let "n = $1 + 1"; }
f4() { [[ $1 -gt 0 ]]; }
f5() { local -i n; n=$1; }
f6() { local -a arr=(a b c); echo "${arr[$1]}"; }
f7() { local s=abcdef; echo "${s:$1:2}"; }
while getopts n: opt; do n=$OPTARG; done
(( n > 1 ))
read -r line
(( line > 1 ))
```

Each function is reported at its `$1`; the script's own values at `n` and
`line`, with `|| exit 1` in place of `|| return 1`:

```text
forms.sh:2:11 warning $1 is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $1 =~ ^[0-9]+$ ]] || return 1 [arithmetic-injection]
forms.sh:10:4 warning $n is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $n =~ ^[0-9]+$ ]] || exit 1 [arithmetic-injection]
```

A value is from outside when it is:

- an argument: `$1`, `${2:-0}`, the items of `for x in "$@"` or `for x`.
  The script's arguments always are. A function's arguments are when the
  file never calls it (an entry point, or the API of a library), when a
  call passes it a value from outside (`main "$@"`, then `resize "$2"`),
  when it can be called with anything (its name kept in a variable,
  `export -f`, a trap built at run time), or when it is a public function
  of a library (no shebang, only functions). A function the file only
  calls with values it makes takes none from outside: `progress "$i" 10`,
  `trap 'cleanup $?' EXIT`, or `retry 3 wait_for 10`, where a function
  given to a command gets the arguments after its name;
- `$OPTARG`;
- a variable filled by `read`, from the input, a file, or a here-string of
  an outside value; not from the output of a command (`cmd | while read`,
  `done < <(cmd)`), nor `read -n 1`;
- a variable or an array assigned from one of these: `local n="$1"`,
  `n=${OPTARG#+}`, `args=("$@")` passed on with `"${args[@]}"`.

A check counts when it comes before the arithmetic, in the same function,
and the arithmetic runs only once the value passed it: in
`if check; then …`, after `check && …`, or after a failed check leaves with
`|| return`, `|| exit`, `|| continue` in a loop, `|| die …` (a function named
like die, fail, usage, error, or one of the file that exits), or
`if ! check; then …; exit 1; fi`. With `set -e`, a check alone on its line
counts too. The checks:

- a regex anchored with `^` and `$` that cannot match a `[` (without one,
  there is no subscript to expand): `[[ $n =~ ^-?[0-9]+$ ]]`,
  `^[0-9]{1,5}$`, or a variable set to such a regex. A quoted regex
  (`=~ "^[0-9]+$"`) matches its text literally, and is no check;
- a glob: `[[ $n == +([0-9]) ]]`, `[[ $n == *[!0-9]* ]] && return 1`,
  `case $n in ''|*[!0-9]*) return 1 ;; esac`;
- `[ "$n" -eq "$n" ]`, `printf -v n '%d' "$n"`;
- a call that receives the value, of a function of the file or of one named
  like a check (`is_number`, `require_int`): `require_integers "$@" || return`.
  A `for x in "$@"` loop that checks each `x` checks every argument.

`[[ $n -eq $n ]]` is no check: it evaluates `$n` itself, and is reported.

```bash
#!/usr/bin/env bash
g1() { [[ $1 =~ ^[0-9]+$ ]] || return 1; (( $1 > 0 )); }
g2() { case $1 in ''|*[!0-9]*) return 1 ;; esac; (( $1 > 0 )); }
g3() { [ "$1" -eq "$1" ] || return 1; (( $1 > 0 )); }
g4() { [[ $1 == +([0-9]) ]] && (( $1 > 0 )); }
g5() { [[ $1 -eq $1 ]] && (( $1 > 0 )); }
g6() { [[ $1 =~ "^[0-9]+$" ]] && (( $1 > 0 )); }
```

Only `g5` and `g6` are reported: `[[ $1 -eq $1 ]]` runs the command
itself, once per side, and a quoted regex matches its own text, not
digits (`5` does not match `"^[0-9]+$"`).

## What is not reported

The right column of the table above, and what the script computes
(`$#`, `$?`, `${#arr[@]}`, `$RANDOM`, counters, `$(cmd)`), environment
variables, the arguments of a function the file only calls with values it
makes, and the arguments of the
[bashx](https://github.com/XavierChevalier/bashx) test functions (`test_*`,
and the functions `test::cases` gives a table): their rows are written by
the test's author.

```bash
#!/usr/bin/env bash
g1() { [ "$1" -eq 1 ]; }
g2() { test "$1" -gt 0; }
g3() { [[ $1 == 1 ]]; }
g4() { shift "$1"; }
g5() { printf '%d\n' "$1"; }
g6() { declare -A map; echo "${map[$1]}"; }
g7() { echo "${#1}"; }
(( $# > 1 ))
progress() { (( $1 * 100 / $2 )); }
for i in 1 2 3; do progress "$i" 3; done
```

## Resources

- [Bash manual: Shell Arithmetic](https://www.gnu.org/software/bash/manual/bash.html#Shell-Arithmetic)
- [Bash manual: Arrays](https://www.gnu.org/software/bash/manual/bash.html#Arrays)
