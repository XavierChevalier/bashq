[Documentation](../../docs/README.md) › [Rules](../README.md) › `global-variables`

# global-variables

| Reports | Default |
| --- | --- |
| a file has too many global variables | on, max 20 |

## Why is this an issue?

Every function can read and change a global variable, so each global is
state that the whole file shares: to know its value at a line, a reader
has to know every function that ran before, and a function that changes it
by mistake breaks one that runs later. Past twenty, nobody can keep them in
mind. Here `bump` changes `count`, and `show`, which runs after it, prints
2:

```bash
count=1
bump() { count=$((count + 1)); }
show() { echo "${count}"; }
bump
show
```

### Noncompliant code example

The settings of a release script, `release.sh`, 26 of them:

```bash
#!/usr/bin/env bash
SETTING_1=1
SETTING_2=2
# ... to SETTING_26=26
release() { echo "${SETTING_1} ${SETTING_26}"; }
release
```

```text
release.sh:1 warning file has 26 global variables: pass values as arguments, or make the constants readonly (max 20) [global-variables]
```

## How to fix it

Make the constants `readonly`: they are no longer state, and bash refuses
to change them, even from a function. Pass the other values to functions
as arguments, and keep the state a function needs in its `local`
variables.

### Compliant solution

Each setting is `readonly`. bashq reports nothing, and the script prints
what it printed, `1 26`.

```bash
#!/usr/bin/env bash
readonly SETTING_1=1
readonly SETTING_2=2
# ... to readonly SETTING_26=26
release() { echo "${SETTING_1} ${SETTING_26}"; }
release
```

A `readonly` name cannot be changed, from a function either: the
assignment fails with `URL: readonly variable`, and stops a
non-interactive script with status 1, before the `echo`. It does the same
when a function made the name `readonly`:

```bash
readonly URL=https://example.org
change() { URL=other; }
change
echo "not reached"
```

```bash
URL=https://example.org
init() { readonly URL; }
init
URL=other
echo "not reached"
```

## What bashq reports

A file with more global variables than the max: 20 pass, 21 are reported.
The finding is on line 1, for the whole file.

Twenty assignments, `v1=1` to `v20=20`, pass; with `v21=21`:

```text
at.sh:1 warning file has 21 global variables: pass values as arguments, or make the constants readonly (max 20) [global-variables]
```

A global is a name assigned outside functions (a plain assignment,
`declare`, `typeset`, `export`, a `for` variable), or declared with
`declare -g` in a function, which bash makes a global: after `init`,
`seen` is set, and `local_only`, which a plain `declare` made local to the
function, is not.

```bash
init() { declare -g seen=yes; declare local_only=no; }
init
```

Each name counts once:

```bash
# forms.sh
a=1; a=2; declare b=1; typeset c=1; export d=1; for e in 1; do :; done
```

```bash
# in_function.sh
a=1; b=1; f() { declare -g c=1; d=1; local e=1; }
```

`forms.sh` has 5; `in_function.sh` has 3: `a`, `b` and the `declare -g`
one, not the plain assignment nor the `local` in the function.

## What is not reported

- names made `readonly` anywhere in the file (`readonly A=1`,
  `declare -r`, a later `readonly A`, even in a function): they are
  constants, not state;
- assignments in a subshell (`( … )`, `$( … )`) and prefix assignments
  (`LC_ALL=C sort`): they do not last.

```bash
# readonly.sh
a=1; b=1; readonly R1=1; declare -r R2=1; R3=1; readonly R3; R4=1; f() { readonly R4; }
```

```bash
# subshell.sh
a=1; b=1; ( c=1 ); x=$(d=1; echo); LC_ALL=C sort </dev/null
```

After `a=before; ( a=sub ); x=$(a=subst; echo); a=prefix true`, `a` is
still `before`.

`readonly.sh` has 2 globals, `a` and `b`; `subshell.sh` 3, `a`, `b` and
`x`.

A `readonly` on a `local` makes the local constant, not the global of the
same name: the global is still state, and counts. This file has 3
globals, `a`, `b` and `R`, and after `f` runs, the global `URL` can still
be changed:

```bash
a=1; b=1; R=1; f() { local R=0; readonly R; }
```

```bash
URL=https://example.org
f() { local URL=x; readonly URL; }
f
URL=other   # works: URL is now other
```

## Resources

- [Bash manual: Bash Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins):
  `declare -g`, `local`, `readonly`.
- [Google Shell Style Guide](https://google.github.io/styleguide/shellguide.html):
  constants in upper case and `readonly`, `local` for function variables.
