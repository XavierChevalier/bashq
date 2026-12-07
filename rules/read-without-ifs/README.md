[Documentation](../../docs/README.md) › [Rules](../README.md) › `read-without-ifs`

# read-without-ifs

| Reports | Default |
| --- | --- |
| while read without IFS= trims the lines | on |

## Why is this an issue?

`read` splits its line on the characters of `IFS`, space, tab and newline
by default, and with one variable it removes the blanks at both ends of the
line. A `while read -r line` loop meant to copy a file line by line changes
every indented line, and every line that ends with spaces or tabs: the
indentation of YAML or Python, the trailing tab of a TSV column.

### Noncompliant code example

```bash file=import.sh
#!/usr/bin/env bash
while read -r line; do
  echo "[${line}]"
done <"$1"
```

The data holds a line that starts with two spaces and ends with a tab, and
one with a tab inside and two spaces at its end (`cat -A` shows a tab as
`^I` and the end of a line as `$`):

```console
$ printf '  indented\t\ntab\tinside  \n' >data.txt
$ cat -A data.txt
  indented^I$
tab^Iinside  $
$ bashq check --rule read-without-ifs import.sh
import.sh:2:7 warning read trims the blanks around each line: write while IFS= read -r line [read-without-ifs]

✗ 1 issue: read-without-ifs 1 (1 file, 0 functions)
$ bash import.sh data.txt | cat -A
[indented]$
[tab^Iinside]$
```

## How to fix it

Empty `IFS` for the `read`, as a prefix that lasts that command only:
`while IFS= read -r line; do`.

### Compliant solution

```bash file=import.sh
#!/usr/bin/env bash
while IFS= read -r line; do
  echo "[${line}]"
done <"$1"
```

```console
$ bashq check --rule read-without-ifs import.sh
✓ No issues (1 file, 0 functions)
$ bash import.sh data.txt | cat -A
[  indented^I]$
[tab^Iinside  ]$
```

## What bashq reports

`read` in the condition of a `while` loop, reading one variable, without
`IFS=` before it.

## What is not reported

- `read` into several variables (`read -r key value`): splitting on `IFS`
  is the point;
- `read -a`, which splits into an array on purpose;
- a missing `-r`, which ShellCheck reports (SC2162).

```bash file=kept.sh
#!/usr/bin/env bash
while read -r key value; do
  echo "[${key}] [${value}]"
done <"$1"
while read -r -a words; do
  echo "${#words[@]}"
done <"$1"
```

```console
$ bashq check --rule read-without-ifs kept.sh
✓ No issues (1 file, 0 functions)
$ bash kept.sh data.txt
[indented] []
[tab] [inside]
1
2
```

Without `-r`, `read` takes a backslash as an escape and removes it, even
with `IFS=`:

```console
$ IFS= read line <<<'C:\temp\new'; echo "$line"
C:tempnew
```

```bash file=no-r.sh
#!/usr/bin/env bash
while IFS= read line; do echo "$line"; done
```

```console requires=shellcheck
$ shellcheck --format=gcc no-r.sh | grep -o SC2162
SC2162
```

## Resources

- [Bash manual: Bash Builtins (`read`)](https://www.gnu.org/software/bash/manual/bash.html#index-read)
- [BashFAQ/001: How can I read a file line-by-line?](https://mywiki.wooledge.org/BashFAQ/001)
- [ShellCheck SC2162](https://www.shellcheck.net/wiki/SC2162): `read`
  without `-r` mangles backslashes.
