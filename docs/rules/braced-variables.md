[Documentation](../README.md) › [Rules](README.md) › `braced-variables`

# braced-variables

| Reports | Default |
| --- | --- |
| an expansion without braces: $var instead of ${var} | off, note |

A variable is expanded without braces: `$name` instead of `${name}`, as
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#variable-expansion)
asks. With braces, `"${name}_backup"` cannot be misread as `$name_backup`,
and every expansion looks the same.

```text
backup.sh:21:9 note $name has no braces: write ${name} [braced-variables]
```

One finding per line, at its first unbraced expansion. Not reported:

- positional and special parameters, `$1`, `$@`, `$*`, `$#`, `$?`, `$$`,
  `$!`, `$0`, `$-`, which the guide leaves unbraced;
- arithmetic, `$(( n + 1 ))`, `(( i > 0 ))`, `let`, `for (( … ))`, where
  variables need no `$` at all;
- text: single quotes and quoted heredocs (`<<'EOF'`).

Off by default: it reports nearly every line of code that did not follow
the convention from the start (5,165 findings on 158 system scripts).
Turn it on when braces are your convention, and accept the existing
findings in the [baseline](../baseline.md):

```yaml
rules:
  braced-variables: {enabled: true}
```

**Fix it.** Write `"${name}"`. In arithmetic, drop the `$`: `$(( n + 1 ))`.
