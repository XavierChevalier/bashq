[Documentation](../README.md) › [Rules](README.md) › `disable-directive`

# disable-directive

| Reports | Default |
| --- | --- |
| a bashq-disable comment with no reason, an unknown rule, or nothing to turn off | always |

A [disable comment](../disable.md) is wrong: it has no reason after ` -- `,
names no rule, a rule that does not exist or one no comment can turn off
(`disable-directive`, `parse-error`, `baseline-stale`), or turns off nothing
(the code no longer breaks the rule). A wrong comment turns nothing off.

```text
deploy.sh:12 error bashq-disable-next-line has no reason: say why after " -- ", e.g. # bashq-disable-next-line magic-number -- <why> [disable-directive]
```

The rule always runs and cannot be turned off by a comment. `--no-ratchet`
skips the "turns off nothing" check for one run, as it does for
[`baseline-stale`](baseline-stale.md).
