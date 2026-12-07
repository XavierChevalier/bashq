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

```bash file=lib/fs.sh
# Helpers on files.

# Copies a directory tree, keeping modes and times.
copy_tree() {
  cp -a -- "$1" "$2"
}
```

```console
$ bashq check --rule function-comment-sections lib/fs.sh
lib/fs.sh:4 note the comment of copy_tree does not describe the arguments it reads: add an Arguments: section, or name them ($1, <name>) [function-comment-sections]

✗ 1 issue: function-comment-sections 1 (1 file, 1 function)
$ mkdir -p src && echo "data" >src/file
$ bash -c 'source lib/fs.sh; copy_tree src copy1' && cat copy1/file
data
```

## How to fix it

Describe the arguments, as in
[Google's template](https://google.github.io/styleguide/shellguide.html#function-comments):
an `Arguments:` section, one line per argument.

### Compliant solution

```bash file=lib/fs.sh
# Helpers on files.

# Copies a directory tree, keeping modes and times.
# Arguments:
#   Source directory.
#   Destination directory, created when missing.
copy_tree() {
  cp -a -- "$1" "$2"
}
```

```console
$ bashq check --rule function-comment-sections lib/fs.sh
✓ No issues (1 file, 1 function)
$ bash -c 'source lib/fs.sh; copy_tree src copy2' && cat copy2/file
data
```

## What bashq reports

A function with a header comment (the comment lines right above it,
directives aside) that reads its arguments: `$1`…, `${2}`, `$@`, `$*`,
`$#`, or `shift`. Each of them counts:

```console
$ for body in 'echo "$1"' 'echo "${2}"' 'echo "$@"' 'echo "$*"' 'echo "$#"' 'shift'; do
>   printf '# Helpers.\n\n# Does the work.\nwork() {\n  %s\n}\n' "$body" >reads.sh
>   bashq check --rule function-comment-sections reads.sh | grep -q '\[function-comment-sections\]' && echo "$body: reported"
> done
echo "$1": reported
echo "${2}": reported
echo "$@": reported
echo "$*": reported
echo "$#": reported
shift: reported
```

The comment describes the arguments when it has any of: an `Arguments:`
section (also `Args`, `Params`, `Parameters`, `Usage`, in any case), a
`$1`-style reference, or a `<name>` placeholder.

```console
$ for line in 'Arguments:' 'Args:' 'Params:' 'Parameters:' 'Usage: copy_tree src dst' \
>     '$1 is the source, $2 the destination.' 'Copies <src> to <dst>.'; do
>   printf '# Helpers.\n\n# Copies a tree.\n# %s\ncopy_tree() {\n  cp -a -- "$1" "$2"\n}\n' "$line" >describes.sh
>   bashq check --rule function-comment-sections describes.sh | grep -q '\[function-comment-sections\]' || echo "$line: not reported"
> done
Arguments:: not reported
Args:: not reported
Params:: not reported
Parameters:: not reported
Usage: copy_tree src dst: not reported
$1 is the source, $2 the destination.: not reported
Copies <src> to <dst>.: not reported
```

## What is not reported

A function with no comment at all: that is
[`function-comment`](../function-comment/README.md)'s business, not this rule's. A
function that reads no argument. The rule asks for the arguments only, not
for outputs or return values.

```bash file=lib/more.sh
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

```console
$ bashq check --rule function-comment-sections lib/more.sh
✓ No issues (1 file, 3 functions)
```

## Resources

- [Google shell style guide: function comments](https://google.github.io/styleguide/shellguide.html#function-comments)
