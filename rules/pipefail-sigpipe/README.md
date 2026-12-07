[Documentation](../../docs/README.md) › [Rules](../README.md) › `pipefail-sigpipe`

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

```bash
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

The `if` takes the wrong branch, `no fix to release`, although the fix is
there, and the assignment stops the `set -e` script with 141, without a
message: `seq 1 100000 | head -n 1` alone ends with 141 under `pipefail`.
With a short history the same script passes, which is why tests miss it:
`echo "fix: the crash" | grep -q fix` succeeds.

A short output written in pieces fails when a piece comes after the reader
stopped: `{ echo fix; sleep 0.2; echo more; } | grep -q fix` ends with 141.

## How to fix it

Let the reader read to the end, with the forms of the table below, or test
a variable. When the output is small for sure (one package, one process),
say so with a [disable comment](../../docs/disable.md) and its reason.

### Compliant solution

```bash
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

It releases the fix, prints `first: fix: the crash on start`, and
succeeds.

A writer that never ends (`yes`, `tail -f`, `journalctl -f`,
`kubectl logs -f`, a command that reads `/dev/urandom` or `/dev/zero`)
only stops by SIGPIPE, and reading to the end would hang: the message
then asks to ignore its status on purpose. `yes | head -n 1` ends with
141; read to the end, `yes | sed -n 1p` would never end. This script
ignores the status of its writer, and prints `32 characters`:

```bash
#!/usr/bin/env bash
set -euo pipefail
password=$({ tr -dc 'A-Za-z0-9' </dev/urandom || true; } | head -c 32)
echo "${#password} characters"
```

## What bashq reports

The finding is on the reader:

```text
release.sh:4:14 warning grep -q stops reading at the first match: history gets SIGPIPE when its output is long, and pipefail fails the pipeline; use grep … >/dev/null, or match on a variable [pipefail-sigpipe]
```

These readers stop early:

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

After `seq 100000`, each reader of the first column ends the pipeline
with 141, and each form of the last column with 0. The readers that read
to the end listed above end it with 0 too, except those that fail when
they stop: they end it with their own status, 1, as `pipefail` keeps the
rightmost failure. `head -n -5` reads to the end with GNU and uutils
`head`; BSD `head` refuses it.

`read` with `lastpipe` stops after one line too:
`seq 100000 | read -r line` ends with 141, while
`line=$(seq 100000 | sed -n 1p)` ends with 0, and both read `1`.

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

Each of these pipelines passes, and is not reported:
`echo usr | grep -q usr`, `printf '%s\n' a b | head -n 1`,
`uname | grep -q .`, `seq 100000 | tail -n 20 | grep -q 9`,
`echo "$PATH" | tr ':' '\n' | grep -qx /usr/bin`,
`seq 100000 >/dev/null | head -n 1`, `{ yes || true; } | head -n 1`.

A variable larger than the pipe fails like a command:
`big=$(seq 100000); echo "$big" | grep -q 1` ends with 141, while
`grep -q 1 <<<"$big"` passes.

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

As the last command of this script, the pipeline gives the script its
status, 141, after it prints `1`:

```bash
#!/usr/bin/env bash
set -o pipefail
seq 100000 | head -n 1
```

The statuses nobody reads do not stop a `set -e` script, and a statement
does not stop a script without `set -e`. `ignored.sh` runs to its
`end`, and succeeds:

```bash
#!/usr/bin/env bash
set -euo pipefail
seq 100000 | grep -q 1 || true
f() { local first=$(seq 100000 | head -n 1); echo "local: ${first}"; }
f
echo "argument: $(seq 100000 | head -n 1)"
x=$(seq 100000 | head -n 1; echo last)
echo "not last: ${x}"
seq 100000 | head -n 1 >/dev/null &
wait
echo "end"
```

`no-e.sh` goes on after the failed pipeline, to its `end`:

```bash
#!/usr/bin/env bash
set -o pipefail
seq 100000 | head -n 1 >/dev/null
echo "end"
```

`pipefail` is on when the shebang or a `set` at the top level of the file
turns it on, as for [`strict-mode`](../strict-mode/README.md); a `set +o pipefail`
above the pipeline, in its function or at the top level, turns it off
again. A library that sets nothing is not checked. This script, with
`pipefail` off again, prints `found` and succeeds:

```bash
#!/usr/bin/env bash
set -eo pipefail
set +o pipefail
if seq 100000 | grep -q 1; then echo "found"; fi
```
