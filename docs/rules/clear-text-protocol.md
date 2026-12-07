[Documentation](../README.md) › [Rules](README.md) › `clear-text-protocol`

# clear-text-protocol

| Reports | Default |
| --- | --- |
| a download or clone over http, ftp or telnet | on |

A download, a clone or a package installation goes over `http://` or
`ftp://`, or a tool that only speaks clear text runs. Anyone on the network
can read what goes through, passwords included, and change what comes
back.

```text
fetch.sh:4:6 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https [clear-text-protocol]
```

Reported:

- an `http://` or `ftp://` URL given to `curl`, `wget`, `aria2c`, `axel`,
  `git` (`clone`, `remote add`, `fetch`…), `svn`, `hg`, `pip`, `npm`,
  `yarn`, `pnpm`, `gem` or `bundle`, as an argument or as the value of an
  option (`--index-url=http://…`, `--registry http://…`), even when the host
  is a variable (`"http://${host}:8080/health"`);
- the clear-text tools `telnet`, `ftp`, `tftp`, `rsh`, `rlogin` and `rcp`.

Not reported: this machine (`localhost`, `127.*`, `[::1]`, `*.localhost`),
where nothing crosses a network; URLs in text: `echo`, comments, heredocs.

**Fix it.** Use `https://` (or `sftp`, `scp`, `ssh` instead of `ftp`,
`rcp`, `telnet`). For a server that only has http, download over https from
elsewhere, or check a signature or a checksum published over https.
