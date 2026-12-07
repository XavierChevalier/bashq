[Documentation](../README.md) › [Rules](README.md) › `empty-function`

# empty-function

| Reports | Default |
| --- | --- |
| a function does nothing | on |

A function does nothing: its body is only `:`, `true`, `return` or
`return 0`.

```text
hooks.sh:3:1 warning pre_deploy does nothing: remove it, or say why in a comment [empty-function]
```

A `:` with arguments does something (`: "${X:=default}"` sets `X`), and
`return 1` is a behaviour: neither is reported. A comment in the body says
the emptiness is deliberate, and the function is not reported:

```bash
pre_deploy() {
  : # deploy.local.sh, when there is one, defines the real hook
}
```

**Fix it.** Remove the function and its calls. A hook that callers may
override on purpose can stay: say so in a comment in its body.
