[Documentation](../README.md) › [Rules](README.md) › `option-not-restored`

# option-not-restored

| Reports | Default |
| --- | --- |
| a function changes set or shopt options for its callers | on |

A function changes a shell option with `set` or `shopt` and does not change
it back. Shell options are global: a helper that runs `set +e` to tolerate
one failure turns `errexit` off for its callers and the rest of the script,
which then carries on after errors; one that runs `shopt -s nullglob`
changes what every later glob gives, and `ls *.txt` with no match lists the
whole directory.

```text
lib/net.sh:14:3 warning set +e in net::probe is not undone: errexit stays off for the callers and the rest of the script; add local - before it, restore it before returning, or use a subshell [option-not-restored]
```

| Reported when a function turns it | Options |
| --- | --- |
| off: the strict mode no longer stops the script | `errexit` (`set +e`), `nounset` (`set +u`), `pipefail` (`set +o pipefail`), `errtrace` (`set +E`), `inherit_errexit` (`shopt -u`) |
| on: later commands, globs and tests behave differently | `xtrace` (`set -x`), `verbose` (`set -v`), `noglob` (`set -f`), `allexport` (`set -a`), `noclobber` (`set -C`), `posix` (`set -o posix`); with `shopt -s`: `nullglob`, `failglob`, `dotglob`, `globstar`, `nocaseglob`, `nocasematch`, `lastpipe`, `expand_aliases` |

Any spelling counts (`set +o errexit`, `set +eu`, `shopt -s -o xtrace`), one
finding per `set` or `shopt` command. Not reported: turning the strict mode
on (`set -euo pipefail`), which is what `main` or a set-up function does on
purpose; turning an option back to bash's default (`set +x`,
`shopt -u nullglob`); `extglob`, which only makes more patterns valid.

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

Not reported either:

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

**Fix it.** For `set`, put `local -` first in the function (bash 4.4).
For `shopt`, give the function a subshell for a body if its callers only
read its output, or save the state with `shopt -q` and restore it before
returning.

```bash
probe() {
  local -
  set +e
  curl -fsS --max-time 5 "$1" >/dev/null
  echo "probe: $?"
}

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
