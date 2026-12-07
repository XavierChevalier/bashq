[Documentation](../README.md) › [Rules](README.md) › `hardcoded-uri`

# hardcoded-uri

| Reports | Default |
| --- | --- |
| the same URL written twice in a file: make it a constant | on, note |

The same URL is written several times in a file. When it changes, every
copy has to be found, and a copy that is missed keeps the old one. The
severity is `note`.

```text
release.sh:18:6 note https://api.example.com/v1 is written again (first on line 4): make it a constant [hardcoded-uri]
```

Each repetition after the first is reported, on another line than the first.
The literal start of a word counts, up to its first expansion, so a base URL
followed by different expansions is reported too
(`"https://x.io/dl/$v/app.tgz"` and `"https://x.io/dl/${w}.sig"`); two
literal URLs that differ in their path (`https://x.io/dl/app.tgz` and
`https://x.io/dl/app.sig`) are two URLs. A scheme
alone (`"http://$host/"`) is no URL. Heredoc bodies, which are text, and
comments are not read.

**Fix it.** `readonly API=https://api.example.com/v1` at the top, then
`curl "${API}/users"`.
