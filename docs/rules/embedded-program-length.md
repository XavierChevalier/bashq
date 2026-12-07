[Documentation](../README.md) › [Rules](README.md) › `embedded-program-length`

# embedded-program-length

| Reports | Default |
| --- | --- |
| an awk, sed, jq or python program inside the script is too long | on, max 20 |

A program in another language, written inside the script, is longer than
the max (default 20 lines):

- the program of `awk` (and `gawk`, `mawk`, `nawk`), `sed` and `jq`;
- the code given to `perl -e` / `-E`, `python -c`, `ruby -e`, `node -e`,
  `php -r`;
- a heredoc that `python`, `perl`, `ruby`, `node` or `php` reads as its
  program (`python3 - <<'EOF'`).

```text
stats.sh:30:3 warning awk program is 34 lines long: move it to a file of its own (max 20) [embedded-program-length]
```

A program read from a file (`awk -f prog.awk`, `jq -f filter.jq`,
`python3 tool.py`) is not reported, nor a module (`python3 -m json.tool`).
Inside a script, such a program has no syntax highlighting, no linter and
no tests, and its quoting mixes with the shell's.

**Fix it.** Move the program to a file next to the script (`stats.awk`) and
run it with `awk -f "$(dirname "${BASH_SOURCE[0]}")/stats.awk"`, or rewrite
the script in that language.
