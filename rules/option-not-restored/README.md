[Documentation](../../docs/README.md) › [Rules](../README.md) › `option-not-restored`

# option-not-restored

| Reports | Default |
| --- | --- |
| a function changes set or shopt options for its callers | on |

## Why is this an issue?

A function changes a shell option with `set` or `shopt` and does not change
it back. Shell options are global: a helper that runs `set +e` to tolerate
one failure turns `errexit` off for its callers and the rest of the script,
which then carries on after errors; one that runs `shopt -s nullglob`
changes what every later glob gives, and `ls *.txt` with no match lists the
whole directory.

### Noncompliant code example

`lib/net.sh`:

```bash
net::probe() {
  set +e
  curl -fsS --max-time 5 "$1" >/dev/null
  echo "probe: $?"
}
```

`main.sh`:

```bash
#!/usr/bin/env bash
set -e
source lib/net.sh
net::probe http://127.0.0.1:1/
false
echo "carried on after false"
```

The probe of a closed port fails, as it may (curl exits with 7). But
errexit stayed off after `net::probe` returned: `false` fails, and the
`set -e` script carries on to its `echo`, and exits with status 0.

```text
lib/net.sh:2:3 warning set +e in net::probe is not undone: errexit stays off for the callers and the rest of the script; add local - before it, restore it before returning, or use a subshell [option-not-restored]
```

The same holds for the rest of the strict mode: after a function runs
`set +u`, a script that reads an unset variable carries on; after
`set +o pipefail`, it carries on after `false | true`. And `set -x` turned
on in a function traces what its callers run after it, secrets included:
`curl_token=$token` shows up as `+ curl_token=s3cr3t` on standard error.

`nullglob` left on makes `ls *.txt` list the whole directory, where it
would fail on the pattern: with no `.txt` file, `*.txt` expands to nothing,
and `ls` runs with no argument.

## How to fix it

For `set`, put `local -` first in the function (bash 4.4): it restores the
options of `set` when the function returns. For `shopt`, give the function
a subshell for a body if its callers only read its output, or save the
state with `shopt -q` and restore it before returning.

### Compliant solution

```bash
net::probe() {
  local -
  set +e
  curl -fsS --max-time 5 "$1" >/dev/null
  echo "probe: $?"
}
```

`main.sh` now stops at `false`, with status 1. With `local -`, each option
of the strict mode is back on after the call, and `set -x` stops tracing
when the function returns.

`local -` does not restore the options of `shopt`: after
`f() { local -; shopt -s nullglob; set -f; }`, `noglob` is off again, but
`nullglob` is still on.

The two fixes for `shopt`:

```bash
#!/usr/bin/env bash
count_logs() (
  shopt -s nullglob
  local logs=(*.log)
  echo "${#logs[@]}"
)

compress_logs() {
  local had_nullglob=0 log
  shopt -q nullglob && had_nullglob=1
  shopt -s nullglob
  for log in /var/log/app/*.log; do gzip "$log"; done
  ((had_nullglob)) || shopt -u nullglob
}
```

Both do their work, and both leave `nullglob` as it was, off, for their
callers.

## What bashq reports

| Reported when a function turns it | Options |
| --- | --- |
| off: the strict mode no longer stops the script | `errexit` (`set +e`), `nounset` (`set +u`), `pipefail` (`set +o pipefail`), `errtrace` (`set +E`), `inherit_errexit` (`shopt -u`) |
| on: later commands, globs and tests behave differently | `xtrace` (`set -x`), `verbose` (`set -v`), `noglob` (`set -f`), `allexport` (`set -a`), `noclobber` (`set -C`), `posix` (`set -o posix`); with `shopt -s`: `nullglob`, `failglob`, `dotglob`, `globstar`, `nocaseglob`, `nocasematch`, `lastpipe`, `expand_aliases` |

Any spelling counts (`set +o errexit`, `set +eu`, `shopt -s -o xtrace`), one
finding per `set` or `shopt` command.

A change is undone, and not reported, when the function after it:

- turns the option back, in any spelling, even under a condition:
  `set -e` after `set +e`, `shopt -u nullglob` after `shopt -s nullglob`;
- restores a saved state bashq cannot read: `eval "$saved"`, `set -$flags`,
  `shopt "$flag" nullglob`, `$restore` alone as a command;
- calls a function of the same file that turns it back;
- or sets a `trap … RETURN` that does one of these.

`local -` before a `set` (bash 4.4) restores the options of `set` when the
function returns; it does not restore those of `shopt`. A change back to
the opposite of an earlier change of the same function is a restore too:
`set +x` to hide a secret, then `set -x`. For an option turned off, only
when the file does not turn it on at its top level: there it is known to be
on, and turning it off leaks.

## What is not reported

- turning the strict mode on (`set -euo pipefail`), which is what `main` or
  a set-up function does on purpose; turning an option back to bash's
  default (`set +x`, `shopt -u nullglob`); `extglob`, which only makes more
  patterns valid;
- code that cannot leak: the top level (script-wide by design); a subshell,
  `( … )`, `$( … )`, a stage of a pipeline, `&`; a function whose body is a
  subshell, `f() ( … )`; a function that the file only calls in a subshell
  (`logs=$(list_logs)`); a function that ends with `exit` or with
  `exec` of a command and has no `return`; a trap handler
  (`trap cleanup EXIT`);
- changes made for the whole script: everything in `main`, `*_main` and
  `*::main`; the options turned on by a set-up function, `init` or `setup`
  (`*_init`, `*::setup`…) or one that turns the strict mode on; an option
  of the command line, in a `case` of options (`-x|--trace) set -x ;;`) or
  a `while getopts` loop; `set -x` or `set -v` under a condition
  (`[[ $DEBUG ]] && set -x`); a change that is the last thing the function
  does (`debug_on() { set -x; }`): after it, only other changes, tests in
  front of changes, constant assignments, `trap`, `return` or `exit`;
- changes that change nothing: an option turned off in a script (a file
  with a shebang) that turns it on nowhere, in its shebang or any `set` or
  `shopt`, and sources no file; an option turned on that the top level of
  the file turns on already;
- in a bashx test file (`*.test.sh`), the `test_*` functions and the hooks
  `before_all`, `before_each` and `after_each`: each case runs in a
  subshell of its own.

A function the file only calls in a subshell leaves `nullglob` off for the
script:

```bash
#!/usr/bin/env bash
list_logs() {
  shopt -s nullglob
  echo *.log
}
logs=$(list_logs)
shopt -q nullglob || echo "nullglob still off"
```

A bashx test file, whose second case finds the options of the first one
undone, and passes:

```bash
#!/usr/bin/env bash
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
test_turns_errexit_off() { set +e; shopt -s nullglob; }
test_finds_errexit_on() {
  [[ $- == *e* ]] || exit 1
  ! shopt -q nullglob || exit 1
}
```

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
- [Bash manual: The Shopt Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Shopt-Builtin)
- [Bash manual: `local`](https://www.gnu.org/software/bash/manual/bash.html#index-local):
  "If name is ‘-’, the set of shell options is made local to the function in
  which local is invoked".
