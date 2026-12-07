[Documentation](../README.md) › [Rules](README.md) › `boolean-literal`

# boolean-literal

| Reports | Default |
| --- | --- |
| a condition tests the words true or false | on |

The two traps of `true` and `false` in bash:

- the word alone in a test, `[[ false ]]`, `[ false ]`, `test false`: a
  non-empty string, so always true;
- a variable that only ever holds `true` or `false` in the file, run as a
  condition, `if $verbose`: its value runs as a command. Whatever it holds
  one day, a path or a typo, runs.

```text
backup.sh:12:4 warning $verbose runs its value as a command: test it with [[ $verbose == true ]] [boolean-literal]
```

`[[ $flag == true ]]` is the safe idiom and is not reported. Neither are the
commands `true` and `false` themselves (`if true`, see
[`constant-condition`](constant-condition.md)).

**Fix it.** Compare the variable: `if [[ $verbose == true ]]; then`.
