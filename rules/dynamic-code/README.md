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

```bash
#!/usr/bin/env bash
src="$1"
cmd="ls -d $src"
eval "$cmd"
```

A file name with a `;` runs the command after it: given `x; touch pwned`,
the script creates `pwned`. A `$( … )` in the name runs too, and a quote,
as in `it's`, breaks the code: bash stops on a syntax error, with status 2.

```text
build.sh:4:1 warning eval runs a string built at run time as code: run the command itself, with its arguments in an array [dynamic-code]
```

## How to fix it

Build the command as an array and run it: `cmd=(rsync -a "$src")`, then
`"${cmd[@]}"`. For `sh -c`, pass the values as arguments:
`sh -c 'cd "$1" && make' _ "$dir"`. For tools that print shell code to
evaluate (`ssh-agent`, `direnv`), accept the finding in the
[baseline](../../docs/baseline.md).

### Compliant solution

```bash
#!/usr/bin/env bash
src="$1"
cmd=(ls -d -- "$src")
"${cmd[@]}"
```

Each name is a value, listed as it is: `x; touch pwned` and `it's` are
printed back, and nothing else runs.

## What bashq reports

`eval`, or `sh -c`, `bash -c`… directly or through `sudo` or `env`, when
the string has an expansion: `eval "$cmd"`, `eval "$(ssh-agent -s)"`,
`bash -c "cd $dir && make"`.

```bash
#!/usr/bin/env bash
eval "$(ssh-agent -s)"
bash -c "cd $dir && make"
sudo sh -c "cd $dir && make"
env bash -c "cd $dir && make"
```

bashq reports each line of this `dyn.sh`:

```text
dyn.sh:2:1 warning eval runs a string built at run time as code: run the command itself, with its arguments in an array [dynamic-code]
dyn.sh:3:1 warning bash -c runs a string built at run time as code: pass the values as arguments (bash -c '…$1…' _ "$value") [dynamic-code]
dyn.sh:4:1 warning sh -c runs a string built at run time as code: pass the values as arguments (sh -c '…$1…' _ "$value") [dynamic-code]
dyn.sh:5:1 warning bash -c runs a string built at run time as code: pass the values as arguments (bash -c '…$1…' _ "$value") [dynamic-code]
```

`bash -c` runs what the variable holds, through `env` too: with
`dir='src; touch pwned'`, `bash -c "cd $dir && pwd"` creates `pwned`, and so
does `env bash -c "cd $dir && pwd"`.

## What is not reported

A literal string, `eval 'set -- a b'` or `bash -c 'echo "$1"' _ "$value"`:
the values reach it as arguments, never as code.

```bash
#!/usr/bin/env bash
value='$(touch pwned)'
dir='src; touch pwned'
eval 'set -- a b'
echo "$#"
bash -c 'echo "$1"' _ "$value"
sh -c 'cd "$1" && basename "$PWD"' _ "$dir"
```

bashq reports none of them. The script prints `2`, then `$(touch pwned)` and
`src; touch pwned` as they are, and creates no `pwned`.

## Resources

- [Bash manual: Bourne Shell Builtins (`eval`)](https://www.gnu.org/software/bash/manual/bash.html#index-eval)
