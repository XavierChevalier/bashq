[Documentation](../README.md) › [Rules](README.md) › `remote-dynamic-code`

# remote-dynamic-code

| Reports | Default |
| --- | --- |
| a string built at run time runs on another host or user: ssh host "$cmd" | on |

A string built at run time runs as code on another host, as another user,
or in a container: the shell over there parses the values again, so a
value with a space, a quote or a `;` changes the command. This is
[`dynamic-code`](dynamic-code.md) across a boundary.

```text
release.sh:14:3 warning ssh runs a string built at run time on the host, whose shell parses the values again: quote them with printf %q, or pass them to a script on the host [remote-dynamic-code]
```

Reported:

- `ssh host "…$x…"`: a remote command with an expansion. ssh's options and
  their values (`-p 2222`, `-i key`, `-o …`, `-l user`) are skipped to find
  the host; a variable host with a static command (`ssh "$host" uptime`) is
  fine;
- `su -c "…$x…"`, `su --command="…$x…"`;
- `docker`/`podman exec … sh -c "…$x…"`, `kubectl`/`oc exec … -- bash -c "…$x…"`,
  `xargs sh -c "…$x…"`;
- `find … -exec sh -c '…{}…'`, `xargs -I{} sh -c '…{}…'`: the file name is
  put inside the code, where a name like `a';rm -rf ~;'` runs.

Not reported: static code (`su app -c 'deploy --all'`), values passed as
arguments (`find … -exec sh -c 'gzip "$1"' _ {} \;`), and `sudo sh -c
"$x"`, which [`dynamic-code`](dynamic-code.md) already reports.

**Fix it.** Pass the values as arguments, never inside the code:
`sh -c 'cd "$1" && make' _ "$dir"`. Over ssh, where the command is always a
string, quote each value for the remote shell with `printf %q`:

```bash
ssh "$host" "cd $(printf %q "$dir") && make"
```

or put the code in a script on the host and pass it the values.
