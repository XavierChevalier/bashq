[Documentation](../README.md) › [Rules](README.md) › `setuid`

# setuid

| Reports | Default |
| --- | --- |
| a script with the setuid or setgid bit | on, error |

A script has the setuid or setgid bit. Most kernels ignore the bit on
scripts (Linux runs the interpreter with the caller's rights); where it is
honoured, the interpreter can be tricked into running other code with the
owner's rights.
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#suid-sgid)
forbids it. The severity is `error`.

```text
bin/rotate:1 error script has the setuid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command [setuid]
```

**Fix it.** `chmod u-s,g-s` the file, and give the users who need it a
`sudo` rule for this one command.
