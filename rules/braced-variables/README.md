[Documentation](../../docs/README.md) › [Rules](../README.md) › `braced-variables`

# braced-variables

| Reports | Default |
| --- | --- |
| an expansion without braces: $var instead of ${var} | off, note |

## Why is this an issue?

A variable is expanded without braces: `$name` instead of `${name}`, as
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#variable-expansion)
asks. Without braces, bash takes every letter, digit and `_` that follows
as part of the name: `"$name_backup"` is the variable `name_backup`, not
`$name` followed by `_backup`. With braces, every expansion looks the same
and none can be misread.

### Noncompliant code example

```bash
#!/usr/bin/env bash
name="$1"
echo "$name_backup"
```

`name_backup` is not set: run with `db`, the script prints an empty line
and succeeds; under `set -u` (`bash -u`), it stops with
`name_backup: unbound variable` and status 1.

```text
backup.sh:3:7 note $name_backup has no braces: write ${name_backup} [braced-variables]
```

## How to fix it

Write `"${name}"`. In arithmetic, drop the `$`: `$(( n + 1 ))`.

### Compliant solution

```bash
#!/usr/bin/env bash
name="$1"
echo "${name}_backup"
```

Run with `db`, it prints `db_backup`.

## What bashq reports

An expansion of a named variable without braces. One finding per line, at
its first unbraced expansion: `cp "$src" "$dst"` is one finding, on `$src`.

The rule is off by default: it reports nearly every line of code that did
not follow the convention from the start (5,165 findings on 158 system
scripts). Turn it on when braces are your convention, and accept the
existing findings in the [baseline](../../docs/baseline.md):

```yaml
rules:
  braced-variables: {enabled: true}
```

## What is not reported

- positional and special parameters, `$1`, `$@`, `$*`, `$#`, `$?`, `$$`,
  `$!`, `$0`, `$-`, which the guide leaves unbraced;
- arithmetic, `$(( n + 1 ))`, `(( i > 0 ))`, `let`, `for (( … ))`, where
  variables need no `$` at all: with `n=4`, `$(( n + 1 ))` is 5 and
  `(( n > 3 ))` is true;
- text: single quotes and quoted heredocs (`<<'EOF'`), which expand
  nothing: `echo '$name'` prints `$name` itself.

```bash
#!/usr/bin/env bash
echo "$1" "$@" "$*" "$#" "$?" "$$" "$!" "$0" "$-"
echo "$(( n + 1 ))" "$(( $n + 1 ))"
(( i > 0 ))
let 'j = i + 1'
for (( k = 0; k < n; k++ )); do :; done
echo '$name'
cat <<'EOF'
$name
EOF
```

## Resources

- [Google shell style guide: variable expansion](https://google.github.io/styleguide/shellguide.html#variable-expansion)
- [Bash manual: shell parameter expansion](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameter-Expansion):
  "The braces are required when parameter is a positional parameter with
  more than one digit, or when parameter is followed by a character that is
  not to be interpreted as part of its name."
