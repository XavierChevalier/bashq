[Documentation](../README.md) › [Rules](README.md) › `duplicated-string`

# duplicated-string

| Reports | Default |
| --- | --- |
| the same string written several times: make it a constant | on, max 2, note |

The same string is written more times than the max (default 2) in a file:
a path, a host, a message. Changing it means finding every copy.

```text
release.sh:58:21 note "/srv/app/current" is written 3 times (first on line 12): make it a constant (max 2) [duplicated-string]
```

A string counts when it has no expansion and is at least 10 characters
long, as the argument of a command, an assigned value, or the target of a
redirection. Not counted: the command name itself (`journalctl_tail`),
options (`--no-pager`), URLs (see [`hardcoded-uri`](hardcoded-uri.md)), and
heredoc bodies. Each occurrence after the max is reported, with the line of
the first one, so a baseline row tolerates a number of extra copies per
function.

**Fix it.** `readonly CURRENT=/srv/app/current`, then `"${CURRENT}"`.
