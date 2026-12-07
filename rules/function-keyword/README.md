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

### Noncompliant code example

Three functions of the project are declared as `f()`, one as
`function f`. In `lib/fs.sh`:

```bash
# Helpers on files.
copy() { cp -- "$1" "$2"; }
move() { mv -- "$1" "$2"; }
```

In `lib/log.sh`:

```bash
# Helpers to log.
log() { echo "$*" >&2; }
```

In `lib/net.sh`:

```bash
# Helpers on the network.
function fetch {
  echo "fetched $1"
}
```

`bashq check lib` reports the one in the minority style:

```text
lib/net.sh:2:1 note fetch is declared as function f, the project declares functions as f() (3 of 4): use one style [function-keyword]
```

## How to fix it

Rewrite the declaration in the project's style: `fetch() {`. The function
runs the same: `fetch x` prints `fetched x`.

### Compliant solution

```bash
# Helpers on the network.
fetch() {
  echo "fetched $1"
}
```

## What bashq reports

The style that most declarations of the analysed files use is the
convention, whatever it is; every declaration in another style is
reported, with the count of the convention. Here, `third` is reported as
not `function f()`, the style of 2 of the 3 declarations:

```bash
# Mostly function f() style.
function first() { :; }
function second() { :; }
third() { :; }
```

On a tie, `f()` wins, the style
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-names)
recommends. Here, `second` is reported, and not `first`:

```bash
# Two functions, two styles.
first() { :; }
function second { :; }
```

## What is not reported

A declaration in the project's style. Every declaration of the analysed
files counts, in scripts and libraries, nested ones included: a project
is the paths given to `bashq check`, so a file checked alone is its own
project. The noncompliant `lib/net.sh` above, copied to `alone/net.sh`
and checked alone, is not reported; `bashq check lib alone`, with
`lib/net.sh` fixed, reports it as not `f()` (4 of 5).

## Resources

- [Google shell style guide: function names](https://google.github.io/styleguide/shellguide.html#function-names)
- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
