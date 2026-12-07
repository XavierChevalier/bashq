[Documentation](../README.md) › [Rules](README.md) › `commented-code`

# commented-code

| Reports | Default |
| --- | --- |
| a comment holds code: delete it, version control keeps it | on |

A block of comment lines holds code. Commented-out code rots: nobody knows
whether it still works, or why it was turned off. Version control keeps the
old code; delete it.

```text
cleanup.sh:40 warning commented-out code: delete it, version control keeps it [commented-code]
```

Most English sentences are valid bash, a command and its arguments, so a
comment is code only when it parses and holds something prose does not:

- an assignment (`# retries=3`), a declaration with a value
  (`# export PATH=…`);
- a compound command (`# if [[ -n $x ]]; then`, `# for f in *; do`), a test
  (`# [[ -f $f ]] || exit`), a function header (`# old_main() {`), a keyword
  alone (`# fi`, `# done`);
- a pipe or a list where one side is code, or both are commands bashq knows
  (`# cat file | sort`, `# make && make install`);
- a command bashq knows (`echo`, `rm`, `git`, `curl`… or a function of the
  file) with an option, an expansion, a `"string"` or a redirection
  (`# rm -rf "$dir"`, `# echo "$x"`).

Prose is not reported: a sentence (a capital, then a full stop), a usage
line with `<placeholders>`, a phrase in parentheses, a table drawn with
`|`, a known command with plain words (`# cd into the build directory`).
Trailing comments, the shebang and directives (`shellcheck`, `vim:`) are
never code. A block is reported once, on its first line of code.

**Fix it.** Delete the code. If it documents how to call something, say so
in prose, or write it as an example: `# Example: deploy.sh -n 1.2 web1`.
