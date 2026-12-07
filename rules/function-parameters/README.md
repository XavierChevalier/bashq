[Documentation](../../docs/README.md) › [Rules](../README.md) › `function-parameters`

# function-parameters

| Reports | Default |
| --- | --- |
| a function takes too many positional parameters | on, max 5 |

## Why is this an issue?

A function that reads `$6` needs its callers to pass six arguments, in
order, with no name to say which is which. A caller that leaves one out, or
swaps two, gets no error: every value after it lands in the wrong
parameter, and the function goes on with them.

### Noncompliant code example

A library, `lib.sh`:

```bash
#!/usr/bin/env bash
backup::run() {
  local src=$1 dest=$2 host=$3 user=$4 keep=$5 compress=$6 verbose=$7
  echo "src=${src} dest=${dest} host=${host} user=${user} keep=${keep} compress=${compress} verbose=${verbose}"
}
```

bashq reports the function:

```text
lib.sh:2 warning backup::run takes 7 positional parameters (max 5) [function-parameters]
```

A caller that forgets the user, `backup::run /src /dest web1 7 xz true`,
shifts the retention count into `user`, the compression into `keep`, and
the verbosity into `compress`; `verbose` is left empty, and bash says
nothing.

## How to fix it

Take options (`--host`, `--retries`), parsed with `getopts` or a `case`,
with a default for each; or pass the name of an array (`local -n
hosts=$1`). Keep as positional parameters only the few values every call
gives.

### Compliant solution

```bash
#!/usr/bin/env bash
backup::run() {
  local host=localhost user=root keep=7 compress=gzip verbose=false opt
  local OPTIND=1
  while getopts 'h:u:k:c:v' opt; do
    case ${opt} in
      h) host=${OPTARG} ;;
      u) user=${OPTARG} ;;
      k) keep=${OPTARG} ;;
      c) compress=${OPTARG} ;;
      v) verbose=true ;;
      *) return 2 ;;
    esac
  done
  shift $((OPTIND - 1))
  echo "src=$1 dest=$2 host=${host} user=${user} keep=${keep} compress=${compress} verbose=${verbose}"
}
```

Each value is named, and the ones left out take their default:
`backup::run -h web1 -c xz -v /src /dest` runs with the host `web1`, the
compression `xz` and `verbose=true`, and the default user `root` and
retention `7`. bashq reports nothing.

## What bashq reports

A function that reads a positional parameter higher than the max: `$5`
passes, `$6` is reported. The finding is on the line of the function's
name.

```text
six.sh:1 warning f takes 6 positional parameters (max 5) [function-parameters]
```

The value is the highest `$N` the function reads, in its body or in a
`$( … )` in it, braced or not (`${10}`). A function declared inside another
one counts for itself. With a max of 1, bashq reports each function of
this file, on the line of its name, with the value in the comment:

```bash
specials() { echo "$0 $@ $* $# $2"; }  # 2
in_subst() { echo "$(echo "$7")"; }    # 7
outer() {                              # 3
  echo "$3"
  inner() { echo "$9"; }               # 9
}
braced() { echo "${10}"; }             # 10
echo "$8"                              # not reported
```

## What is not reported

- `$0`, `$@`, `$*` and `$#`: they are not parameters (`specials` above
  takes 2, for its `$2`);
- the code outside functions: it reads the script's arguments (the `$8`
  above is not reported).

## Resources

- [Bash manual: Positional Parameters](https://www.gnu.org/software/bash/manual/bash.html#Positional-Parameters)
- [Bash manual: `getopts`](https://www.gnu.org/software/bash/manual/bash.html#index-getopts)
