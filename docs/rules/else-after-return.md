[Documentation](../README.md) › [Rules](README.md) › `else-after-return`

# else-after-return

| Reports | Default |
| --- | --- |
| an else after a branch that returns or exits | on, note |

Every branch of an `if` (and its `elif`s) ends with `return`, `exit`,
`break` or `continue`, and an `else` follows. The `else` is useless: its
body can follow the `fi`, one level less nested. Severity `note`.

```text
sync.sh:9:3 note else after a branch that leaves: move its body after the fi [else-after-return]
```

A branch that ends with a `{ …; return 1; }` group counts as leaving. If
any branch does not leave, nothing is reported.

**Fix it.**

```bash
# Before
if [[ -z $host ]]; then
  return 1
else
  ssh "$host" true
fi

# After
[[ -n $host ]] || return 1
ssh "$host" true
```
