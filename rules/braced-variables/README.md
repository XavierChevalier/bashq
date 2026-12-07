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

```bash file=backup.sh
#!/usr/bin/env bash
name="$1"
echo "$name_backup"
```

`name_backup` is not set: the script prints an empty line, and under
`set -u` it stops.

```console
$ bashq check --rule braced-variables backup.sh
backup.sh:3:7 note $name_backup has no braces: write ${name_backup} [braced-variables]

✗ 1 issue: braced-variables 1 (1 file, 0 functions)
$ bash backup.sh db; echo "exit status: $?"

exit status: 0
$ bash -u backup.sh db; echo "exit status: $?"
backup.sh: line 3: name_backup: unbound variable
exit status: 1
```

## How to fix it

Write `"${name}"`. In arithmetic, drop the `$`: `$(( n + 1 ))`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
name="$1"
echo "${name}_backup"
```

```console
$ bashq check --rule braced-variables backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh db
db_backup
```

## What bashq reports

An expansion of a named variable without braces. One finding per line, at
its first unbraced expansion:

```bash file=two.sh
#!/usr/bin/env bash
cp "$src" "$dst"
```

```console
$ bashq check --rule braced-variables two.sh
two.sh:2:5 note $src has no braces: write ${src} [braced-variables]

✗ 1 issue: braced-variables 1 (1 file, 0 functions)
```

The rule is off by default: it reports nearly every line of code that did
not follow the convention from the start (5,165 findings on 158 system
scripts). Turn it on when braces are your convention, and accept the
existing findings in the [baseline](../../docs/baseline.md):

```yaml file=on.yaml
rules:
  braced-variables: {enabled: true}
```

```console
$ bashq check --shellcheck never two.sh | grep -c '\[braced-variables\]'
0
$ bashq check --shellcheck never --config on.yaml two.sh | grep -c '\[braced-variables\]'
1
```

## What is not reported

- positional and special parameters, `$1`, `$@`, `$*`, `$#`, `$?`, `$$`,
  `$!`, `$0`, `$-`, which the guide leaves unbraced;
- arithmetic, `$(( n + 1 ))`, `(( i > 0 ))`, `let`, `for (( … ))`, where
  variables need no `$` at all;
- text: single quotes and quoted heredocs (`<<'EOF'`), which expand
  nothing.

```bash file=exempt.sh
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

```console
$ bashq check --rule braced-variables exempt.sh
✓ No issues (1 file, 0 functions)
$ bash -c 'n=4; echo "$(( n + 1 ))"; (( n > 3 )) && echo more'
5
more
```

Single quotes and a quoted heredoc keep `$name` as text:

```bash file=text.sh
#!/usr/bin/env bash
name=db
echo '$name'
cat <<'EOF'
$name
EOF
```

```console
$ bashq check --rule braced-variables text.sh
✓ No issues (1 file, 0 functions)
$ bash text.sh
$name
$name
```

## Resources

- [Google shell style guide: variable expansion](https://google.github.io/styleguide/shellguide.html#variable-expansion)
- [Bash manual: shell parameter expansion](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameter-Expansion):
  "The braces are required when parameter is a positional parameter with
  more than one digit, or when parameter is followed by a character that is
  not to be interpreted as part of its name."
