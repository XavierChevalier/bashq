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

```bash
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

The script prints `deployed` and exits with status 0; `pre_deploy` adds
nothing to it. Each of the four bodies prints nothing and succeeds, with
status 0. bashq reports the function:

```text
hooks.sh:3:1 warning pre_deploy does nothing: remove it, or say why in a comment [empty-function]
```

## How to fix it

Remove the function and its calls. A hook that callers may override on
purpose can stay: say so in a comment in its body (below).

### Compliant solution

```bash
#!/usr/bin/env bash
# Deploys.
deploy() {
  echo "deployed"
}
deploy
```

Removing it and its calls changes nothing: the script prints `deployed`
and exits with status 0.

## What bashq reports

A function whose body is only `:`, `true`, `return` or `return 0`:

```bash
#!/usr/bin/env bash
a() { :; }
b() { true; }
c() {
  return
}
d() { return 0; }
```

Each of the four functions is reported, on the line of its name.

## What is not reported

A `:` with arguments does something: `: "${PORT:=8080}"` sets `PORT`.

```bash
#!/usr/bin/env bash
set_defaults() {
  : "${PORT:=8080}"
}
set_defaults
echo "port: ${PORT}"
```

It prints `port: 8080`.

`return 1` is a behaviour: the function fails.

```bash
#!/usr/bin/env bash
supported() {
  return 1
}
supported || echo "not supported"
```

It prints `not supported`.

A comment in the body, on the line of the `:` or above it, says the
emptiness is deliberate:

```bash
#!/usr/bin/env bash
pre_deploy() {
  : # deploy.local.sh, when there is one, defines the real hook
}
post_deploy() {
  # deploy.local.sh, when there is one, defines the real hook
  :
}
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
  and [Bourne Shell Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins)
  (`:`, `return`).
