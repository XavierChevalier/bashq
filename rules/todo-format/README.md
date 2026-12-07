[Documentation](../../docs/README.md) › [Rules](../README.md) › `todo-format`

# todo-format

| Reports | Default |
| --- | --- |
| a TODO without an owner: TODO(name) | on, pattern, note |

## Why is this an issue?

A `TODO`, `FIXME`, `XXX` or `HACK` comment does not say who owns it. A
marker nobody owns stays forever: nobody knows whom to ask what is left to
do, nor whether it still matters. It is a convention: bash ignores
comments. The default asks for the marker followed by its owner, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#todo-comments):
`TODO(alice): retry on timeout`.

### Noncompliant code example

```bash file=release.sh
#!/usr/bin/env bash
# Uploads the release.
upload() {
  # TODO retry on timeout
  curl -fsS -T "$1" https://example.invalid/
}
```

```console
$ bashq check --rule todo-format release.sh
release.sh:4:3 note TODO comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]

✗ 1 issue: todo-format 1 (1 file, 1 function)
```

## How to fix it

Name the owner, or the issue that tracks the work (see `pattern` below).

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
# Uploads the release.
upload() {
  # TODO(alice): retry on timeout
  curl -fsS -T "$1" https://example.invalid/
}
```

```console
$ bashq check --rule todo-format release.sh
✓ No issues (1 file, 1 function)
```

## What bashq reports

Each of the four markers needs an owner:

```console
$ for marker in TODO FIXME XXX HACK; do
>   printf '#!/usr/bin/env bash\n# Says hi.\n# %s: handle errors\n# %s(bob): handle errors\necho hi\n' "$marker" "$marker" >todo.sh
>   bashq check --rule todo-format todo.sh | grep '\[todo-format\]'
> done
todo.sh:3:1 note TODO comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]
todo.sh:3:1 note FIXME comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]
todo.sh:3:1 note XXX comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]
todo.sh:3:1 note HACK comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]
```

The pattern is matched from the marker, which may be anywhere in the
comment, a comment at the end of a line included:

```bash file=later.sh
#!/usr/bin/env bash
# Says hi. TODO(alice): say it louder
echo hi # quietly for now, FIXME: say it louder
```

```console
$ bashq check --rule todo-format later.sh
later.sh:3:9 note FIXME comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]

✗ 1 issue: todo-format 1 (1 file, 0 functions)
```

Each comment is reported once, at its first marker that does not match:

```bash file=twice.sh
#!/usr/bin/env bash
# Says hi.
# TODO and FIXME: both unowned
echo hi
```

```console
$ bashq check --rule todo-format twice.sh
twice.sh:3:1 note TODO comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]

✗ 1 issue: todo-format 1 (1 file, 0 functions)
```

Set another convention, such as an issue number, with `pattern`. It then
replaces the default: an owner alone no longer passes.

```bash file=issues.yaml
rules:
  todo-format:
    pattern: '^(TODO|FIXME) #[0-9]+:'   # TODO #123: …
```

```bash file=issue.sh
#!/usr/bin/env bash
# Says hi.
# TODO #123: say it louder
echo hi
```

```console
$ bashq check --config issues.yaml --rule todo-format issue.sh
✓ No issues (1 file, 0 functions)
$ bashq check --config issues.yaml --rule todo-format release.sh
release.sh:4:3 note TODO comment does not match ^(TODO|FIXME) #[0-9]+: (say who owns it, TODO(name): …) [todo-format]

✗ 1 issue: todo-format 1 (1 file, 1 function)
```

## What is not reported

A marker that matches the pattern, and a comment with no marker.
[`todo-comment`](../todo-comment/README.md), off by default, reports every marker,
owned or not.

## Resources

- [Google shell style guide: TODO comments](https://google.github.io/styleguide/shellguide.html#todo-comments)
