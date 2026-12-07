[Documentation](../../docs/README.md) › [Rules](../README.md) › `exit-status-lost`

# exit-status-lost

| Reports | Default |
| --- | --- |
| an exit or return after a failure reports success: exit with no status, exit 0 | on, error |

## Why is this an issue?

`exit` and `return` with no status use the status of the last command. Right
after an error message, that command is the `echo` that printed it, which
succeeded: the script reports success after a failure. Whatever runs it, a
CI job, `make`, `set -e`, `cmd && next`, takes the failure for a success and
goes on. `exit 0` after an error message does the same in plain words.

### Noncompliant code example

```bash file=build.sh
#!/usr/bin/env bash
if ! false; then
  echo "error: the build failed" >&2
  exit
fi
echo "built"
```

bashq reports the bare `exit`, and bash shows why: the build failed, yet
the script exits with 0, so `&&` runs the deploy step.

```console
$ bashq check --rule exit-status-lost build.sh
build.sh:4:3 error exit after an error message exits with the message's status, 0: the failure reports success; exit 1 [exit-status-lost]

✗ 1 issue: exit-status-lost 1 (1 file, 0 functions)
$ bash build.sh && echo "deploying"
error: the build failed
deploying
$ bash build.sh; echo "exit status: $?"
error: the build failed
exit status: 0
```

## How to fix it

Give the status: `exit 1`, `return 1`, or a status of your own (`exit 2`
for wrong arguments). When success is meant, say it with `exit 0` and a
message that is not an error.

### Compliant solution

```bash file=build.sh
#!/usr/bin/env bash
if ! false; then
  echo "error: the build failed" >&2
  exit 1
fi
echo "built"
```

```console
$ bashq check --rule exit-status-lost build.sh
✓ No issues (1 file, 0 functions)
$ bash build.sh && echo "deploying"
error: the build failed
$ bash build.sh; echo "exit status: $?"
error: the build failed
exit status: 1
```

The same holds for `return` in a function, and for a `die` helper:

```bash file=die.sh
#!/usr/bin/env bash
die() { echo "$*" >&2; exit; }
die "error: no config file"
```

```console
$ bashq check --rule exit-status-lost die.sh
die.sh:2:24 error exit after an error message exits with the message's status, 0: the failure reports success; exit 1 [exit-status-lost]

✗ 1 issue: exit-status-lost 1 (1 file, 1 function)
$ bash die.sh; echo "exit status: $?"
error: no config file
exit status: 0
$ sed -i 's/exit; }/exit 1; }/' die.sh && bash die.sh; echo "exit status: $?"
error: no config file
exit status: 1
```

## What bashq reports

The finding points at the `exit` or `return` that comes right after a
message, in the same list (`message; exit`, `message && exit`). A message is
a command that writes to standard error and succeeds:

- `echo`, `printf` or `cat` whose standard output goes to stderr (`>&2`,
  `1>&2`, `>/dev/stderr`), by its own redirection or by its block's or its
  function's (`{ …; } >&2`, `die() { …; } >&2`);
- a call to a function of the same file whose last command is such a
  message (`log_error() { echo "ERROR: $*" >&2; }`), or that is called with
  `>&2` (`usage >&2`). A function that ends with its own `exit` or `return`
  is not a message: the jump after its call never runs, or gets its status.

| Jump | Reported when |
| --- | --- |
| `exit`, `return` | the message holds an error word (below) or `usage`; or the jump runs on a failure: in `cmd \|\| { …; }`, in the `then` of `if ! cmd` or the `else` of `if cmd` (`cmd` a command, not a test like `[[ ]]`), in the `*)` branch of a `case`, or in a function named like `die`, `fatal`, `error`, `err`, `fail`, `abort`, `panic`, `bail` or `usage` (`log::fatal`, `print_usage`) |
| `exit 0`, `return 0` | the message holds an error word |

The error words, in any case: `error`, `fail…`, `abort…`, `fatal`, `cannot`,
`can't`, `could not`, `couldn't`, `unable`, `invalid`, `missing`,
`not found`, `denied`, `refused`, `unknown`, `unrecognized`, `unsupported`,
`not supported`, `no such`, `not installed`, `illegal`; not when denied
(`no errors`, `0 failed`, `without error`). They are read in the literal text
of the message, and for a function, in its name and the text it prints.

A `return` at the end of a function is reported too: `redundant-jump` says
to remove it, but without it the function still returns the status of the
message.

## What is not reported

- `cmd || exit`, `cmd || return`: the status is `cmd`'s failure;
- `exit $?`: ShellCheck's SC2320 reports `$?` read after an `echo`;
- a jump after another command, or after a message on standard output:
  `usage; exit` after `-h` is a success on purpose;
- a message that says it is not a failure: `warn…`, `skip…`, `ignor…`,
  `nothing to`, `no need`, `not needed`, even next to an error word
  (`jq not found, skipping`); for a bare jump, also `done`, `finished`,
  `complete`, `success…`, `already`, `up to date`, `info`, `notice` or
  `debug` with no error word;
- a bare jump after a message with no error word, after a test:
  `[[ -f $lock ]] && { echo "another run holds the lock" >&2; exit; }` may
  mean to succeed;
- a `-h|--help)` branch of a `case`, or the code run when a test for `-h` or
  `--help` holds;
- a function that a trap runs: in an `EXIT` trap, a bare `exit` keeps the
  status the script was exiting with.

A failing command before the jump keeps its status, which is why
`cmd || exit` is not reported:

```console
$ bash -c 'false || exit'; echo "exit status: $?"
exit status: 1
```

## Resources

- [Bash manual: `exit`](https://www.gnu.org/software/bash/manual/bash.html#index-exit)
  and [`return`](https://www.gnu.org/software/bash/manual/bash.html#index-return):
  "If n is omitted, the exit status is that of the last command executed."
- [ShellCheck SC2320](https://www.shellcheck.net/wiki/SC2320): `$?` read
  after an `echo`.
