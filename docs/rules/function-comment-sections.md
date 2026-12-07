[Documentation](../README.md) › [Rules](README.md) › `function-comment-sections`

# function-comment-sections

| Reports | Default |
| --- | --- |
| a function comment does not describe the arguments the function reads | on, note |

A function has a header comment and reads its arguments (`$1`…, `$@`, `$*`,
`$#`, or `shift`), but the comment does not say what they are. Reported
when the comment has none of: an `Arguments:` section (also `Args`,
`Params`, `Parameters`, `Usage`), a `$1`-style reference, or a `<name>`
placeholder.

```text
lib/fs.sh:21 note the comment of copy_tree does not describe the arguments it reads: add an Arguments: section, or name them ($1, <name>) [function-comment-sections]
```

A function with no comment at all is
[`function-comment`](function-comment.md)'s business, not this rule's.

**Fix it.** Follow
[Google's template](https://google.github.io/styleguide/shellguide.html#function-comments):

```bash
# Copies a directory tree, keeping modes and times.
# Arguments:
#   Source directory.
#   Destination directory, created when missing.
copy_tree() {
```
