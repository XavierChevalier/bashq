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

```bash file=bin/rotate mode=4755
#!/usr/bin/env bash
echo "rotated"
```

```console
$ bashq check --rule setuid bin/rotate
bin/rotate:1 error script has the setuid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command [setuid]

✗ 1 issue: setuid 1 (1 file, 0 functions)
```

<!--
A group of the user other than the current one, for the files below: any
group a user belongs to, or for root any group.

```bash run
group=$(id -G | tr ' ' '\n' | grep -vx "$(id -g)" | sed -n 1p)
[[ -n $group || $EUID -ne 0 ]] || group=65534
```
-->

Linux honours the set-group-id bit of a binary: a copy of `id` given
another group and the bit runs with that group. A script given the same
group and bit, in the same directory, runs with the caller's group; even
`bash -p`, which keeps the group it was started with, was given none:

```console
$ cp "$(command -v id)" id && chgrp "$group" id && chmod 2755 id
$ [[ $(./id -g) == "$group" ]] && echo "the binary runs with the file's group"
the binary runs with the file's group
$ printf '#!/bin/bash -p\nid -g\n' >script && chgrp "$group" script && chmod 2755 script
$ [[ -g script && $(./script) == "$(id -g)" ]] && echo "the script runs with the caller's group"
the script runs with the caller's group
```

The setuid bit takes the same path in the kernel; showing it needs a file
owned by another user, so root, and is not run here. Neither is the race of
the kernels that honour the bit.

## How to fix it

Clear both bits with `chmod u-s,g-s`, and give the users who need the
rights a `sudo` rule for this one command, which runs it with a clean
environment.

### Compliant solution

```console
$ chmod u-s,g-s bin/rotate && stat -c %a bin/rotate
755
$ bashq check --rule setuid bin/rotate
✓ No issues (1 file, 0 functions)
$ ./bin/rotate
rotated
```

## What bashq reports

A script whose file mode has the setuid bit, the setgid bit, or both. The
finding is on line 1:

```console
$ chmod g+s script && chmod u+s script && bashq check --rule setuid script
script:1 error script has the setuid and setgid bits: most kernels ignore them on scripts, and where honoured a script cannot use them safely; use sudo with a rule for this command [setuid]

✗ 1 issue: setuid 1 (1 file, 0 functions)
$ chmod u-s script && bashq check --rule setuid script
script:1 error script has the setgid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command [setuid]

✗ 1 issue: setuid 1 (1 file, 0 functions)
```

## What is not reported

A file bashq cannot `stat` is skipped.

## Resources

- [Google shell style guide: SUID/SGID](https://google.github.io/styleguide/shellguide.html#suid-sgid)
- [Linux `execve(2)`](https://man7.org/linux/man-pages/man2/execve.2.html):
  Linux ignores the set-user-ID and set-group-ID bits of interpreter
  scripts.
