[Documentation](../README.md) › [Rules](README.md) › `baseline-stale`

# baseline-stale

| Reports | Default |
| --- | --- |
| a baseline row tolerates more than the code needs: lower it | always, with a baseline |

A [baseline](../baseline.md) row tolerates more than the code needs. A function
got simpler, or a finding is gone. Run `bashq baseline` to rewrite the
baseline, and commit it with the improvement. This keeps the baseline
shrinking: debt paid off cannot come back unnoticed.

`--no-ratchet` turns this rule off for one run. A disable comment cannot
turn it off.
