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

```bash file=sync.sh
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
with `web2` instead of `backup`.

```console
$ bashq check --rule missing-local sync.sh
sync.sh:3:7 warning host is assigned without local: it leaks out of sync::all [missing-local]

✗ 1 issue: missing-local 1 (1 file, 1 function)
$ bash sync.sh
sync web1
sync web2
then web2
```

A `local` of the caller is no shelter, and a global left behind is found by
the next call:

```console
$ bash -c 'f() { host=web1; }; main() { local host=backup; f; echo "$host"; }; main'
web1
$ bash -c 'f() { list+=(x); echo "${#list[@]}"; }; f; f'
1
2
```

## How to fix it

Declare the variables at the top of the function: `local host attempt`. A
function that sets a global on purpose says so: `declare -g last_status=$?`,
or an uppercase name.

### Compliant solution

```bash file=sync.sh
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

```console
$ bashq check --rule missing-local sync.sh
✓ No issues (1 file, 1 function)
$ bash sync.sh
sync web1
sync web2
then backup
```

## What bashq reports

Every way of assigning counts, each name reported once per function, on
its first assignment:

| Assignment | Example |
| --- | --- |
| plain, append, array element | `n=1`, `list+=(x)`, `arr[0]=1` |
| loop variable | `for host in …`, `select opt in …` |
| arithmetic | `(( n += 2 ))`, `(( i++ ))`, `let n=1`, `$(( n = 1 ))`, `for ((i = 0; …))` |
| builtins | `read -r a b`, `read -a arr`, `mapfile -t lines`, `readarray`, `printf -v out`, `getopts spec opt` |

Each of them leaves its variable set after the function returned:

```bash file=ways.sh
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

```console
$ bashq check --rule missing-local ways.sh
ways.sh:2:11 warning n is assigned without local: it leaks out of plain [missing-local]
ways.sh:3:12 warning list is assigned without local: it leaks out of append [missing-local]
ways.sh:4:13 warning arr is assigned without local: it leaks out of element [missing-local]
ways.sh:5:18 warning host is assigned without local: it leaks out of for_loop [missing-local]
ways.sh:6:24 warning opt is assigned without local: it leaks out of select_loop [missing-local]
ways.sh:7:19 warning m is assigned without local: it leaks out of arithmetic [missing-local]
ways.sh:8:18 warning i is assigned without local: it leaks out of increment [missing-local]
ways.sh:9:15 warning l is assigned without local: it leaks out of let_n [missing-local]
ways.sh:10:21 warning e is assigned without local: it leaks out of expansion [missing-local]
ways.sh:11:17 warning c is assigned without local: it leaks out of c_for [missing-local]
ways.sh:12:24 warning a is assigned without local: it leaks out of read_words [missing-local]
ways.sh:12:26 warning b is assigned without local: it leaks out of read_words [missing-local]
ways.sh:13:25 warning words is assigned without local: it leaks out of read_array [missing-local]
ways.sh:14:25 warning lines is assigned without local: it leaks out of map_file [missing-local]
ways.sh:15:29 warning rows is assigned without local: it leaks out of read_lines [missing-local]
ways.sh:16:24 warning out is assigned without local: it leaks out of printf_v [missing-local]
ways.sh:17:23 warning flag is assigned without local: it leaks out of options [missing-local]

✗ 17 issues: missing-local 17 (1 file, 16 functions)
$ bash -c 'source ways.sh
> plain; append; element; for_loop; select_loop; arithmetic; increment; let_n
> expansion; c_for; read_words; read_array; map_file; read_lines; printf_v; options
> echo "n=$n list=${list[*]} arr=${arr[*]} host=$host opt=$opt m=$m i=$i l=$l"
> echo "e=$e c=$c a=$a b=$b words=${words[*]} lines=${lines[*]} rows=${rows[*]} out=$out flag=$flag"'
n=1 list=x arr=1 host=b opt=a m=2 i=1 l=1
e=1 c=3 a=1 b=2 words=1 2 lines=1 rows=2 out=x flag=a
```

A function declared inside another one is a scope of its own: the `local y`
of `outer` does not cover `inner`, which, called on its own, leaks.

```bash file=nested.sh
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

```console
$ bashq check --rule missing-local nested.sh
nested.sh:5:5 warning y is assigned without local: it leaks out of inner [missing-local]

✗ 1 issue: missing-local 1 (1 file, 2 functions)
$ bash nested.sh
y=1
```

## What is not reported

- a name declared anywhere in the function with `local`, `declare` or
  `typeset`: it stays inside;
- `declare -g`, `export` and `readonly`, which make a global on purpose;
- names with no lowercase letter (`RESULT`, `IFS`): by convention (Google's
  shell style guide) they are globals and environment variables;
- a prefix assignment, `IFS=, read -r a b`, which only lasts for its
  command;
- assignments in a subshell, `( … )` or `$( … )`, which cannot leak.

```bash file=kept.sh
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

```console
$ bashq check --rule missing-local kept.sh
✓ No issues (1 file, 10 functions)
$ bash kept.sh
local: unset unset unset
global: 1 1 1 1
1 2
after the prefix: IFS=$' \t\n' lang=unset mode=unset
2
after the subshell: unset unset
```

In sh, and in bash's POSIX mode, a prefix assignment before a special
builtin such as `:` or `eval` stays after it; bashq does not report it
either:

```console
$ bash -c 'f() { lang=C :; }; f; echo "${lang-unset}"'
unset
$ bash --posix -c 'f() { lang=C :; }; f; echo "${lang-unset}"'
C
```

```console requires=dash
$ dash -c 'f() { lang=C :; }; f; echo "${lang-unset}"'
C
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
- [Google Shell Style Guide: Use Local Variables](https://google.github.io/styleguide/shellguide.html#use-local-variables)
