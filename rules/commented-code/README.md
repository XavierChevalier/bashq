[Documentation](../../docs/README.md) › [Rules](../README.md) › `commented-code`

# commented-code

| Reports | Default |
| --- | --- |
| a comment holds code: delete it, version control keeps it | on |

## Why is this an issue?

A block of comment lines holds code. Commented-out code rots: nobody knows
whether it still works, or why it was turned off, and it does not run,
whatever the comment above it says. Version control keeps the old code.

### Noncompliant code example

```bash
#!/usr/bin/env bash
dir="$1"
# Removes the build directory.
# rm -rf "$dir"
echo "cleaned ${dir}"
```

Run on `build`, the script prints `cleaned build`, and the directory is
still there: the `rm` is a comment.

```text
cleanup.sh:4 warning commented-out code: delete it, version control keeps it [commented-code]
```

## How to fix it

Delete the code, or bring it back to life. If it documents how to call
something, say so in prose, or write it as an example:
`# Example: deploy.sh -n 1.2 web1`.

### Compliant solution

```bash
#!/usr/bin/env bash
dir="$1"
# Removes the build directory.
rm -rf "$dir"
echo "cleaned ${dir}"
```

bashq does not report it, and the script removes `build` before it says so.

Code deleted from a file is still in its history: after a commit that
deletes the `rm` line, `git show HEAD~1:cleanup.sh` still shows it.

## What bashq reports

Most English sentences are valid bash, a command and its arguments:
`bash -n` finds no syntax error in `cd into the build directory`,
`remove the old archives first` or `see the manual for details`.

So a comment is code only when it parses and holds something prose does
not:

- an assignment (`# retries=3`), a declaration with a value
  (`# export PATH=…`);
- a compound command (`# if [[ -n $x ]]; then`, `# for f in *; do`), a test
  (`# [[ -f $f ]] || exit`), a function header (`# old_main() {`), a keyword
  alone (`# fi`, `# done`);
- a pipe or a list where one side is code, or both are commands bashq knows
  (`# cat file | sort`, `# make && make install`);
- a command bashq knows (`echo`, `rm`, `git`, `curl`… or a function of the
  file) with an option, an expansion, a `"string"` or a redirection
  (`# rm -rf "$dir"`, `# echo "$x"`, `# main --dry-run`).

```bash
#!/usr/bin/env bash
main() { :; }
# retries=3
main
# export PATH=/opt/bin:$PATH
main
# if [[ -n $x ]]; then
main
# for f in *; do
main
# [[ -f $f ]] || exit
main
# old_main() {
main
# fi
main
# done
main
# cat file | sort
main
# make && make install
main
# rm -rf "$dir"
main
# echo "$x"
main
# main --dry-run
main
```

bashq reports each of the 13 comments.

A block is reported once, on its first line of code:

```bash
#!/usr/bin/env bash
echo start
# The old way:
# for f in *.log; do
#   rm -f "$f"
# done
echo end
```

```text
block.sh:4 warning commented-out code: delete it, version control keeps it [commented-code]
```

## What is not reported

Prose: a sentence (a capital, then a full stop), a usage line with
`<placeholders>`, a phrase in parentheses, a table drawn with `|`, a known
command with plain words (`# cd into the build directory`), an example
(`# Example: …`). Trailing comments, the shebang and directives
(`shellcheck`, `vim:`) are never code.

```bash
#!/usr/bin/env bash
main() { :; }
# Removes the build directory.
main
# deploy.sh [-n] <version> <host>...
main
# (see the manual)
main
# name | size | owner
main
# cd into the build directory
main
# shellcheck disable=SC2086
main
# vim: set ft=sh:
main
# Example: deploy.sh -n 1.2 web1
main
echo done # rm -rf "$dir"
main
```

bashq reports none of them.
