[Documentation](../README.md) › [Rules](README.md) › `cyclomatic-complexity`

# cyclomatic-complexity

| Reports | Default |
| --- | --- |
| a function has too many paths to test | off, max 20 |

A function's [cyclomatic complexity](../metrics.md#cyclomatic-complexity) is
over the max, the code outside functions included. Off by default:
cognitive complexity says more about readability. Turn it on when you want a bound on the test cases a function
needs:

```yaml
rules:
  cyclomatic-complexity: {enabled: true, max: 10}
```
