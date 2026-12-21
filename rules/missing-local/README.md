[Documentation](../../docs/README.md) › [Rules](../README.md) › `missing-local`

# missing-local

| Reports | Default |
| --- | --- |
| a function assigns a variable without local: it leaks out | on |

## Why is this an issue?

In bash every variable is global unless declared `local`. A function that
assigns a variable it does not declare changes the caller's variable of the
same name, even a `local` of the caller, or creates a global that the next
call finds already set.

### Noncompliant code example

```bash
#!/usr/bin/env bash
sync::all() {
  for host in web1 web2; do
    echo "sync ${host}"
  done
}
host=backup
sync::all
echo "then ${host}"
```

The loop of `sync::all` overwrites the caller's `host`: the script goes on
with `web2` instead of `backup`. It prints `sync web1`, `sync web2`, then
`then web2`.

```text
sync.sh:3:7 warning host is assigned without local: it leaks out of sync::all [missing-local]
```

A `local` of the caller is no shelter: if `main` declares `local host` and
calls a function that assigns `host`, it is `main`'s `host` that changes. And
a global left behind is found by the next call: a function that does
`list+=(x)` finds one element in `list` on its first call, two on its second.

## How to fix it

Declare the variables at the top of the function: `local host attempt`. A
function that sets a global on purpose says so: `declare -g last_status=$?`,
or an uppercase name.

### Compliant solution

```bash
#!/usr/bin/env bash
sync::all() {
  local host
  for host in web1 web2; do
    echo "sync ${host}"
  done
}
host=backup
sync::all
echo "then ${host}"
```

The loop now changes its own `host`: the script ends with `then backup`.

## What bashq reports

Every way of assigning counts, each name reported once per function, on
its first assignment:

| Assignment | Example |
| --- | --- |
| plain, append, array element | `n=1`, `list+=(x)`, `arr[0]=1` |
| loop variable | `for host in …`, `select opt in …` |
| arithmetic | `(( n += 2 ))`, `(( i++ ))`, `let n=1`, `$(( n = 1 ))`, `for ((i = 0; …))` |
| builtins | `read -r a b`, `read -a arr`, `mapfile -t lines`, `readarray`, `printf -v out`, `getopts spec opt` |

Each of them leaves its variable set after the function returned. bashq
reports 17 names in these 16 functions (`read_words` assigns two):

```bash
#!/usr/bin/env bash
plain() { n=1; }
append() { list+=(x); }
element() { arr[0]=1; }
for_loop() { for host in a b; do :; done; }
select_loop() { select opt in a b; do break; done <<<1 2>/dev/null; }
arithmetic() { (( m += 2 )); }
increment() { (( i++ )) || true; }
let_n() { let l=1; }
expansion() { : $(( e = 1 )); }
c_for() { for ((c = 0; c < 3; c++)); do :; done; }
read_words() { read -r a b <<<"1 2"; }
read_array() { read -ra words <<<"1 2"; }
map_file() { mapfile -t lines <<<"1"; }
read_lines() { readarray -t rows <<<"2"; }
printf_v() { printf -v out %s x; }
options() { getopts a flag -a; }
```

Called one after the other, they leave `n=1`, `list=(x)`, `arr=(1)`,
`host=b`, `opt=a`, `m=2`, `i=1`, `l=1`, `e=1`, `c=3`, `a=1`, `b=2`,
`words=(1 2)`, `lines=(1)`, `rows=(2)`, `out=x` and `flag=a` behind.

A function declared inside another one is a scope of its own: the `local y`
of `outer` does not cover `inner`, which, called on its own, leaks.

```bash
#!/usr/bin/env bash
outer() {
  local y
  inner() {
    y=1
  }
}
outer
inner
echo "y=${y-unset}"
```

bashq reports `y` in `inner`, and the script prints `y=1`. When `outer` calls
`inner` and nothing else does, the assignment sets the `y` of `outer`, and
bashq does not report it:

```bash
#!/usr/bin/env bash
outer() {
  local y
  inner() { y=1; }
  inner
  echo "in outer: y=$y"
}
outer
echo "y=${y-unset}"
```

It prints `in outer: y=1`, then `y=unset`.

## What is not reported

- a name declared anywhere in the function with `local`, `declare` or
  `typeset`: it stays inside once declared. An assignment made before the
  `local`, as in `n=1; local n`, does change the global `n`, and is not
  reported either: declare at the top of the function;
- `declare -g`, `export` and `readonly`, which make a global on purpose;
- names with no lowercase letter (`RESULT`, `IFS`): by convention (Google's
  shell style guide) they are globals and environment variables;
- a prefix assignment, `IFS=, read -r a b`, which only lasts for its
  command;
- assignments in a subshell, `( … )` or `$( … )`, which cannot leak.

```bash
#!/usr/bin/env bash
with_local() { local n; n=1; }
with_declare() { declare d; d=1; }
with_typeset() { typeset t; t=1; }
global() { declare -g g=1; }
exported() { export x=1; }
read_only() { readonly r=1; }
upper() { RESULT=1; }
prefix() { local a b; IFS=, read -r a b <<<"1,2"; echo "$a $b"; lang=C sort /dev/null; }
special() { mode=fast :; }
subshell() { ( s=1 ); echo "$(k=2; echo "$k")"; }
with_local; with_declare; with_typeset
echo "local: ${n-unset} ${d-unset} ${t-unset}"
global; exported; read_only; upper
echo "global: $g $x $r $RESULT"
prefix; special
printf 'after the prefix: IFS=%q lang=%s mode=%s\n' "$IFS" "${lang-unset}" "${mode-unset}"
subshell
echo "after the subshell: ${s-unset} ${k-unset}"
```

None of these ten functions is reported. After them, `n`, `d` and `t` are
unset; `g`, `x`, `r` and `RESULT` are 1; `IFS` is back to its default and
`lang` and `mode` are unset; `s` and `k` are unset.

In sh, and in bash's POSIX mode, a prefix assignment before a special
builtin such as `:` or `eval` stays after it; bashq does not report it
either. `f() { lang=C :; }; f` leaves `lang` unset in bash, but set to `C` in
`bash --posix` and in dash.

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
- [Google Shell Style Guide: Use Local Variables](https://google.github.io/styleguide/shellguide.html#use-local-variables)
