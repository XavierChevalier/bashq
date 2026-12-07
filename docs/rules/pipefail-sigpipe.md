[Documentation](../README.md) › [Rules](README.md) › `pipefail-sigpipe`

# pipefail-sigpipe

| Reports | Default |
| --- | --- |
| under pipefail, grep -q or head stops reading and fails the pipeline | on |

## Why is this an issue?

In a script with `pipefail`, a stage of a pipeline stops reading before
the end of its input: `grep -q` at its first match, `head -n 1` after its
first line. When the command that writes into it still writes after that,
the writer is killed by SIGPIPE, status 141, and `pipefail` makes that the
status of the pipeline. It is certain when the output is more than the pipe
holds (64 KiB on Linux). A short output written at once fits in the pipe
and passes, so the tests pass and production fails; a short one written in
pieces fails at times.

### Noncompliant code example

The history holds the fix on its first line, then many more lines:

```bash file=release.sh
#!/usr/bin/env bash
set -euo pipefail
history() { echo "fix: the crash on start"; seq 1 100000; }
if history | grep -q fix; then
  echo "releasing the fix"
else
  echo "no fix to release"
fi
first=$(history | head -n 1)
echo "first: $first"
```

```console
$ bashq check --rule pipefail-sigpipe release.sh
release.sh:4:14 warning grep -q stops reading at the first match: history gets SIGPIPE when its output is long, and pipefail fails the pipeline; use grep … >/dev/null, or match on a variable [pipefail-sigpipe]
release.sh:9:19 warning head stops reading after its first lines: history gets SIGPIPE when its output is long, and pipefail fails the pipeline; use sed -n 1p, which reads to the end [pipefail-sigpipe]

✗ 2 issues: pipefail-sigpipe 2 (1 file, 1 function)
$ bash release.sh; echo "exit status: $?"
no fix to release
exit status: 141
$ bash -o pipefail -c 'seq 1 100000 | head -n 1; echo "status: $?"'
1
status: 141
```

The `if` takes the wrong branch although the fix is there, and the
assignment stops the `set -e` script with 141, without a message. With a
short history the same script passes, which is why tests miss it:

```console
$ bash -o pipefail -c 'echo "fix: the crash" | grep -q fix; echo "status: $?"'
status: 0
```

## How to fix it

Let the reader read to the end, with the forms of the table below, or test
a variable. When the output is small for sure (one package, one process),
say so with a [disable comment](../disable.md) and its reason.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
set -euo pipefail
history() { echo "fix: the crash on start"; seq 1 100000; }
if history | grep fix >/dev/null; then
  echo "releasing the fix"
else
  echo "no fix to release"
fi
first=$(history | sed -n 1p)
echo "first: $first"
```

```console
$ bashq check --rule pipefail-sigpipe release.sh
✓ No issues (1 file, 1 function)
$ bash release.sh; echo "exit status: $?"
releasing the fix
first: fix: the crash on start
exit status: 0
```

A writer that never ends (`yes`, `tail -f`, `journalctl -f`,
`kubectl logs -f`, a command that reads `/dev/urandom` or `/dev/zero`)
only stops by SIGPIPE, and reading to the end would hang: the message
then asks to ignore its status on purpose.

```bash
password=$({ tr -dc 'A-Za-z0-9' </dev/urandom || true; } | head -c 32)
```

```console
$ bash -o pipefail -c 'password=$({ tr -dc "A-Za-z0-9" </dev/urandom || true; } | head -c 32); echo "${#password} characters, status: $?"'
32 characters, status: 0
```

## What bashq reports

The finding is on the reader. These readers stop early:

| Reader | Stops | Reads to the end instead |
| --- | --- | --- |
| `grep -q`, `--quiet`, `--silent`, also combined (`-qE`) or after the pattern | at the first match | `grep … >/dev/null` (GNU grep then reads the rest), `grep -c`, or a test of a variable |
| `grep -m N`, `--max-count` | after N matches | `grep … \| sed -n 1,Np` |
| `head`, with any count of lines (`-n 1`, `-1`, none) | after its lines | `sed -n 1p`, `sed -n 1,Np`, `awk 'NR <= N'` |
| `head -c N` | after N bytes | `{ head -c N; cat >/dev/null; }` |
| `sed` with a `q` or `Q` command: `sed 5q`, `sed -n '1p;q'`, `sed '/^$/q'` | at the `q` | the same script without `q`: `sed -n 1p`, `sed -n '1,/^$/p'` |
| `awk` with `exit` in a rule or in `BEGIN`: `awk 'NR == 1 { print; exit }'` | at the `exit` | a condition: `awk 'NR == 1'`, `awk '/re/ && !n++'` |
| `read` (`cmd \| read -r line`, with `lastpipe`) | after one line | `line=$(cmd \| sed -n 1p)` |

Not reported, because they read to the end: `grep` without `-q` or `-m`,
`grep -c`, `wc`, `sort`, `tail`, `cut`, `sed` without `q` or with `$q`,
`awk` whose only `exit` is in `END` or in a function, `head -n -5` (all
but the last lines), `read -d` and `read -u`. Nor are readers that fail
when they stop, `awk '… { exit 1 }'`, `sed q1` and `cmp -s`: `pipefail`
keeps the rightmost failure, theirs. A reader that takes a file
(`grep -q x file`, `head < file`) does not read the pipe at all: that is
another mistake, not this one. A `while read` loop with a `break` stops
early too, but bashq does not follow loops.

### The writer

 bashq cannot know how much a command writes, so any
command, function, loop or block just before the reader counts as able to
write a lot, except those that write little:

- `echo` and `printf`, which write once; a variable larger than the pipe
  fails too, `grep -q x <<<"$var"` reads it without a pipe;
- commands that print a line or two: `uname`, `id`, `whoami`, `hostname`,
  `date`, `pwd`, `basename`, `dirname`, `readlink`, `type`, `which`,
  `command -v`, `wc`, `sha256sum` and the other sums, `file`, `stat`,
  `git rev-parse`, `git describe`, `git config`, `git remote`, any
  `--version`, `-version` or `--help`, `docker version`; `cat` of a small
  system file: `/etc/os-release`, `/proc/version`, `/sys/…`;
- readers that bound what they write: `head`, `tail` without `-f` or
  `+N`, `grep -q`, `-c`, `-l` or `-m`. Only the stage just before the
  reader counts: in `git log | tail -n 20 | grep -q fix`, `tail` reads all
  of `git log` and writes 20 lines, which fit in the pipe;
- a filter (`tr`, `cut`, `sort`, `uniq`, `sed`, `awk`, `grep`, `tee`…)
  that reads one of the above, a here-string or a heredoc:
  `echo "$PATH" | tr ':' '\n' | grep -qx /usr/bin`;
- a writer whose output goes elsewhere (`make >build.log | …`), and a
  writer that ignores its status on purpose: `{ yes || true; } | head`.

### Where the status counts

 The pipeline is reported only where its
failure changes what the script does: in the condition of an `if`,
`while` or `until`; before `&&`, or before `||` unless it is `|| true`,
`|| :` or a test of status 141; as a statement of a `set -e` script, or
in an assignment from `$( … )` (`x=$( … )`, `a=($( … ))`) in one; as the
last command of a function or of the script, whose status it becomes.
Not reported: `local`, `export`, `declare` or `readonly x=$( … )`, which
return their own status; a `$( … )` in an argument
(`echo "$(… | head -n 1)"`, `[[ -n $( … ) ]]`) or a `<( … )`; a pipeline
that is not the last command of its `$( … )`; a statement in a script
without `set -e`; a pipeline in the background.

`pipefail` is on when the shebang or a `set` at the top level of the file
turns it on, as for [`strict-mode`](strict-mode.md); a `set +o pipefail`
above the pipeline, in its function or at the top level, turns it off
again. A library that sets nothing is not checked.
