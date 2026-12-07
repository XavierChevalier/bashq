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

<!--
npm is a stand-in that does nothing: the page shows what bash prints.

```bash run
mkdir bin && printf '#!/bin/sh\n' >bin/npm && chmod +x bin/npm
export PATH="${PWD}/bin:${PATH}" NPM_TOKEN="npm_example4b1e9f"
```
-->

```bash file=publish.sh
#!/usr/bin/env bash
set -euo pipefail
set -x
npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
npm publish
```

bashq reports the `set -x`, and bash shows why: the token is printed, its
value expanded, on standard error.

```console
$ bashq check --rule xtrace-with-secrets publish.sh
publish.sh:3:1 warning set -x prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]

✗ 1 issue: xtrace-with-secrets 1 (1 file, 0 functions)
$ bash publish.sh 2>&1 >/dev/null
+ npm config set //registry.npmjs.org/:_authToken npm_example4b1e9f
+ npm publish
```

An assignment is printed too:

```console
$ echo "npm_example4b1e9f" >token
$ bash -c 'set -x; NPM_TOKEN="$(cat token)"'
++ cat token
+ NPM_TOKEN=npm_example4b1e9f
```

## How to fix it

Trace only what needs it, and turn tracing off around the secrets with
`set +x` (or `set +o xtrace`).

### Compliant solution

```bash file=publish.sh
#!/usr/bin/env bash
set -euo pipefail
set -x
set +x
npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
set -x
npm publish
```

```console
$ bashq check --rule xtrace-with-secrets publish.sh
✓ No issues (1 file, 0 functions)
$ bash publish.sh 2>&1 >/dev/null
+ set +x
+ npm publish
```

## What bashq reports

The file is read in source order. `set -x`, `set -o xtrace` (also grouped:
`set -eux`) and `-x` in the shebang turn tracing on; `set +x` and
`set +o xtrace` turn it off. A `set -x` is reported, once, when a secret
variable (named like one, see [`hardcoded-secret`](../hardcoded-secret/README.md)) is
read or assigned while it is on.

```bash file=xtrace.sh
set -o xtrace
npm publish --token "${NPM_TOKEN}"
```

```bash file=eux.sh
set -eux
NPM_TOKEN="$(cat token)"
```

```bash file=shebang.sh
#!/bin/bash -x
npm publish --token "${NPM_TOKEN}"
```

```bash file=again.sh
set -x
set +x
set -x
npm publish --token "${NPM_TOKEN}"
```

```console
$ bashq check --rule xtrace-with-secrets xtrace.sh eux.sh shebang.sh again.sh
again.sh:3:1 warning set -x prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]
eux.sh:1:1 warning set -x prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]
shebang.sh:1 warning the -x of the shebang prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]
xtrace.sh:1:1 warning set -x prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]

✗ 4 issues: xtrace-with-secrets 4 (4 files, 0 functions)
```

All of them trace the token. `-x` in the shebang counts when the script
runs as a program, `./shebang.sh`: `bash shebang.sh` reads the shebang as a
comment.

```console
$ bash xtrace.sh
+ npm publish --token npm_example4b1e9f
$ bash -c 'set -eux; : "${NPM_TOKEN}"'
+ : npm_example4b1e9f
$ chmod +x shebang.sh && ./shebang.sh
+ npm publish --token npm_example4b1e9f
$ bash shebang.sh
```

## What is not reported

A secret used between `set +x` (or `set +o xtrace`) and the next `set -x`:

```bash file=off.sh
set -x
set +o xtrace
npm publish --token "${NPM_TOKEN}"
```

```console
$ bashq check --rule xtrace-with-secrets off.sh
✓ No issues (1 file, 0 functions)
$ bash off.sh
+ set +o xtrace
```

Source order is an approximation: a function defined before `set -x` but
called after it is traced too, and is not reported.

```bash file=late.sh
#!/usr/bin/env bash
login() {
  npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
}
set -x
login
```

```console
$ bashq check --rule xtrace-with-secrets late.sh
✓ No issues (1 file, 1 function)
$ bash late.sh
+ login
+ npm config set //registry.npmjs.org/:_authToken npm_example4b1e9f
```

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin):
  `-x` prints each command after it is expanded and before it runs.
