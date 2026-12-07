[Documentation](../README.md) › [Rules](README.md) › `variable-naming`

# variable-naming

| Reports | Default |
| --- | --- |
| a local variable name does not follow the naming convention | on, pattern |

A variable a function declares with `local`, `declare` or `typeset` has a
name that does not match the convention: by default
`^[a-z_][a-z0-9_]*$`, lowercase words separated by `_`, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#variable-names).

```text
sync.sh:14:9 warning variable name hostName does not match ^[a-z_][a-z0-9_]*$ [variable-naming]
```

Not reported:

- the variables of the shell and of the environment that a function makes
  local to change its behaviour for a while: `local IFS=,`, `local LC_ALL=C`,
  `PATH`, `OPTIND`, `OPTARG`, `REPLY`, `TMOUT`, `TMPDIR`, `TZ`, `LANG`,
  `HOME`, `PS4`… and every `LC_*` and `BASH_*`;
- a local constant (`local -r MAX_TRIES=3`, `declare -r`) or a local
  exported to the commands the function runs (`local -x NO_COLOR=1`,
  `declare -x`) named like a constant
  ([`constant-naming`](constant-naming.md)'s pattern): either convention fits;
- globals: `declare -g`, `export`, `readonly`, and every variable outside
  functions, whose names [`constant-naming`](constant-naming.md) checks when
  they are constants.

Set your own convention with `pattern`:

```yaml
rules:
  variable-naming:
    pattern: '^[a-z][a-zA-Z0-9]*$'   # camelCase
```

**Fix it.** Rename the variable: `local host_name`.
