[Documentation](../README.md) › [Rules](README.md) › `getopts-without-shift`

# getopts-without-shift

| Reports | Default |
| --- | --- |
| the operands are read after getopts without shift $((OPTIND - 1)) | on |

`getopts` reads the options but does not remove them. After the
`while getopts` loop, `$1` is still the first option, not the first
operand, and `$#` still counts the options, until the script runs
`shift $((OPTIND - 1))`. Forget it, and `release.sh -n build` takes `-n`
for the directory to release.

```text
release.sh:13:5 warning $1 is read after getopts without shift $((OPTIND - 1)): it is still the first option, not the first operand; shift the options away after the loop [getopts-without-shift]
```

In each function, and in the code outside functions, the first read of the
positional parameters after a `while getopts` loop is reported, when
nothing moves the parameters between the loop and the read. A read is:

- `$1`…`$9`, `${10}`, in any form: `${1:-…}`, `${#1}`;
- `$#`;
- `$@` or `$*` as a whole word, quoted or not: `main "$@"`,
  `files=("$@")`, `for f in "$@"`, `"${@:2}"`;
- `for f; do` and `select f; do`, which loop over `"$@"`;
- `shift` and `shift 2`, which drop options rather than operands.

Not a read:

- a read that uses `OPTIND` in the same command, test or arithmetic:
  `"${@:OPTIND}"`, `${!OPTIND}`, `[ $# -ge "$OPTIND" ]`,
  `$(( $# - OPTIND + 1 ))`, `for (( i = OPTIND; i <= $#; i++ ))`;
- `$0`, the code inside the loop (`$OPTARG`, an error message), and the
  words of `getopts` itself (`getopts spec opt "$@"`);
- the last argument, `${!#}` or `${@: -1}`, and a slice from a computed
  offset, `"${@:$i}"`;
- `$@` or `$*` within a longer string (`"called with: $*"`), or in a
  command that runs the script again (`exec sudo "$0" "$@"`): the whole
  command line is wanted there.

The parameters are moved by any `shift` by an expansion, even under a
condition: `shift $((OPTIND - 1))`, `shift "$((OPTIND-1))"`,
`(( OPTIND > 1 )) && shift $((OPTIND - 1))`, `shift $(expr $OPTIND - 1)`,
`shift "$n"`; by `set -- …`, which replaces them; by an `eval` of a
`shift` or a `set`.

A read that cannot run after the loop is not looked at: in the `else` of
the `if` whose `then` holds the loop, in a later item of the `case` whose
item holds it, or past the end of the subshell that holds it. Nor are the
functions declared in the scope, which have parameters of their own: a
loop in a function `parse` says nothing of the code that calls it.

Loops not checked:

- a loop that shifts or sets the parameters in its body;
- `getopts` on other words than the arguments: `getopts spec opt "${args[@]}"`;
- a loop in a pipeline, which runs in a subshell and loses `OPTIND`;
- a loop whose every option ends the script: its body is a `case` whose
  every item, a catch-all `*` or `\?` among them, ends with `exit`,
  `return`, or a call to a function of the file that does. When such a
  loop ends, no option was given: only a `--` can be left in `$1`.

**Fix it.** Shift the options away right after the loop. In a function,
also declare `local OPTIND` ([`getopts-optind`](getopts-optind.md)).

```bash
while getopts 'nt:' opt; do
  case $opt in
    n) dry_run=1 ;;
    t) tag=$OPTARG ;;
    *) exit 2 ;;
  esac
done
shift $((OPTIND - 1))
dir=${1:?usage: release.sh [-n] [-t tag] <dir>}
```
