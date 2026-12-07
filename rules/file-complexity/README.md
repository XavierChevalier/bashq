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

The functions are long, so a helper writes them: `steps FROM TO` prints
the functions `stepFROM` to `stepTO`, each of 15 `if`s in a row, a
cognitive complexity of 15.

```bash file=gen.sh
steps() {
  local i j
  for ((i = $1; i <= $2; i++)); do
    echo "step${i}() {"
    for ((j = 1; j <= 15; j++)); do echo "  if [[ \${1:-} == ${j} ]]; then echo ${i}.${j}; fi"; done
    echo '}'
  done
}
```

A tool of 16 such functions: 240 in total, and no function over 15.

```console
$ source gen.sh
$ { echo '#!/usr/bin/env bash'; steps 1 16; echo 'step16 3; step1 15'; } >tool.sh
$ bashq check --rule file-complexity tool.sh
tool.sh:1 warning file has a cognitive complexity of 240 in total: split it into libraries (max 200) [file-complexity]

✗ 1 issue: file-complexity 1 (1 file, 16 functions)
$ bashq check --rule cognitive-complexity tool.sh
✓ No issues (1 file, 16 functions)
$ bashq metrics --format tsv tool.sh | tail -n +2 | cut -f4 | sort -u
15
$ bash tool.sh
16.3
1.15
```

## How to fix it

Split the file into libraries by topic, sourced by the script. bash runs
the functions of a sourced file as if the script defined them.

### Compliant solution

```bash file=tool.sh
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/first.sh"
source "$(dirname "${BASH_SOURCE[0]}")/lib/second.sh"
step16 3; step1 15
```

```console
$ mkdir lib
$ steps 1 8 >lib/first.sh
$ steps 9 16 >lib/second.sh
$ bashq check --rule file-complexity tool.sh lib/first.sh lib/second.sh
✓ No issues (3 files, 16 functions)
$ bash tool.sh
16.3
1.15
```

## What bashq reports

A file whose functions and top level add up to more than the max: 200
passes, 201 is reported. The finding is on line 1, for the whole file.

```console
$ { echo '#!/usr/bin/env bash'; steps 1 13; echo 'f() {'; for i in $(seq 5); do echo "  if [[ -n \$$i ]]; then :; fi"; done; echo '}'; } >at.sh
$ bashq check --rule file-complexity at.sh
✓ No issues (1 file, 14 functions)
$ echo 'if [[ -n ${1:-} ]]; then :; fi' >>at.sh
$ bashq check --rule file-complexity at.sh
at.sh:1 warning file has a cognitive complexity of 201 in total: split it into libraries (max 200) [file-complexity]

✗ 1 issue: file-complexity 1 (1 file, 14 functions)
```

The top level counts in the total: 13 functions of 15 and one `if` make
196.

```console
$ { echo '#!/usr/bin/env bash'; steps 1 13; echo 'if [[ -n ${1:-} ]]; then :; fi'; } >top.sh
$ bashq check --rule file-complexity --max file-complexity=195 top.sh
top.sh:1 warning file has a cognitive complexity of 196 in total: split it into libraries (max 195) [file-complexity]

✗ 1 issue: file-complexity 1 (1 file, 13 functions)
```

## Resources

- [docs/metrics.md](../../docs/metrics.md#cognitive-complexity): how the cognitive
  complexity of a function is counted.
