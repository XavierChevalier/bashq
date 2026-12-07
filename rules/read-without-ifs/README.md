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

`import.sh`:

```bash
#!/usr/bin/env bash
while read -r line; do
  echo "[${line}]"
done <"$1"
```

```text
import.sh:2:7 warning read trims the blanks around each line: write while IFS= read -r line [read-without-ifs]
```

Given a file whose first line starts with two spaces and ends with a tab,
and whose second line has a tab inside and two spaces at its end, the
script prints `[indented]`, then `tab`, a tab and `inside` in brackets:
the blanks at both ends are gone, the tab inside stays.

## How to fix it

Empty `IFS` for the `read`, as a prefix that lasts that command only:
`while IFS= read -r line; do`.

### Compliant solution

```bash
#!/usr/bin/env bash
while IFS= read -r line; do
  echo "[${line}]"
done <"$1"
```

On the same file, the script prints each line as it is, with its leading
spaces and its trailing tab or spaces.

## What bashq reports

`read` in the condition of a `while` loop, reading one variable, without
`IFS=` before it.

## What is not reported

- `read` into several variables (`read -r key value`): splitting on `IFS`
  is the point;
- `read -a`, which splits into an array on purpose;
- a missing `-r`, which ShellCheck reports (SC2162).

```bash
#!/usr/bin/env bash
while read -r key value; do
  echo "[${key}] [${value}]"
done <"$1"
while read -r -a words; do
  echo "${#words[@]}"
done <"$1"
```

None of these is reported. On the same file, the first loop prints
`[indented] []` and `[tab] [inside]`, the second `1` and `2`.

Without `-r`, `read` takes a backslash as an escape and removes it, even
with `IFS=`: `IFS= read line` on `C:\temp\new` gives `C:tempnew`. ShellCheck
reports `while IFS= read line` as SC2162.

## Resources

- [Bash manual: Bash Builtins (`read`)](https://www.gnu.org/software/bash/manual/bash.html#index-read)
- [BashFAQ/001: How can I read a file line-by-line?](https://mywiki.wooledge.org/BashFAQ/001)
- [ShellCheck SC2162](https://www.shellcheck.net/wiki/SC2162): `read`
  without `-r` mangles backslashes.
