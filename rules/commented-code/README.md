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

```bash file=cleanup.sh
#!/usr/bin/env bash
dir="$1"
# Removes the build directory.
# rm -rf "$dir"
echo "cleaned ${dir}"
```

The script says it cleaned the directory, and the directory is still there:

```console
$ bashq check --rule commented-code cleanup.sh
cleanup.sh:4 warning commented-out code: delete it, version control keeps it [commented-code]

✗ 1 issue: commented-code 1 (1 file, 0 functions)
$ mkdir build && bash cleanup.sh build && ls -d build
cleaned build
build
```

## How to fix it

Delete the code, or bring it back to life. If it documents how to call
something, say so in prose, or write it as an example:
`# Example: deploy.sh -n 1.2 web1`.

### Compliant solution

```bash file=cleanup.sh
#!/usr/bin/env bash
dir="$1"
# Removes the build directory.
rm -rf "$dir"
echo "cleaned ${dir}"
```

```console
$ bashq check --rule commented-code cleanup.sh
✓ No issues (1 file, 0 functions)
$ bash cleanup.sh build && ls -d build 2>/dev/null || echo "build is gone"
cleaned build
build is gone
```

Code deleted from a file is still in its history:

```console requires=git
$ export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=$PWD/gitconfig
$ git init -q repo && cp cleanup.sh repo/ && cd repo
$ git add cleanup.sh && git -c user.name=me -c user.email=me@example.com commit -qm "clean up"
$ sed -i '/^rm -rf/d' cleanup.sh && git -c user.name=me -c user.email=me@example.com commit -qam "drop the rm"
$ git show HEAD~1:cleanup.sh | grep rm
rm -rf "$dir"
$ cd ..
```

## What bashq reports

Most English sentences are valid bash, a command and its arguments:

```console
$ bash -n -c 'cd into the build directory' && bash -n -c 'remove the old archives first' && bash -n -c 'see the manual for details' && echo "valid bash"
valid bash
```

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

```bash file=code.sh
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

```console
$ bashq check --rule commented-code code.sh
code.sh:3 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:5 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:7 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:9 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:11 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:13 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:15 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:17 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:19 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:21 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:23 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:25 warning commented-out code: delete it, version control keeps it [commented-code]
code.sh:27 warning commented-out code: delete it, version control keeps it [commented-code]

✗ 13 issues: commented-code 13 (1 file, 1 function)
```

A block is reported once, on its first line of code:

```bash file=block.sh
#!/usr/bin/env bash
echo start
# The old way:
# for f in *.log; do
#   rm -f "$f"
# done
echo end
```

```console
$ bashq check --rule commented-code block.sh
block.sh:4 warning commented-out code: delete it, version control keeps it [commented-code]

✗ 1 issue: commented-code 1 (1 file, 0 functions)
```

## What is not reported

Prose: a sentence (a capital, then a full stop), a usage line with
`<placeholders>`, a phrase in parentheses, a table drawn with `|`, a known
command with plain words (`# cd into the build directory`), an example
(`# Example: …`). Trailing comments, the shebang and directives
(`shellcheck`, `vim:`) are never code.

```bash file=prose.sh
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

```console
$ bashq check --rule commented-code prose.sh
✓ No issues (1 file, 1 function)
```
