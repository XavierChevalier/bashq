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
mind.

```console
$ bash -c 'count=1; bump() { count=$((count + 1)); }; show() { echo "${count}"; }; bump; show'
2
```

### Noncompliant code example

The settings of a release script, 26 of them, written by a loop:

```console
$ { echo '#!/usr/bin/env bash'; for i in $(seq 26); do echo "SETTING_$i=$i"; done; echo 'release() { echo "${SETTING_1} ${SETTING_26}"; }'; echo 'release'; } >release.sh
$ bashq check --rule global-variables release.sh
release.sh:1 warning file has 26 global variables: pass values as arguments, or make the constants readonly (max 20) [global-variables]

✗ 1 issue: global-variables 1 (1 file, 1 function)
$ bash release.sh
1 26
```

## How to fix it

Make the constants `readonly`: they are no longer state, and bash refuses
to change them, even from a function. Pass the other values to functions
as arguments, and keep the state a function needs in its `local`
variables.

### Compliant solution

```console
$ sed 's/^SETTING_/readonly SETTING_/' release.sh >fixed.sh && mv fixed.sh release.sh
$ sed -n '2,3p' release.sh
readonly SETTING_1=1
readonly SETTING_2=2
$ bashq check --rule global-variables release.sh
✓ No issues (1 file, 1 function)
$ bash release.sh
1 26
```

A `readonly` name cannot be changed, from a function either: the
assignment fails, and stops the script.

```console
$ bash -c 'readonly URL=https://example.org; change() { URL=other; }; change; echo "not reached"'; echo "exit status: $?"
…URL: readonly variable
exit status: 1
$ bash -c 'URL=https://example.org; init() { readonly URL; }; init; URL=other; echo "not reached"'; echo "exit status: $?"
…URL: readonly variable
exit status: 1
```

## What bashq reports

A file with more global variables than the max: 20 pass, 21 are reported.
The finding is on line 1, for the whole file.

```console
$ for i in $(seq 20); do echo "v$i=$i"; done >at.sh
$ bashq check --rule global-variables at.sh
✓ No issues (1 file, 0 functions)
$ echo 'v21=21' >>at.sh
$ bashq check --rule global-variables at.sh
at.sh:1 warning file has 21 global variables: pass values as arguments, or make the constants readonly (max 20) [global-variables]

✗ 1 issue: global-variables 1 (1 file, 0 functions)
```

A global is a name assigned outside functions (a plain assignment,
`declare`, `typeset`, `export`, a `for` variable), or declared with
`declare -g` in a function, which bash makes a global:

```console
$ bash -c 'init() { declare -g seen=yes; declare local_only=no; }; init; echo "${seen}-${local_only:-unset}"'
yes-unset
```

Each name counts once. With a max of 1, bashq prints the count of each
file:

```console
$ echo 'a=1; a=2; declare b=1; typeset c=1; export d=1; for e in 1; do :; done' >forms.sh
$ echo 'a=1; b=1; f() { declare -g c=1; d=1; local e=1; }' >in_function.sh
$ bashq check --rule global-variables --max global-variables=1 forms.sh in_function.sh
forms.sh:1 warning file has 5 global variables: pass values as arguments, or make the constants readonly (max 1) [global-variables]
in_function.sh:1 warning file has 3 global variables: pass values as arguments, or make the constants readonly (max 1) [global-variables]

✗ 2 issues: global-variables 2 (2 files, 1 function)
```

`forms.sh` has 5; `in_function.sh` has 3: `a`, `b` and the `declare -g`
one, not the plain assignment nor the `local` in the function.

## What is not reported

- names made `readonly` anywhere in the file (`readonly A=1`,
  `declare -r`, a later `readonly A`, even in a function): they are
  constants, not state;
- assignments in a subshell (`( … )`, `$( … )`) and prefix assignments
  (`LC_ALL=C sort`): they do not last.

```console
$ echo 'a=1; b=1; readonly R1=1; declare -r R2=1; R3=1; readonly R3; R4=1; f() { readonly R4; }' >readonly.sh
$ echo 'a=1; b=1; ( c=1 ); x=$(d=1; echo); LC_ALL=C sort </dev/null' >subshell.sh
$ bashq check --rule global-variables --max global-variables=1 readonly.sh subshell.sh
readonly.sh:1 warning file has 2 global variables: pass values as arguments, or make the constants readonly (max 1) [global-variables]
subshell.sh:1 warning file has 3 global variables: pass values as arguments, or make the constants readonly (max 1) [global-variables]

✗ 2 issues: global-variables 2 (2 files, 1 function)
$ bash -c 'a=before; ( a=sub ); x=$(a=subst; echo); a=prefix true; echo "${a}"'
before
```

`readonly.sh` has 2 globals, `a` and `b`; `subshell.sh` 3, `a`, `b` and
`x`.

A `readonly` on a `local` makes the local constant, not the global of the
same name: the global is still state, and counts.

```console
$ echo 'a=1; b=1; R=1; f() { local R=0; readonly R; }' >local.sh
$ bashq check --rule global-variables --max global-variables=1 local.sh
local.sh:1 warning file has 3 global variables: pass values as arguments, or make the constants readonly (max 1) [global-variables]

✗ 1 issue: global-variables 1 (1 file, 1 function)
$ bash -c 'URL=https://example.org; f() { local URL=x; readonly URL; }; f; URL=other; echo "${URL}"'
other
```

## Resources

- [Bash manual: Bash Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins):
  `declare -g`, `local`, `readonly`.
- [Google Shell Style Guide](https://google.github.io/styleguide/shellguide.html):
  constants in upper case and `readonly`, `local` for function variables.
