[Documentation](../../docs/README.md) › [Rules](../README.md) › `file-complexity`

# file-complexity

| Reports | Default |
| --- | --- |
| the cognitive complexity of a whole file is too high | on, max 200 |

## Why is this an issue?

Every function of a file can be under
[`cognitive-complexity`](../cognitive-complexity/README.md)'s max and the file still
be too much to hold in mind: to change it, a reader has to know which of
its many functions call which, and what they share. The
[cognitive complexity](../../docs/metrics.md#cognitive-complexity) of the whole
file, its functions and its top level added up, measures that. The rule
makes no claim about what bash does; it bounds a sum.

### Noncompliant code example

`tool.sh` defines 16 functions, `step1` to `step16`, each of 15 `if`s in a
row, a cognitive complexity of 15; then it calls two of them:

```bash
#!/usr/bin/env bash
step1() {
  if [[ ${1:-} == 1 ]]; then echo 1.1; fi
  if [[ ${1:-} == 2 ]]; then echo 1.2; fi
  # ... to the 15th if
}
# ... step2 to step16, built the same way
step16 3; step1 15
```

The file adds up to 240, and no function is over 15:
[`cognitive-complexity`](../cognitive-complexity/README.md) reports nothing,
`file-complexity` reports the file.

```text
tool.sh:1 warning file has a cognitive complexity of 240 in total: split it into libraries (max 200) [file-complexity]
```

## How to fix it

Split the file into libraries by topic, sourced by the script. Bash runs
the functions of a sourced file as if the script defined them.

### Compliant solution

`lib/first.sh` holds `step1` to `step8`, `lib/second.sh` `step9` to
`step16`: 120 each. The script sources them, and prints what it printed,
`16.3` then `1.15`. bashq reports none of the three files.

```bash
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/first.sh"
source "$(dirname "${BASH_SOURCE[0]}")/lib/second.sh"
step16 3; step1 15
```

## What bashq reports

A file whose functions and top level add up to more than the max: 200
passes, 201 is reported. The finding is on line 1, for the whole file. A
file of 13 such functions and one of 5 `if`s adds up to 200, and passes;
one `if` more, outside functions, makes 201:

```text
at.sh:1 warning file has a cognitive complexity of 201 in total: split it into libraries (max 200) [file-complexity]
```

The top level counts in the total: 13 functions of 15 and one `if` make
196, reported with a max of 195.

## Resources

- [docs/metrics.md](../../docs/metrics.md#cognitive-complexity): how the cognitive
  complexity of a function is counted.
