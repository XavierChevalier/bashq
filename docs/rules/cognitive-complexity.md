[Documentation](../README.md) › [Rules](README.md) › `cognitive-complexity`

# cognitive-complexity

| Reports | Default |
| --- | --- |
| a function is hard to understand: too many branches, nested too deep | on, max 15 |

A function's [cognitive complexity](../metrics.md#cognitive-complexity) is over
the max. The default, 15, is SonarQube's usual threshold.

The code outside functions is held to the same max, as `(top level)`: a
script with no function at all is not exempt. Its finding is on the line of
its first `if`, loop or operator that costs something.

```text
deploy.sh:15 warning deploy::main has a cognitive complexity of 19 (max 15) [cognitive-complexity]
```

**Fix it.** Run `bashq explain <file>:<function>` and look for the biggest
increments. They are the deepest structures:

- return early instead of nesting: `[[ -f $f ]] || continue` rather than
  `if [[ -f $f ]]; then …; fi` around the whole loop body;
- move a nested loop or a `case` branch into a function of its own;
- replace an `if`/`elif` ladder on one value with a `case`, which costs 1
  in total.
