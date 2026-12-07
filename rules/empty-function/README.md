[Documentation](../../docs/README.md) › [Rules](../README.md) › `empty-function`

# empty-function

| Reports | Default |
| --- | --- |
| a function does nothing | on |

## Why is this an issue?

A function whose body is only `:`, `true`, `return` or `return 0` does
nothing: it prints nothing and succeeds. Its calls look like steps of the
script, and a reader looks for what they do. Often it is a stub that was
never written, or a hook nobody overrides.

### Noncompliant code example

```bash file=hooks.sh
#!/usr/bin/env bash
# Deploys, with hooks around.
pre_deploy() {
  :
}
deploy() {
  pre_deploy
  echo "deployed"
}
deploy
```

```console
$ bashq check --rule empty-function hooks.sh
hooks.sh:3:1 warning pre_deploy does nothing: remove it, or say why in a comment [empty-function]

✗ 1 issue: empty-function 1 (1 file, 2 functions)
$ bash hooks.sh; echo "exit status: $?"
deployed
exit status: 0
```

Each of the four bodies prints nothing and succeeds:

```console
$ for body in ":" "true" "return" "return 0"; do bash -c "f() { $body; }; f; echo \"$body: exit status \$?\""; done
:: exit status 0
true: exit status 0
return: exit status 0
return 0: exit status 0
```

## How to fix it

Remove the function and its calls. A hook that callers may override on
purpose can stay: say so in a comment in its body (below).

### Compliant solution

```bash file=hooks.sh
#!/usr/bin/env bash
# Deploys.
deploy() {
  echo "deployed"
}
deploy
```

Removing it and its calls changes nothing:

```console
$ bashq check --rule empty-function hooks.sh
✓ No issues (1 file, 1 function)
$ bash hooks.sh; echo "exit status: $?"
deployed
exit status: 0
```

## What bashq reports

A function whose body is only `:`, `true`, `return` or `return 0`:

```bash file=bodies.sh
#!/usr/bin/env bash
a() { :; }
b() { true; }
c() {
  return
}
d() { return 0; }
```

```console
$ bashq check --rule empty-function bodies.sh
bodies.sh:2:1 warning a does nothing: remove it, or say why in a comment [empty-function]
bodies.sh:3:1 warning b does nothing: remove it, or say why in a comment [empty-function]
bodies.sh:4:1 warning c does nothing: remove it, or say why in a comment [empty-function]
bodies.sh:7:1 warning d does nothing: remove it, or say why in a comment [empty-function]

✗ 4 issues: empty-function 4 (1 file, 4 functions)
```

## What is not reported

A `:` with arguments does something: `: "${PORT:=8080}"` sets `PORT`.

```bash file=defaults.sh
#!/usr/bin/env bash
set_defaults() {
  : "${PORT:=8080}"
}
set_defaults
echo "port: ${PORT}"
```

```console
$ bashq check --rule empty-function defaults.sh
✓ No issues (1 file, 1 function)
$ bash defaults.sh
port: 8080
```

`return 1` is a behaviour: the function fails.

```bash file=refuse.sh
#!/usr/bin/env bash
supported() {
  return 1
}
supported || echo "not supported"
```

```console
$ bashq check --rule empty-function refuse.sh
✓ No issues (1 file, 1 function)
$ bash refuse.sh
not supported
```

A comment in the body, on the line of the `:` or above it, says the
emptiness is deliberate:

```bash file=override.sh
#!/usr/bin/env bash
pre_deploy() {
  : # deploy.local.sh, when there is one, defines the real hook
}
post_deploy() {
  # deploy.local.sh, when there is one, defines the real hook
  :
}
```

```console
$ bashq check --rule empty-function override.sh
✓ No issues (1 file, 2 functions)
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
  and [Bourne Shell Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins)
  (`:`, `return`).
