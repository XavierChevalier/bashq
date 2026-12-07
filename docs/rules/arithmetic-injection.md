[Documentation](../README.md) › [Rules](README.md) › `arithmetic-injection`

# arithmetic-injection

| Reports | Default |
| --- | --- |
| an argument evaluated as arithmetic unchecked: a[$(cmd)] runs cmd | on |

A value from outside the script reaches arithmetic without a check that it
is a number. Bash evaluates the content of variables as arithmetic, and
expands the array subscripts it finds there: a value such as
`a[$(touch /tmp/pwned)]` runs the command the moment it is evaluated. A
script that does `(( $1 > 0 ))` on its argument, or on a line read from a
file, runs whatever code that input holds.

```text
resize.sh:10:12 warning $width is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $width =~ ^[0-9]+$ ]] || return 1 [arithmetic-injection]
```

The finding points at the value in the arithmetic, once per value and
function.

| Reported: bash evaluates the value | Not reported |
| --- | --- |
| `(( … ))`, `$(( … ))`, `let`, `for (( … ))` | `[ "$n" -eq 1 ]`, `test "$n" -gt 0`: the test builtin fails on anything but an integer, and runs nothing |
| `-eq -ne -lt -le -gt -ge` in `[[ … ]]` | `==`, `<`, `>` in `[[ … ]]`: string comparisons |
| a value assigned to a `declare -i` or `local -i` variable | `shift`, `return`, `exit`, `printf %d`: they reject a value that is not a number |
| the subscript of an indexed array, `${arr[$n]}`, `arr[$n]=…` (declared `-a`, or filled by `arr=(…)`, `read -a`, `mapfile`) | the key of an associative array (`declare -A`), or of an array the file does not declare |
| the offset and length of `${s:$n:$len}` | `${#n}`, `${n//[!0-9]/}`: a length, or digits, hold no subscript |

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

What the script computes is not (`$#`, `$?`, `${#arr[@]}`, `$RANDOM`,
counters, `$(cmd)`), nor are environment variables, nor the arguments of the
[bashx](https://github.com/XavierChevalier/bashx) test functions (`test_*`,
and the functions `test::cases` gives a table): their rows are written by
the test's author.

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

**Fix it.** Check the value where it enters the function, before any
arithmetic:

```bash
height_of() {
  local width=$1
  [[ $width =~ ^[0-9]+$ ]] || return 1
  echo $(( width * 3 / 4 ))
}
```
