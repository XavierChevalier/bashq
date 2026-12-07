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

`long.sh`, a script of 1001 lines that prints the numbers from 2 to 1001:

```bash
#!/usr/bin/env bash
echo 2
echo 3
# ... one line per number, to
echo 1001
```

```text
long.sh:1 warning file is 1001 lines long (max 1000) [file-length]
```

## How to fix it

Split the file into libraries, one per topic, that the script `source`s.
Bash runs the code of a sourced file as if it were the script's own.

### Compliant solution

The same lines, in two libraries that the script sources: `lib/first.sh`
holds `echo 2` to `echo 501`, `lib/second.sh` `echo 502` to `echo 1001`.
No file is over 1000 lines, and the script prints what it printed.

```bash
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/first.sh"
source "$(dirname "${BASH_SOURCE[0]}")/lib/second.sh"
```

## What bashq reports

A file with more lines than the max: 1000 pass, 1001 are reported. The
finding is on line 1, for the whole file.

Every line counts, blank and comment lines included: a shebang followed by
500 comments, each with a blank line after it, makes 1001 lines, and is
reported.

```bash
#!/usr/bin/env bash
# step 1

# step 2

# ... to step 500
```

## Resources

- [Bash manual: `source`](https://www.gnu.org/software/bash/manual/bash.html#index-source)
