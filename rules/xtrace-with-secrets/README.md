[Documentation](../../docs/README.md) › [Rules](../README.md) › `xtrace-with-secrets`

# xtrace-with-secrets

| Reports | Default |
| --- | --- |
| set -x prints the secrets the script handles | on |

## Why is this an issue?

`set -x` prints every command on standard error before it runs, its
expansions done: a secret in a command, or assigned to a variable, is
printed, and lands in the CI log.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
set -x
npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
npm publish
```

bashq reports the `set -x`. Bash prints the first `npm` command on
standard error with its value expanded:
`+ npm config set //registry.npmjs.org/:_authToken npm_example4b1e9f`.
An assignment is printed too: `NPM_TOKEN="$(cat token)"` traces
`+ NPM_TOKEN=npm_example4b1e9f`.

```text
publish.sh:3:1 warning set -x prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]
```

## How to fix it

Trace only what needs it, and turn tracing off around the secrets with
`set +x` (or `set +o xtrace`).

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
set -x
set +x
npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
set -x
npm publish
```

The trace shows `+ set +x` and `+ npm publish`, and not the token.

## What bashq reports

The file is read in source order. `set -x`, `set -o xtrace` (also grouped:
`set -eux`) and `-x` in the shebang turn tracing on; `set +x` and
`set +o xtrace` turn it off. A `set -x` is reported, once, when a secret
variable (named like one, see [`hardcoded-secret`](../hardcoded-secret/README.md)) is
read or assigned while it is on.

```bash
# xtrace.sh
set -o xtrace
npm publish --token "${NPM_TOKEN}"
```

```bash
# eux.sh
set -eux
NPM_TOKEN="$(cat token)"
```

`shebang.sh`:

```bash
#!/bin/bash -x
npm publish --token "${NPM_TOKEN}"
```

```bash
# again.sh: the second set -x is reported
set -x
set +x
set -x
npm publish --token "${NPM_TOKEN}"
```

All of them trace the token. `-x` in the shebang counts when the script
runs as a program, `./shebang.sh`: `bash shebang.sh` reads the shebang as a
comment, and traces nothing. Its finding has a line and no column:

```text
shebang.sh:1 warning the -x of the shebang prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]
```

## What is not reported

A secret used between `set +x` (or `set +o xtrace`) and the next `set -x`:

```bash
set -x
set +o xtrace
npm publish --token "${NPM_TOKEN}"
```

Bash traces `+ set +o xtrace`, then nothing.

Source order is an approximation: a function defined before `set -x` but
called after it is traced too, and is not reported.

```bash
#!/usr/bin/env bash
login() {
  npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
}
set -x
login
```

Running it traces `+ login`, then the `npm config set` line with the
token.

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin):
  `-x` prints each command after it is expanded and before it runs.
