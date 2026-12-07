[Documentation](../../docs/README.md) › [Rules](../README.md) › `setuid`

# setuid

| Reports | Default |
| --- | --- |
| a script with the setuid or setgid bit | on, error |

## Why is this an issue?

The setuid and setgid bits ask the kernel to run a program with the rights
of its owner or its group. On a script, most kernels ignore them: Linux
runs the interpreter with the caller's rights, so the script does not get
the rights it was given, and fails or does less than it should. Where a
kernel honours them, a script cannot use them safely: between the kernel
reading the `#!` line and the interpreter opening the file, the file can be
swapped, and the environment (`PATH`, `IFS`, `BASH_ENV`…) is the caller's,
so the interpreter can be made to run other code with the owner's rights.
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#suid-sgid)
forbids them. The severity is `error`.

### Noncompliant code example

`bin/rotate`, with mode `4755` (the setuid bit set):

```bash
#!/usr/bin/env bash
echo "rotated"
```

Linux honours the set-group-id bit of a binary: a copy of `id` given
another group of the user and mode `2755` runs with that group. A script
given the same group and bit, in the same directory, runs with the caller's
group: even with `#!/bin/bash -p`, which keeps the group bash was started
with, `id -g` in the script prints the caller's group, because the kernel
gave it none.

The setuid bit takes the same path in the kernel; showing it needs a file
owned by another user, so root, and the proof does not run it. Neither does
it run the race of the kernels that honour the bit.

## How to fix it

Clear both bits with `chmod u-s,g-s`, and give the users who need the
rights a `sudo` rule for this one command, which runs it with a clean
environment.

### Compliant solution

```bash
chmod u-s,g-s bin/rotate
```

`bin/rotate` is then mode `755`, and still prints `rotated` when run.

## What bashq reports

A script whose file mode has the setuid bit, the setgid bit, or both, in
one finding on line 1:

```text
bin/rotate:1 error script has the setuid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command [setuid]
script:1 error script has the setuid and setgid bits: most kernels ignore them on scripts, and where honoured a script cannot use them safely; use sudo with a rule for this command [setuid]
```

## What is not reported

A file bashq cannot `stat` is skipped.

## Resources

- [Google shell style guide: SUID/SGID](https://google.github.io/styleguide/shellguide.html#suid-sgid)
- [Linux `execve(2)`](https://man7.org/linux/man-pages/man2/execve.2.html):
  Linux ignores the set-user-ID and set-group-ID bits of interpreter
  scripts.
