[Documentation](../../docs/README.md) › [Rules](../README.md) › `function-keyword`

# function-keyword

| Reports | Default |
| --- | --- |
| function declarations mix function f, f() and function f() | on, note |

## Why is this an issue?

A function is declared in a style other than the one most of the project
uses. Bash accepts `f() {`, `function f {` and `function f() {`, and they
define the same function: picking one is a convention, and a project that
mixes them makes the reader wonder whether the difference means something.

```console
$ bash -c 'a() { echo "a $1"; }
> function b { echo "b $1"; }
> function c() { echo "c $1"; }
> a 1; b 2; c 3; declare -F a b c'
a 1
b 2
c 3
a
b
c
```

### Noncompliant code example

Three functions of the project are declared as `f()`, one as
`function f`:

```bash file=lib/fs.sh
# Helpers on files.
copy() { cp -- "$1" "$2"; }
move() { mv -- "$1" "$2"; }
```

```bash file=lib/log.sh
# Helpers to log.
log() { echo "$*" >&2; }
```

```bash file=lib/net.sh
# Helpers on the network.
function fetch {
  echo "fetched $1"
}
```

```console
$ bashq check --rule function-keyword lib
lib/net.sh:2:1 note fetch is declared as function f, the project declares functions as f() (3 of 4): use one style [function-keyword]

✗ 1 issue: function-keyword 1 (3 files, 4 functions)
$ bash -c 'source lib/net.sh; fetch x'
fetched x
```

## How to fix it

Rewrite the declaration in the project's style: `fetch() {`. The function
runs the same.

### Compliant solution

```bash file=lib/net.sh
# Helpers on the network.
fetch() {
  echo "fetched $1"
}
```

```console
$ bashq check --rule function-keyword lib
✓ No issues (3 files, 4 functions)
$ bash -c 'source lib/net.sh; fetch x'
fetched x
```

## What bashq reports

The style that most declarations of the analysed files use is the
convention, whatever it is; every declaration in another style is
reported, with the count of the convention.

```bash file=keyword/a.sh
# Mostly function f() style.
function first() { :; }
function second() { :; }
third() { :; }
```

```console
$ bashq check --rule function-keyword keyword
keyword/a.sh:4:1 note third is declared as f(), the project declares functions as function f() (2 of 3): use one style [function-keyword]

✗ 1 issue: function-keyword 1 (1 file, 3 functions)
```

On a tie, `f()` wins, the style
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-names)
recommends:

```bash file=tie/a.sh
# Two functions, two styles.
first() { :; }
function second { :; }
```

```console
$ bashq check --rule function-keyword tie
tie/a.sh:3:1 note second is declared as function f, the project declares functions as f() (1 of 2): use one style [function-keyword]

✗ 1 issue: function-keyword 1 (1 file, 2 functions)
```

## What is not reported

A declaration in the project's style. Every declaration of the analysed
files counts, in scripts and libraries, nested ones included: a project
is the paths given to `bashq check`, so a file checked alone is its own
project:

```bash file=alone/net.sh
# Helpers on the network.
function fetch {
  echo "fetched $1"
}
```

```console
$ bashq check --rule function-keyword alone/net.sh
✓ No issues (1 file, 1 function)
$ bashq check --rule function-keyword lib alone
alone/net.sh:2:1 note fetch is declared as function f, the project declares functions as f() (4 of 5): use one style [function-keyword]

✗ 1 issue: function-keyword 1 (4 files, 5 functions)
```

## Resources

- [Google shell style guide: function names](https://google.github.io/styleguide/shellguide.html#function-names)
- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
