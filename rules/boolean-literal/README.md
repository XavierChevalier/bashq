[Documentation](../../docs/README.md) › [Rules](../README.md) › `boolean-literal`

# boolean-literal

| Reports | Default |
| --- | --- |
| a condition tests the words true or false | on |

## Why is this an issue?

Bash has no booleans, and the words `true` and `false` set two traps:

- the word alone in a test, `[[ false ]]`, `[ false ]`, `test false`, is a
  non-empty string: always true;
- a variable that holds `true` or `false`, run as a condition, `if $verbose`,
  runs its value as a command. Whatever it holds one day runs: a typo fails
  with "command not found" and the script goes on, a command line runs.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
# Backs up the database; -v prints each step.

# Whether to print each step.
verbose=false
if [[ ${1:-} == -v ]]; then
  verbose=true
fi

# Backs up the database.
backup() {
  if $verbose; then
    echo "dumping the database"
  fi
  echo "done"
}

backup
```

The script works while `verbose` holds `true` or `false`:

```console
$ bashq check --rule boolean-literal backup.sh
backup.sh:12:6 warning $verbose runs its value as a command: test it with [[ $verbose == true ]] [boolean-literal]

✗ 1 issue: boolean-literal 1 (1 file, 1 function)
$ bash backup.sh -v
dumping the database
done
```

But `if $verbose` runs whatever the variable holds. A typo runs nothing,
and the script goes on with status 0; a command line runs:

```console
$ bash -c 'verbose=ture; if $verbose; then echo on; fi; echo "went on"'; echo "exit status: $?"
…ture: command not found
went on
exit status: 0
$ bash -c 'verbose="touch ran"; if $verbose; then echo on; fi'; ls ran
on
ran
```

## How to fix it

Compare the variable: `if [[ $verbose == true ]]; then`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
# Backs up the database; -v prints each step.

# Whether to print each step.
verbose=false
if [[ ${1:-} == -v ]]; then
  verbose=true
fi

# Backs up the database.
backup() {
  if [[ $verbose == true ]]; then
    echo "dumping the database"
  fi
  echo "done"
}

backup
```

The script does the same with `true` and `false`, and comparing the value
runs nothing:

```console
$ bashq check --rule boolean-literal backup.sh
✓ No issues (1 file, 1 function)
$ bash backup.sh -v
dumping the database
done
$ bash backup.sh
done
$ rm -f ran; bash -c 'verbose="touch ran"; if [[ $verbose == true ]]; then echo on; fi'; ls ran 2>/dev/null || echo "nothing ran"
nothing ran
```

## What bashq reports

The words `true` and `false` alone in a test, `[[ false ]]`, `[ false ]`,
`test false`: each is true.

```bash file=tests.sh
#!/usr/bin/env bash
[[ false ]] && echo "[[ false ]] is true"
[ false ] && echo "[ false ] is true"
test false && echo "test false is true"
```

```console
$ bashq check --rule boolean-literal tests.sh
tests.sh:2:4 warning [[ false ]] is always true: a non-empty string; run the command, or compare a variable with == false [boolean-literal]
tests.sh:3:3 warning [ false ] is always true: a non-empty string; run the command, or compare a variable with = false [boolean-literal]
tests.sh:4:6 warning test false is always true: a non-empty string; run the command, or compare a variable with = false [boolean-literal]

✗ 3 issues: boolean-literal 3 (1 file, 0 functions)
$ bash tests.sh
[[ false ]] is true
[ false ] is true
test false is true
```

And a variable that only ever holds `true` or `false` in the file, run as
a condition, as in the example above.

## What is not reported

`[[ $flag == true ]]`, the safe idiom. Nor are the commands `true` and
`false` themselves (`if true`, see
[`constant-condition`](../constant-condition/README.md)): they are commands, and do
what their name says.

```bash file=commands.sh
if true; then echo yes; fi
if false; then echo no; fi
```

```console
$ bashq check --rule boolean-literal commands.sh
✓ No issues (1 file, 0 functions)
$ bash commands.sh
yes
```

## Resources

- [Bash manual: Bash Conditional Expressions](https://www.gnu.org/software/bash/manual/bash.html#Bash-Conditional-Expressions):
  "`string`: True if the length of string is non-zero."
- [ShellCheck SC2158](https://www.shellcheck.net/wiki/SC2158):
  `[ false ]` is true.
