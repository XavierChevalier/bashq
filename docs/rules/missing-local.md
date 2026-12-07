[Documentation](../README.md) › [Rules](README.md) › `missing-local`

# missing-local

| Reports | Default |
| --- | --- |
| a function assigns a variable without local: it leaks out | on |

A function assigns a variable it does not declare `local`. In bash every
variable is global unless declared local: the assignment changes the
caller's variable of the same name, or creates a global that the next call
finds already set.

```text
sync.sh:22:7 warning host is assigned without local: it leaks out of sync::all [missing-local]
```

Every way of assigning counts, each name reported once per function, on
its first assignment:

| Assignment | Example |
| --- | --- |
| plain, append, array element | `n=1`, `list+=(x)`, `arr[0]=1` |
| loop variable | `for host in …`, `select opt in …` |
| arithmetic | `(( n += 2 ))`, `(( i++ ))`, `let n=1`, `$(( n = 1 ))`, `for ((i = 0; …))` |
| builtins | `read -r a b`, `read -a arr`, `mapfile -t lines`, `readarray`, `printf -v out`, `getopts spec opt` |

A name declared anywhere in the function with `local`, `declare` or
`typeset` is local. `declare -g`, `export` and `readonly` make a global on
purpose and are not reported. Neither are:

- names with no lowercase letter (`RESULT`, `IFS`): by convention (Google's
  shell style guide) they are globals and environment variables;
- a prefix assignment, `IFS=, read -r a b`, which only lasts for its
  command (in sh, and in bash's POSIX mode, one before a special builtin
  such as `:` or `eval` stays after it: bashq does not report it either);
- assignments in a subshell, `( … )` or `$( … )`, which cannot leak.

A function declared inside another one is a scope of its own.

**Fix it.** Declare the variables at the top of the function:
`local host attempt`. A function that sets a global on purpose says so:
`declare -g last_status=$?`, or an uppercase name.
