[Documentation](../README.md) › [Rules](README.md) › `string-as-array`

# string-as-array

| Reports | Default |
| --- | --- |
| a list of words in a string, split unquoted: use an array | on |

A list of words is kept in a string and split by an unquoted expansion.
The split also applies globbing, and an argument holding a space or a
quote cannot be written in the list at all.
[BashFAQ/050](https://mywiki.wooledge.org/BashFAQ/050) explains it at
length.

```text
sync.sh:31:7 warning $opts splits a string of options into words: make it an array, opts=(…), and pass "${opts[@]}" [string-as-array]
```

Reported when a variable is assigned a string of at least two words with
an option among them (`opts="-a -v --delete"`, `cmd="ls -l"`), and later
expanded unquoted, alone, as an argument (`rsync $opts src dst`) or as the
command (`$cmd /srv`). A quoted expansion, an expansion with an operator
(`${opts:-}`), and a value built from other variables are not reported.

**Fix it.**

```bash
opts=(-a -v --delete)
rsync "${opts[@]}" src dst
```
