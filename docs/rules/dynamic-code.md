[Documentation](../README.md) › [Rules](README.md) › `dynamic-code`

# dynamic-code

| Reports | Default |
| --- | --- |
| eval or sh -c runs a string built at run time | on |

`eval`, or `sh -c`, `bash -c`… (also through `sudo` or `env`), runs a
string built at run time. Whatever the variables hold, quotes, `;` and
`$( … )` included, runs as code: a file name with a `;` in it is a command.

```text
build.sh:12:3 warning eval runs a string built at run time as code: run the command itself, with its arguments in an array [dynamic-code]
```

Reported when the string has an expansion: `eval "$cmd"`,
`eval "$(ssh-agent -s)"`, `bash -c "cd $dir && make"`. A literal string,
`eval 'set -- a b'` or `bash -c 'echo "$1"' _ "$value"`, is not: the values
reach it as arguments, never as code.

**Fix it.** Build the command as an array and run it: `cmd=(rsync -a "$src")`,
then `"${cmd[@]}"`. For `sh -c`, pass the values as arguments:
`sh -c 'cd "$1" && make' _ "$dir"`. For tools that print shell code to
evaluate (`ssh-agent`, `direnv`), accept the finding in the baseline.
