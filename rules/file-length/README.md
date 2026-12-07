[Documentation](../../docs/README.md) › [Rules](../README.md) › `file-length`

# file-length

| Reports | Default |
| --- | --- |
| a file is too long | on, max 1000 |

## Why is this an issue?

A file of more than a thousand lines holds several topics: a reader looks
for a function by scrolling, a change in one part means reviewing a file
that holds them all, and every function and global of the file can reach
every other. The default of 1000 lines is SonarQube's. The rule makes no
claim about what bash does; it bounds a length.

### Noncompliant code example

A script of 1001 lines, written by a loop:

```console
$ { echo '#!/usr/bin/env bash'; for i in $(seq 2 1001); do echo "echo $i"; done; } >long.sh
$ bashq check --rule file-length long.sh
long.sh:1 warning file is 1001 lines long (max 1000) [file-length]

✗ 1 issue: file-length 1 (1 file, 0 functions)
$ bash long.sh >before.txt; tail -n 1 before.txt
1001
```

## How to fix it

Split the file into libraries, one per topic, that the script `source`s.
bash runs the code of a sourced file as if it were the script's own.

### Compliant solution

The same lines, in two libraries that the script sources:

```bash file=long.sh
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/first.sh"
source "$(dirname "${BASH_SOURCE[0]}")/lib/second.sh"
```

```console
$ mkdir lib
$ for i in $(seq 2 501); do echo "echo $i"; done >lib/first.sh
$ for i in $(seq 502 1001); do echo "echo $i"; done >lib/second.sh
$ bashq check --rule file-length long.sh lib/first.sh lib/second.sh
✓ No issues (3 files, 0 functions)
$ bash long.sh | cmp - before.txt && echo "same output"
same output
```

## What bashq reports

A file with more lines than the max: 1000 pass, 1001 are reported. The
finding is on line 1, for the whole file.

```console
$ { echo '#!/usr/bin/env bash'; for i in $(seq 2 1000); do echo "echo $i"; done; } >at.sh
$ bashq check --rule file-length at.sh
✓ No issues (1 file, 0 functions)
```

Every line counts, blank and comment lines included:

```console
$ { echo '#!/usr/bin/env bash'; for i in $(seq 500); do echo "# step $i"; echo; done; } >comments.sh
$ bashq check --rule file-length comments.sh
comments.sh:1 warning file is 1001 lines long (max 1000) [file-length]

✗ 1 issue: file-length 1 (1 file, 0 functions)
```

## Resources

- [Bash manual: `source`](https://www.gnu.org/software/bash/manual/bash.html#index-source)
