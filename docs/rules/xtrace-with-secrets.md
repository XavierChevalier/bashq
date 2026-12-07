[Documentation](../README.md) › [Rules](README.md) › `xtrace-with-secrets`

# xtrace-with-secrets

| Reports | Default |
| --- | --- |
| set -x prints the secrets the script handles | on |

`set -x` prints every command before it runs, its expansions done: a
secret in a command, or assigned to a variable, is printed on standard
error, and lands in the CI log.

```text
publish.sh:3:1 warning set -x prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]
```

The file is read in source order. `set -x`, `set -o xtrace` (also grouped:
`set -eux`) and `-x` in the shebang (when the script runs as a program,
`./publish.sh`: `bash publish.sh` ignores the shebang) turn tracing on; `set +x` and
`set +o xtrace` turn it off. A `set -x` is reported, once, when a secret
variable (named like one, see [`hardcoded-secret`](hardcoded-secret.md)) is
read or assigned while it is on. A secret used between `set +x` and the
next `set -x` is fine. Source order is an approximation: a function
defined before `set -x` but called after it is traced too, and is not
reported.

**Fix it.** Trace only what needs it, and turn tracing off around the
secrets:

```bash
set +x
npm config set //registry.npmjs.org/:_authToken "$NPM_TOKEN"
set -x
```
