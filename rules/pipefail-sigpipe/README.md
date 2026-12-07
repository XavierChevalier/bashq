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

A short output written in pieces fails when a piece comes after the reader
stopped:

```console
$ bash -o pipefail -c '{ echo fix; sleep 0.2; echo more; } | grep -q fix; echo "status: $?"'
status: 141
```

## How to fix it

Let the reader read to the end, with the forms of the table below, or test
a variable. When the output is small for sure (one package, one process),
say so with a [disable comment](../../docs/disable.md) and its reason.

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

```bash file=password.sh
#!/usr/bin/env bash
set -euo pipefail
password=$({ tr -dc 'A-Za-z0-9' </dev/urandom || true; } | head -c 32)
echo "${#password} characters"
```

```console
$ bash -o pipefail -c 'yes | head -n 1'; echo "status: $?"
y
status: 141
$ timeout 0.5 bash -c 'yes | sed -n 1p'; echo "status: $?"
status: 124
$ bashq check --rule pipefail-sigpipe password.sh
✓ No issues (1 file, 0 functions)
$ bash password.sh; echo "exit status: $?"
32 characters
exit status: 0
```

Read to the end, `yes` would never end: `timeout` stops it, with status
124.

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

Each row of the table, run: `pipe` writes a `pipefail` script that tests
`seq 100000 | reader` in an `if`, and prints the status of the pipeline,
then what bashq says of the script. The reader writes into a pipe, as in
the script: GNU `grep` reads its whole input when it writes to
`/dev/null`.

```bash file=stop-early.txt
grep -q 1
grep --quiet 1
grep --silent 1
grep -qE 1
grep 1 -q
grep -m 2 1
grep --max-count 2 1
head -n 1
head -1
head
head -n 3
head -c 5
sed 5q
sed -n '1p;q'
sed '/^5$/q'
awk 'NR == 1 { print; exit }'
awk 'BEGIN { exit }'
```

```bash file=to-the-end.txt
grep 1 >/dev/null
grep -c 1
grep -E 1 >/dev/null
grep 1 | sed -n 1,2p
sed -n 1p
sed -n 1,10p
awk 'NR <= 3'
{ head -c 5; cat >/dev/null; }
sed -n 1,5p
sed -n '1,/^5$/p'
awk 'NR == 1'
awk '/1/ && !n++'
grep 1
wc -l
sort
tail -n 1
cut -c 1
sed -n '$p'
sed '$q'
awk 'END { exit }'
head -n -5
awk '{ exit 1 }'
sed q1
cmp -s - /dev/null
```

```console
$ pipe() {
>   printf '%s\n' '#!/usr/bin/env bash' 'set -o pipefail' \
>     "if seq 100000 | $1; then echo passed; fi" >pipe.sh
>   local verdict=silent
>   bashq check --rule pipefail-sigpipe pipe.sh >/dev/null || verdict=reported
>   local out status
>   out=$(bash -o pipefail -c "seq 100000 | $1" 2>/dev/null); status=$?
>   printf '%-3s %-9s %s\n' "$status" "$verdict" "$1"
> }
$ while IFS= read -r reader; do pipe "$reader"; done <stop-early.txt
141 reported  grep -q 1
141 reported  grep --quiet 1
141 reported  grep --silent 1
141 reported  grep -qE 1
141 reported  grep 1 -q
141 reported  grep -m 2 1
141 reported  grep --max-count 2 1
141 reported  head -n 1
141 reported  head -1
141 reported  head
141 reported  head -n 3
141 reported  head -c 5
141 reported  sed 5q
141 reported  sed -n '1p;q'
141 reported  sed '/^5$/q'
141 reported  awk 'NR == 1 { print; exit }'
141 reported  awk 'BEGIN { exit }'
$ while IFS= read -r reader; do pipe "$reader"; done <to-the-end.txt
0   silent    grep 1 >/dev/null
0   silent    grep -c 1
0   silent    grep -E 1 >/dev/null
0   silent    grep 1 | sed -n 1,2p
0   silent    sed -n 1p
0   silent    sed -n 1,10p
0   silent    awk 'NR <= 3'
0   silent    { head -c 5; cat >/dev/null; }
0   silent    sed -n 1,5p
0   silent    sed -n '1,/^5$/p'
0   silent    awk 'NR == 1'
0   silent    awk '/1/ && !n++'
0   silent    grep 1
0   silent    wc -l
0   silent    sort
0   silent    tail -n 1
0   silent    cut -c 1
0   silent    sed -n '$p'
0   silent    sed '$q'
0   silent    awk 'END { exit }'
0   silent    head -n -5
1   silent    awk '{ exit 1 }'
1   silent    sed q1
1   silent    cmp -s - /dev/null
```

The readers that fail when they stop end the pipeline with their own
status, 1: `pipefail` keeps the rightmost failure. `head -n -5` reads to
the end with GNU and uutils `head`; BSD `head` refuses it.

`read` with `lastpipe` stops after one line too:

```console
$ bash -c 'set -o pipefail; shopt -s lastpipe; seq 100000 | read -r line; echo "$? $line"'
141 1
$ bash -c 'set -o pipefail; line=$(seq 100000 | sed -n 1p); echo "$? $line"'
0 1
```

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

```bash file=writers.txt
echo usr | grep -q usr
printf '%s\n' a b | head -n 1
uname | grep -q .
seq 100000 | tail -n 20 | grep -q 9
echo "$PATH" | tr ':' '\n' | grep -qx /usr/bin
seq 100000 >/dev/null | head -n 1
{ yes || true; } | head -n 1
```

```console
$ while IFS= read -r pipeline; do
>   printf '%s\n' '#!/usr/bin/env bash' 'set -o pipefail' "if $pipeline; then :; fi" >writer.sh
>   bashq check --rule pipefail-sigpipe writer.sh >/dev/null && verdict=silent || verdict=reported
>   out=$(bash -o pipefail -c "$pipeline" 2>/dev/null); status=$?
>   printf '%-3s %-9s %s\n' "$status" "$verdict" "$pipeline"
> done <writers.txt
0   silent    echo usr | grep -q usr
0   silent    printf '%s\n' a b | head -n 1
0   silent    uname | grep -q .
0   silent    seq 100000 | tail -n 20 | grep -q 9
0   silent    echo "$PATH" | tr ':' '\n' | grep -qx /usr/bin
0   silent    seq 100000 >/dev/null | head -n 1
0   silent    { yes || true; } | head -n 1
```

A variable larger than the pipe fails like a command; a here-string passes:

```console
$ bash -o pipefail -c 'big=$(seq 100000); echo "$big" | grep -q 1'; echo "status: $?"
status: 141
$ bash -o pipefail -c 'big=$(seq 100000); grep -q 1 <<<"$big"'; echo "status: $?"
status: 0
```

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

```bash file=last.sh
#!/usr/bin/env bash
set -o pipefail
seq 100000 | head -n 1
```

```console
$ bashq check --rule pipefail-sigpipe last.sh
last.sh:3:14 warning head stops reading after its first lines: seq gets SIGPIPE when its output is long, and pipefail fails the pipeline; use sed -n 1p, which reads to the end [pipefail-sigpipe]

✗ 1 issue: pipefail-sigpipe 1 (1 file, 0 functions)
$ bash last.sh; echo "exit status: $?"
1
exit status: 141
```

The statuses nobody reads do not stop a `set -e` script, and a statement
does not stop a script without `set -e`:

```bash file=ignored.sh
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

```bash file=no-e.sh
#!/usr/bin/env bash
set -o pipefail
seq 100000 | head -n 1 >/dev/null
echo "end"
```

```console
$ bashq check --rule pipefail-sigpipe ignored.sh no-e.sh
✓ No issues (2 files, 1 function)
$ bash ignored.sh; echo "exit status: $?"
local: 1
argument: 1
not last: 1
last
end
exit status: 0
$ bash no-e.sh; echo "exit status: $?"
end
exit status: 0
```

`pipefail` is on when the shebang or a `set` at the top level of the file
turns it on, as for [`strict-mode`](../strict-mode/README.md); a `set +o pipefail`
above the pipeline, in its function or at the top level, turns it off
again. A library that sets nothing is not checked.

```bash file=off.sh
#!/usr/bin/env bash
set -eo pipefail
set +o pipefail
if seq 100000 | grep -q 1; then echo "found"; fi
```

```console
$ bashq check --rule pipefail-sigpipe off.sh
✓ No issues (1 file, 0 functions)
$ bash off.sh; echo "exit status: $?"
found
exit status: 0
```
