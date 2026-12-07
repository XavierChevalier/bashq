[Documentation](../../docs/README.md) › [Rules](../README.md) › `embedded-program-length`

# embedded-program-length

| Reports | Default |
| --- | --- |
| an awk, sed, jq or python program inside the script is too long | on, max 20 |

## Why is this an issue?

A long program in another language, written inside the script, gets none
of the care a program of its own gets: no syntax highlighting, no linter,
no tests. And its quoting mixes with the shell's: the program sits in a
single-quoted string, so the first `'` it holds, in a comment or a message,
ends the string, and the shell reads the rest. The length is a convention
(at most 20 lines by default); the broken quoting is a behaviour.

### Noncompliant code example

<!--
```bash run
printf '%s\n' 3 30 7 >numbers.txt
```
-->

```bash file=stats.sh
#!/usr/bin/env bash
# Prints statistics of a column of numbers.
awk '
# The count, sum, mean, min, max and median of column 1.
{
  v = $1 + 0
  values[++n] = v
  sum += v
  if (n == 1 || v < min) min = v
  if (n == 1 || v > max) max = v
}
END {
  if (n == 0) {
    print "no values"
    exit 1
  }
  # an insertion sort, for the median
  for (i = 2; i <= n; i++) {
    x = values[i]
    for (j = i - 1; j >= 1 && values[j] > x; j--)
      values[j + 1] = values[j]
    values[j + 1] = x
  }
  if (n % 2)
    median = values[(n + 1) / 2]
  else
    median = (values[n / 2] + values[n / 2 + 1]) / 2
  printf "count  %d\n", n
  printf "sum    %g\n", sum
  printf "mean   %g\n", sum / n
  printf "min    %g\n", min
  printf "max    %g\n", max
  printf "median %g\n", median
}
' "$1"
```

```console
$ bashq check --rule embedded-program-length stats.sh
stats.sh:3:1 warning awk program is 33 lines long: move it to a file of its own (max 20) [embedded-program-length]

✗ 1 issue: embedded-program-length 1 (1 file, 0 functions)
$ bash stats.sh numbers.txt
count  3
sum    40
mean   13.3333
min    3
max    30
median 7
```

One apostrophe in that program, a comment that says `there's`, and the
script breaks: the `'` ends the awk program in the middle, so awk gets
half a program and fails, and bash reads the other half as shell code,
up to a syntax error. The messages vary with the awk and the bash
version; the status does not:

```console
$ sed "s/for the median/for the median, if there's one/" stats.sh >broken.sh
$ bash broken.sh numbers.txt; echo "exit status: $?"
…
broken.sh: line 18: syntax error near unexpected token…
…
exit status: 2
```

## How to fix it

Move the program to a file next to the script (`stats.awk`) and run it
with `awk -f "$(dirname "${BASH_SOURCE[0]}")/stats.awk"`, or rewrite the
script in that language. The file is a program of its own: an editor
highlights it, a linter reads it, and its quotes are its own.

### Compliant solution

```bash file=stats.awk
# The count, sum, mean, min, max and median of column 1.
{
  v = $1 + 0
  values[++n] = v
  sum += v
  if (n == 1 || v < min) min = v
  if (n == 1 || v > max) max = v
}
END {
  if (n == 0) {
    print "no values"
    exit 1
  }
  # an insertion sort, for the median
  for (i = 2; i <= n; i++) {
    x = values[i]
    for (j = i - 1; j >= 1 && values[j] > x; j--)
      values[j + 1] = values[j]
    values[j + 1] = x
  }
  if (n % 2)
    median = values[(n + 1) / 2]
  else
    median = (values[n / 2] + values[n / 2 + 1]) / 2
  printf "count  %d\n", n
  printf "sum    %g\n", sum
  printf "mean   %g\n", sum / n
  printf "min    %g\n", min
  printf "max    %g\n", max
  printf "median %g\n", median
}
```

```bash file=stats.sh
#!/usr/bin/env bash
# Prints statistics of a column of numbers.
awk -f "$(dirname "${BASH_SOURCE[0]}")/stats.awk" "$1"
```

The script prints what it printed, and finds its awk file from any
directory:

```console
$ bashq check --rule embedded-program-length stats.sh
✓ No issues (1 file, 0 functions)
$ bash stats.sh numbers.txt
count  3
sum    40
mean   13.3333
min    3
max    30
median 7
$ mkdir -p elsewhere && (cd elsewhere && bash ../stats.sh ../numbers.txt)
count  3
sum    40
mean   13.3333
min    3
max    30
median 7
```

In a file, the apostrophe is only a character:

```console
$ sed -i "s/for the median/for the median, if there's one/" stats.awk
$ bash stats.sh numbers.txt; echo "exit status: $?"
count  3
sum    40
mean   13.3333
min    3
max    30
median 7
exit status: 0
```

## What bashq reports

A program in another language, written inside the script, longer than the
max (default 20 lines; `--max embedded-program-length=N` changes it):

- the program of `awk` (and `gawk`, `mawk`, `nawk`), `sed` and `jq`;
- the code given to `perl -e` / `-E`, `python -c`, `ruby -e`, `node -e`,
  `php -r`;
- a heredoc that `python`, `perl`, `ruby`, `node` or `php` reads as its
  program (`python3 - <<'EOF'`).

With a max of 3, a program of 4 lines is reported for each of them:

```bash file=all.sh
#!/usr/bin/env bash
gawk '# 1
# 2
# 3
# 4' a
sed -e '# 1
# 2
# 3
# 4' a
jq '# 1
# 2
# 3
# 4' a.json
perl -e '# 1
# 2
# 3
# 4'
python3 -c '# 1
# 2
# 3
# 4'
ruby -e '# 1
# 2
# 3
# 4'
node -e '// 1
// 2
// 3
// 4'
php -r '// 1
// 2
// 3
// 4'
python3 - <<'PY'
# 1
# 2
# 3
# 4
PY
```

```console
$ bashq check --rule embedded-program-length --max embedded-program-length=3 all.sh
all.sh:2:1 warning awk program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]
all.sh:6:1 warning sed program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]
all.sh:10:1 warning jq program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]
all.sh:14:1 warning perl program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]
all.sh:18:1 warning python program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]
all.sh:22:1 warning ruby program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]
all.sh:26:1 warning node program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]
all.sh:30:1 warning php program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]
all.sh:34:1 warning python program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]

✗ 9 issues: embedded-program-length 9 (1 file, 0 functions)
```

## What is not reported

A program read from a file (`awk -f prog.awk`, `jq -f filter.jq`,
`python3 tool.py`), nor a module (`python3 -m json.tool`): a heredoc they
read is their data, not their program.

```bash file=files.sh
#!/usr/bin/env bash
awk -f prog.awk a
jq -f filter.jq a.json
python3 tool.py <<'DATA'
1
2
3
4
DATA
python3 -m json.tool <<'JSON'
{
  "a": 1,
  "b": 2
}
JSON
```

```console
$ bashq check --rule embedded-program-length --max embedded-program-length=3 files.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: Single Quotes](https://www.gnu.org/software/bash/manual/bash.html#Single-Quotes):
  "A single quote may not occur between single quotes, even when preceded
  by a backslash."
- [GNU awk manual: Options](https://www.gnu.org/software/gawk/manual/html_node/Options.html)
  (`-f progfile`).
