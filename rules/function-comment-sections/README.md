[Documentation](../../docs/README.md) › [Rules](../README.md) › `function-comment-sections`

# function-comment-sections

| Reports | Default |
| --- | --- |
| a function comment does not describe the arguments the function reads | on, note |

## Why is this an issue?

A function has a header comment and reads its arguments, but the comment
does not say what they are. A caller has to read the body to learn what
to pass, and in which order. It is a convention: bash ignores comments,
and the function runs the same with or without the description.

### Noncompliant code example

```bash
# Helpers on files.

# Copies a directory tree, keeping modes and times.
copy_tree() {
  cp -a -- "$1" "$2"
}
```

bashq reports it, here in `lib/fs.sh`:

```text
lib/fs.sh:4 note the comment of copy_tree does not describe the arguments it reads: add an Arguments: section, or name them ($1, <name>) [function-comment-sections]
```

## How to fix it

Describe the arguments, as in
[Google's template](https://google.github.io/styleguide/shellguide.html#function-comments):
an `Arguments:` section, one line per argument. The function copies the
tree the same way.

### Compliant solution

```bash
# Helpers on files.

# Copies a directory tree, keeping modes and times.
# Arguments:
#   Source directory.
#   Destination directory, created when missing.
copy_tree() {
  cp -a -- "$1" "$2"
}
```

## What bashq reports

A function with a header comment (the comment lines right above it,
directives aside) that reads its arguments: `$1`…, `${2}`, `$@`, `$*`,
`$#`, or `shift`. Each of them alone, as the body of a commented
function, is reported.

The comment describes the arguments when it has any of: an `Arguments:`
section (also `Args`, `Params`, `Parameters`, `Usage`, in any case), a
`$1`-style reference, or a `<name>` placeholder. Each of these comment
lines is enough:

```text
# Arguments:
# Args:
# Params:
# Parameters:
# Usage: copy_tree src dst
# $1 is the source, $2 the destination.
# Copies <src> to <dst>.
```

## What is not reported

A function with no comment at all: that is
[`function-comment`](../function-comment/README.md)'s business, not this rule's. A
function that reads no argument. The rule asks for the arguments only, not
for outputs or return values. Nothing below is reported:

```bash
# Helpers.

copy() {
  cp -a -- "$1" "$2"
}

# Prints the version of the app.
version() {
  cat VERSION
}

# Copies a tree.
# Arguments:
#   Source and destination directories.
copy_tree() {
  cp -a -- "$1" "$2" || return 1
}
```

## Resources

- [Google shell style guide: function comments](https://google.github.io/styleguide/shellguide.html#function-comments)
