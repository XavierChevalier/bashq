[Documentation](../../docs/README.md) › [Rules](../README.md) › `duplicate-function`

# duplicate-function

| Reports | Default |
| --- | --- |
| a function is defined twice: the last one wins | on |

## Why is this an issue?

A function is defined twice where both definitions run together. Bash
says nothing: the definition it runs last silently replaces the other one,
and from there on every call runs it, even the calls written for the other.

### Noncompliant code example

The script sources the logging library, then defines its own `log`:

```bash file=project/lib/log.sh
#!/usr/bin/env bash
# Logging of the scripts.
log() {
  echo "[lib] $*" >&2
}
```

```bash file=project/run.sh
#!/usr/bin/env bash
# Runs the build and logs each step.
set -euo pipefail
source "$(dirname "$0")/lib/log.sh"

log "building"

# The steps of the build.
readonly STEPS="compile test"

# Prints a step on standard output.
log() {
  echo "[run] $*"
}

log "${STEPS}"
log "built"
```

Before the second definition, the library's `log` runs; after it, only the
script's, even for the "built" meant for the library's log on standard
error. Bash gives no warning and exits with 0:

```console
$ bashq check --rule duplicate-function project
project/run.sh:12:1 warning log is already defined at project/lib/log.sh:3: this definition replaces it [duplicate-function]

✗ 1 issue: duplicate-function 1 (2 files, 2 functions)
$ bash project/run.sh 2>/dev/null; echo "exit status: $?"
[run] compile test
[run] built
exit status: 0
$ bash project/run.sh >/dev/null
[lib] building
```

## How to fix it

Keep one definition. If the script overrides a library function on
purpose, give the new one its own name.

### Compliant solution

```bash file=project/run.sh
#!/usr/bin/env bash
# Runs the build and logs each step.
set -euo pipefail
source "$(dirname "$0")/lib/log.sh"

log "building"

# The steps of the build.
readonly STEPS="compile test"

# Prints a step on standard output.
log_step() {
  echo "[run] $*"
}

log_step "${STEPS}"
log "built"
```

Both functions now do their own job:

```console
$ bashq check --rule duplicate-function project
✓ No issues (2 files, 2 functions)
$ bash project/run.sh 2>/dev/null
[run] compile test
$ bash project/run.sh >/dev/null
[lib] building
[lib] built
```

## What bashq reports

Two definitions run together when they are both at the top level of one
file, or in two files of which one sources the other (directly or not),
or that a third one sources. Sourcing is read from `source x` and `. x`,
matched on the literal end of the path (`"$(dirname "$0")/lib/log.sh"`
matches `lib/log.sh`; of several, the one beside the script). The finding
is on the definition bash runs last: a sourced file's definitions come
where the `source` is, so a library sourced after the script's own `log`
replaces it, and the finding is in the library.

```bash file=late/lib/log.sh
#!/usr/bin/env bash
# Logging of the scripts.
log() {
  echo "[lib] $*" >&2
}
```

```bash file=late/app.sh
#!/usr/bin/env bash
log() { echo "[app] $*"; }
source "$(dirname "$0")/lib/log.sh"
log "deploying" 2>&1
```

```console
$ bashq check --rule duplicate-function late
late/lib/log.sh:3:1 warning log is already defined at late/app.sh:2: this definition replaces it [duplicate-function]

✗ 1 issue: duplicate-function 1 (2 files, 2 functions)
$ bash late/app.sh
[lib] deploying
```

Of two libraries that a script sources, the last one wins:

```bash file=both/lib/mail.sh
notify() { echo "mail"; }
```

```bash file=both/lib/chat.sh
notify() { echo "chat"; }
```

```bash file=both/run.sh
#!/usr/bin/env bash
source lib/mail.sh
source lib/chat.sh
notify
```

```console
$ bashq check --rule duplicate-function both
both/lib/chat.sh:1:1 warning notify is already defined at both/lib/mail.sh:1: this definition replaces it [duplicate-function]

✗ 1 issue: duplicate-function 1 (3 files, 2 functions)
$ (cd both && bash run.sh)
chat
```

## What is not reported

Two independent scripts that each define `usage` or `main`: they never run
together.

```bash file=apart/a.sh
#!/usr/bin/env bash
usage() { echo "usage: a.sh"; }
usage
```

```bash file=apart/b.sh
#!/usr/bin/env bash
usage() { echo "usage: b.sh"; }
usage
```

```console
$ bashq check --rule duplicate-function apart
✓ No issues (2 files, 2 functions)
$ bash apart/a.sh; bash apart/b.sh
usage: a.sh
usage: b.sh
```

Alternatives in the branches of an `if`
(`if mac; then f() { …; }; else f() { …; }; fi`): only one of them is
defined.

```bash file=alt.sh
#!/usr/bin/env bash
if [[ $1 == mac ]]; then
  checksum() { echo "shasum"; }
else
  checksum() { echo "sha256sum"; }
fi
checksum
```

```console
$ bashq check --rule duplicate-function alt.sh
✓ No issues (1 file, 2 functions)
$ bash alt.sh mac; bash alt.sh linux
shasum
sha256sum
```

Functions declared inside a function: they are only defined once that
function runs.

```bash file=nested.sh
#!/usr/bin/env bash
helper() { echo "top"; }
setup() {
  helper() { echo "inner"; }
}
helper
setup
helper
```

```console
$ bashq check --rule duplicate-function nested.sh
✓ No issues (1 file, 3 functions)
$ bash nested.sh
top
inner
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
