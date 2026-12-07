[Documentation](../README.md) › [Rules](README.md) › `magic-number`

# magic-number

| Reports | Default |
| --- | --- |
| a number with no name | on, note |

A number in a computation or a numeric comparison has no name:
`(( tries > 5 ))`, `[[ $n -ge 30 ]]`, `$(( secs / 60 ))`. A name says
what it is, and changing it happens in one place.

```text
retry.sh:9:16 note 5 is a magic number: name it with a readonly constant [magic-number]
```

Read in `(( … ))`, `$(( … ))`, `let` (its quoted expressions too:
`let 'n = x * 8'`), `for (( … ))`, and the operands of
`-eq`, `-ne`, `-lt`, `-le`, `-gt`, `-ge` in `[[ … ]]`, `[ … ]` and `test`.
Not reported:

- 0, 1, 2 and -1;
- a number assigned to a variable, which names it: `(( max = 5 ))`,
  `let limit=40`;
- a number compared with `$#` (the count of arguments) or `$?` (a status,
  compared with 126, 127, 128…);
- array indexes, exit statuses and the arguments of commands (`sleep 5`,
  `head -n 20`), which are not computations.

**Fix it.** `readonly MAX_TRIES=5`, then `(( tries > MAX_TRIES ))`.
