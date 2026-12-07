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

The script, `project/run.sh`, sources the logging library,
`project/lib/log.sh`, then defines its own `log`:

```bash
#!/usr/bin/env bash
# Logging of the scripts.
log() {
  echo "[lib] $*" >&2
}
```

```bash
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

Before the second definition, the library's `log` runs and writes
`[lib] building` on standard error; after it, only the script's runs, even
for the "built" meant for the library's log: `[run] built` goes to standard
output. Bash gives no warning and exits with 0. bashq reports the second
definition:

```text
project/run.sh:12:1 warning log is already defined at project/lib/log.sh:3: this definition replaces it [duplicate-function]
```

## How to fix it

Keep one definition. If the script overrides a library function on
purpose, give the new one its own name.

### Compliant solution

```bash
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

Both functions now do their own job: `[run] compile test` on standard
output, `[lib] building` and `[lib] built` on standard error.

## What bashq reports

Two definitions run together when they are both at the top level of one
file, or in two files of which one sources the other (directly or not),
or that a third one sources. Sourcing is read from `source x` and `. x`,
matched on the literal end of the path (`"$(dirname "$0")/lib/log.sh"`
matches `lib/log.sh`; of several, the one beside the script). The finding
is on the definition that runs last: a sourced file's definitions come
where the `source` is, so a library sourced after the script's own `log`
replaces it, and the finding is in the library. Here `late/app.sh` prints
`[lib] deploying`, and the finding is on `late/lib/log.sh`, the same
library as above:

```bash
#!/usr/bin/env bash
log() { echo "[app] $*"; }
source "$(dirname "$0")/lib/log.sh"
log "deploying" 2>&1
```

Of two libraries that a script sources, the last one wins: `run.sh` prints
`chat`, and the finding is on `lib/chat.sh`.

```bash
# lib/mail.sh
notify() { echo "mail"; }
```

```bash
# lib/chat.sh
notify() { echo "chat"; }
```

```bash
#!/usr/bin/env bash
source lib/mail.sh
source lib/chat.sh
notify
```

## What is not reported

Two independent scripts that each define `usage` or `main`: they never run
together, and each prints its own usage.

```bash
#!/usr/bin/env bash
usage() { echo "usage: a.sh"; }
usage
```

```bash
#!/usr/bin/env bash
usage() { echo "usage: b.sh"; }
usage
```

Alternatives in the branches of an `if`
(`if mac; then f() { …; }; else f() { …; }; fi`): only one of them is
defined. This script prints `shasum` for `mac`, `sha256sum` otherwise.

```bash
#!/usr/bin/env bash
if [[ $1 == mac ]]; then
  checksum() { echo "shasum"; }
else
  checksum() { echo "sha256sum"; }
fi
checksum
```

Functions declared inside a function: they are only defined once that
function runs. This script prints `top`, then `inner`.

```bash
#!/usr/bin/env bash
helper() { echo "top"; }
setup() {
  helper() { echo "inner"; }
}
helper
setup
helper
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
