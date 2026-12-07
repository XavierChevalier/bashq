[Documentation](../../docs/README.md) › [Rules](../README.md) › `dynamic-code`

# dynamic-code

| Reports | Default |
| --- | --- |
| eval or sh -c runs a string built at run time | on |

## Why is this an issue?

`eval`, or `sh -c`, `bash -c`… (also through `sudo` or `env`), runs a
string built at run time. Whatever the variables hold, quotes, `;` and
`$( … )` included, runs as code: a file name with a `;` in it is a command.

### Noncompliant code example

```bash file=build.sh
#!/usr/bin/env bash
src="$1"
cmd="ls -d $src"
eval "$cmd"
```

A file name with a `;` runs the command after it, a `$( … )` in it runs
too, and a quote breaks the code:

```console
$ bashq check --rule dynamic-code build.sh
build.sh:4:1 warning eval runs a string built at run time as code: run the command itself, with its arguments in an array [dynamic-code]

✗ 1 issue: dynamic-code 1 (1 file, 0 functions)
$ touch 'x; touch pwned' && bash build.sh 'x; touch pwned' 2>/dev/null; ls pwned
pwned
$ rm pwned && bash build.sh 'x$(touch pwned)' 2>/dev/null; ls pwned
pwned
$ rm pwned && touch "it's" && bash build.sh "it's"; echo "exit status: $?"
…unexpected EOF while looking for matching…
exit status: 2
```

## How to fix it

Build the command as an array and run it: `cmd=(rsync -a "$src")`, then
`"${cmd[@]}"`. For `sh -c`, pass the values as arguments:
`sh -c 'cd "$1" && make' _ "$dir"`. For tools that print shell code to
evaluate (`ssh-agent`, `direnv`), accept the finding in the
[baseline](../../docs/baseline.md).

### Compliant solution

```bash file=build.sh
#!/usr/bin/env bash
src="$1"
cmd=(ls -d -- "$src")
"${cmd[@]}"
```

Each name is a value, listed as it is; nothing else runs:

```console
$ bashq check --rule dynamic-code build.sh
✓ No issues (1 file, 0 functions)
$ bash build.sh 'x; touch pwned'
x; touch pwned
$ bash build.sh 'x$(touch pwned)' 2>/dev/null; bash build.sh "it's"
it's
$ ls pwned 2>/dev/null || echo "no pwned"
no pwned
```

## What bashq reports

`eval`, or `sh -c`, `bash -c`… directly or through `sudo` or `env`, when
the string has an expansion: `eval "$cmd"`, `eval "$(ssh-agent -s)"`,
`bash -c "cd $dir && make"`.

```bash file=dyn.sh
#!/usr/bin/env bash
eval "$(ssh-agent -s)"
bash -c "cd $dir && make"
sudo sh -c "cd $dir && make"
env bash -c "cd $dir && make"
```

```console
$ bashq check --rule dynamic-code dyn.sh
dyn.sh:2:1 warning eval runs a string built at run time as code: run the command itself, with its arguments in an array [dynamic-code]
dyn.sh:3:1 warning bash -c runs a string built at run time as code: pass the values as arguments (bash -c '…$1…' _ "$value") [dynamic-code]
dyn.sh:4:1 warning sh -c runs a string built at run time as code: pass the values as arguments (sh -c '…$1…' _ "$value") [dynamic-code]
dyn.sh:5:1 warning bash -c runs a string built at run time as code: pass the values as arguments (bash -c '…$1…' _ "$value") [dynamic-code]

✗ 4 issues: dynamic-code 4 (1 file, 0 functions)
```

`bash -c` runs what the variable holds, through `env` too:

```console
$ dir='src; touch pwned' && mkdir "$dir"
$ bash -c "cd $dir && pwd" >/dev/null 2>&1; ls pwned
pwned
$ rm pwned && env bash -c "cd $dir && pwd" >/dev/null 2>&1; ls pwned
pwned
$ rm pwned
```

## What is not reported

A literal string, `eval 'set -- a b'` or `bash -c 'echo "$1"' _ "$value"`:
the values reach it as arguments, never as code.

```bash file=literal.sh
#!/usr/bin/env bash
value='$(touch pwned)'
dir='src; touch pwned'
eval 'set -- a b'
echo "$#"
bash -c 'echo "$1"' _ "$value"
sh -c 'cd "$1" && basename "$PWD"' _ "$dir"
```

```console
$ bashq check --rule dynamic-code literal.sh
✓ No issues (1 file, 0 functions)
$ bash literal.sh
2
$(touch pwned)
src; touch pwned
$ ls pwned 2>/dev/null || echo "no pwned"
no pwned
```

## Resources

- [Bash manual: Bourne Shell Builtins (`eval`)](https://www.gnu.org/software/bash/manual/bash.html#index-eval)
