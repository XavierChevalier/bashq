[Documentation](README.md) › Rules

# Rules

`bashq check` applies these rules. `bashq rules` lists them with the
settings in force (defaults, then [`.bashq.yaml`](configuration.md)).

| Rule | Default | Reports |
| --- | --- | --- |
| **Measures of a function, and of the code outside functions** | | |
| [`cognitive-complexity`](#cognitive-complexity) | on, max 15 | a function is hard to understand: too many branches, nested too deep |
| [`cyclomatic-complexity`](#cyclomatic-complexity) | off, max 20 | a function has too many paths to test |
| [`function-length`](#function-length) | on, max 70 | a function is too long to fit on a screen |
| [`nesting-depth`](#nesting-depth) | on, max 4 | control structures are nested too deep |
| [`condition-complexity`](#condition-complexity) | on, max 3 | a condition chains too many && and \|\| |
| [`function-parameters`](#function-parameters) | on, max 5 | a function takes too many positional parameters |
| **Measures of a file** | | |
| [`file-length`](#file-length) | on, max 1000 | a file is too long |
| [`functions-per-file`](#functions-per-file) | on, max 30 | a file defines too many functions |
| [`line-length`](#line-length) | on, max 100 | a line is too wide to read without scrolling |
| **Practices** | | |
| [`unbounded-loop`](#unbounded-loop) | on | a loop has no upper bound: while true, while : |
| [`missing-local`](#missing-local) | on | a function assigns a variable without local: it leaks out |
| [`strict-mode`](#strict-mode) | on | a script does not set -euo pipefail |
| [`function-naming`](#function-naming) | on, pattern | a function name does not follow the naming convention |
| [`function-comment`](#function-comment) | on, max 20 | a long function has no comment above it |
| [`commented-code`](#commented-code) | on | a comment holds code: delete it, version control keeps it |
| [`todo-comment`](#todo-comment) | off, note | a TODO, FIXME, XXX or HACK comment |
| **Security** | | |
| [`dynamic-code`](#dynamic-code) | on | eval or sh -c runs a string built at run time |
| [`remote-code`](#remote-code) | on, error | code downloaded and run at once: curl \| bash |
| [`hardcoded-tmp`](#hardcoded-tmp) | on | a fixed path in /tmp, which any user can create first |
| [`hardcoded-secret`](#hardcoded-secret) | on, error | a password, token or key written in the code |
| **Complexity and size** | | |
| [`too-many-returns`](#too-many-returns) | on, max 5 | a function has too many return and exit |
| [`case-too-many-branches`](#case-too-many-branches) | on, max 30 | a case has too many branches |
| [`case-branch-length`](#case-branch-length) | on, max 10 | a branch of a case is too long |
| [`nested-case`](#nested-case) | on | a case inside a case |
| [`nested-ternary`](#nested-ternary) | on | a ?: inside a ?: |
| [`pipeline-length`](#pipeline-length) | on, max 5 | a pipeline has too many stages |
| [`substitution-depth`](#substitution-depth) | on, max 2 | command substitutions nested too deep |
| [`embedded-program-length`](#embedded-program-length) | on, max 20 | an awk, sed, jq or python program inside the script is too long |
| [`global-variables`](#global-variables) | on, max 20 | a file has too many global variables |
| [`file-complexity`](#file-complexity) | on, max 200 | the cognitive complexity of a whole file is too high |
| [`heredoc-length`](#heredoc-length) | on, max 50 | a heredoc is too long: make it a template file |
| **Dead and useless code** | | |
| [`unused-function`](#unused-function) | on | a function is never called, in any file |
| [`argument-count-mismatch`](#argument-count-mismatch) | on | a call passes more or fewer arguments than the function reads |
| [`dead-store`](#dead-store) | on | a value is assigned, then overwritten before it is read |
| [`empty-function`](#empty-function) | on | a function does nothing |
| [`empty-block`](#empty-block) | on | a then, else, loop body or case branch does nothing |
| [`redundant-jump`](#redundant-jump) | on, note | a return or continue that changes nothing |
| [`else-after-return`](#else-after-return) | on, note | an else after a branch that returns or exits |
| [`duplicate-function`](#duplicate-function) | on | a function is defined twice: the last one wins |
| [`identical-functions`](#identical-functions) | on | two functions have the same body |
| [`loop-runs-once`](#loop-runs-once) | on | a loop always stops in its first iteration |
| **Logic** | | |
| [`identical-branches`](#identical-branches) | on | two branches of an if or a case do the same thing |
| [`duplicate-condition`](#duplicate-condition) | on | an if and elif chain tests the same condition twice |
| [`identical-operands`](#identical-operands) | on | both sides of an operator are the same |
| [`collapsible-if`](#collapsible-if) | on, note | an if holds only another if: join their conditions |
| [`case-without-default`](#case-without-default) | on | a case on an argument has no *) branch |
| [`self-assignment`](#self-assignment) | on | a variable is assigned its own value |
| [`boolean-literal`](#boolean-literal) | on | a condition tests the words true or false |
| [`inverted-condition`](#inverted-condition) | on, note | a negated comparison that has an opposite operator |
| [`constant-condition`](#constant-condition) | on | a condition is always true or always false |
| [`infinite-recursion`](#infinite-recursion) | on, error | a function calls itself with no condition |
| [`shadowed-variable`](#shadowed-variable) | on | a local hides a global from the functions it calls |
| [`loop-variable-modified`](#loop-variable-modified) | on | a for loop variable is assigned in the loop |
| [`arithmetic-errexit`](#arithmetic-errexit) | on, error | (( … )) stops a set -e script when its value is 0 |
| [`missing-double-dash`](#missing-double-dash) | on | a variable passed as a file to rm, cp, mv… without -- |
| [`glob-without-nullglob`](#glob-without-nullglob) | on | a loop over a glob runs once on the pattern when nothing matches |
| [`read-without-ifs`](#read-without-ifs) | on | while read without IFS= trims the lines |
| [`error-to-stdout`](#error-to-stdout) | on | an error message is written to standard output |
| [`ifs-not-restored`](#ifs-not-restored) | on | IFS is changed for the whole script |
| [`curl-without-fail`](#curl-without-fail) | on | curl without --fail: an HTTP error passes |
| [`exit-status-lost`](#exit-status-lost) | on, error | an exit or return after a failure reports success: exit with no status, exit 0 |
| [`short-circuit-at-end`](#short-circuit-at-end) | on | a function or a script ends with test && command: it fails when the test is false |
| [`exit-in-subshell`](#exit-in-subshell) | on | exit or return in a pipeline, ( … ) or $( … ) only leaves the subshell |
| [`readonly-in-function`](#readonly-in-function) | on | readonly in a function makes a global constant: the second call fails |
| [`function-shadows-builtin`](#function-shadows-builtin) | on | a function is named like a builtin or a keyword: test, cd, echo |
| **Reliability** | | |
| [`network-timeout`](#network-timeout) | on | a network command has no timeout |
| [`tmp-without-cleanup`](#tmp-without-cleanup) | on | a temporary file with no trap to remove it |
| [`background-not-waited`](#background-not-waited) | on | a command runs in the background and is never waited for |
| [`wait-without-status`](#wait-without-status) | on | the status of a background command is never checked |
| [`library-side-effects`](#library-side-effects) | on | a library runs code, sets options or changes directory when sourced |
| [`exit-in-library`](#exit-in-library) | on | a library function exits the script that sourced it |
| [`pushd-without-popd`](#pushd-without-popd) | on | a pushd without popd in the same function |
| [`missing-arg-check`](#missing-arg-check) | on | a function reads $1 without checking it was given |
| [`bash-version`](#bash-version) | on, target 3.2 | a feature newer than the bash version targeted |
| [`missing-usage`](#missing-usage) | on | a script takes arguments and has no usage |
| [`retry-without-backoff`](#retry-without-backoff) | on, note | a retry loop waits the same time between tries |
| [`trap-overwritten`](#trap-overwritten) | on | a trap replaces an earlier trap on the same signal: the first never runs |
| [`signal-trap-without-exit`](#signal-trap-without-exit) | on | an INT or TERM trap does not exit: the script goes on after Ctrl-C |
| [`exit-trap-status`](#exit-trap-status) | on | an EXIT trap exits with a status of its own: the script's failure is lost |
| [`err-trap-without-errtrace`](#err-trap-without-errtrace) | on | trap … ERR without set -E: it does not fire in functions |
| [`pipefail-sigpipe`](#pipefail-sigpipe) | on | under pipefail, grep -q or head stops reading and fails the pipeline |
| [`polling-without-timeout`](#polling-without-timeout) | on | a loop waits for a condition with no count and no deadline |
| [`getopts-optind`](#getopts-optind) | on | getopts in a function without local OPTIND: the next call parses nothing |
| [`getopts-without-shift`](#getopts-without-shift) | on | the operands are read after getopts without shift $((OPTIND - 1)) |
| [`option-not-restored`](#option-not-restored) | on | a function changes set or shopt options for its callers |
| [`interactive-command`](#interactive-command) | on | a command waits for an answer or a terminal: apt-get without -y, docker -it |
| [`undefined-function`](#undefined-function) | on | a function is called that no file defines |
| [`source-not-found`](#source-not-found) | on | a file sourced from the script's directory does not exist |
| [`dollar-zero-path`](#dollar-zero-path) | on | the script's directory taken from $0, wrong when the file is sourced |
| **Security: network, secrets, host and packages** | | |
| [`tls-verification-disabled`](#tls-verification-disabled) | on, error | TLS certificates are not checked: curl -k, wget --no-check-certificate |
| [`host-key-verification-disabled`](#host-key-verification-disabled) | on, error | SSH host keys are not checked: StrictHostKeyChecking=no |
| [`clear-text-protocol`](#clear-text-protocol) | on | a download or clone over http, ftp or telnet |
| [`remote-dynamic-code`](#remote-dynamic-code) | on | a string built at run time runs on another host or user: ssh host "$cmd" |
| [`permissive-permissions`](#permissive-permissions) | on | a file or directory any user can write: chmod 777, umask 000 |
| [`secret-on-command-line`](#secret-on-command-line) | on, error | a secret passed as an argument, visible in ps |
| [`secret-echoed`](#secret-echoed) | on | a secret is printed or logged |
| [`secret-read-visible`](#secret-read-visible) | on | a password is read without read -s |
| [`xtrace-with-secrets`](#xtrace-with-secrets) | on | set -x prints the secrets the script handles |
| [`weak-hash`](#weak-hash) | on | md5 or sha1 checks the integrity of a file |
| [`weak-cipher`](#weak-cipher) | on, error | openssl encrypts with a broken cipher |
| [`insecure-random`](#insecure-random) | on | $RANDOM makes a password, token or file name |
| [`unsafe-mktemp`](#unsafe-mktemp) | on | mktemp -u gives a name, not a file |
| [`relative-path-entry`](#relative-path-entry) | on | PATH has a relative or empty entry |
| [`source-from-untrusted`](#source-from-untrusted) | on | a file in /tmp or the current directory is sourced |
| [`archive-extraction`](#archive-extraction) | on | an archive is extracted with absolute paths or unchecked |
| [`unauthenticated-packages`](#unauthenticated-packages) | on, error | packages installed without checking their signature |
| [`unpinned-dependency`](#unpinned-dependency) | on | a package installed without a version |
| [`npm-install-scripts`](#npm-install-scripts) | on | npm install runs the install scripts of every dependency |
| [`docker-privileged`](#docker-privileged) | on | a container with root access to the host |
| [`hardcoded-ip`](#hardcoded-ip) | on | an IP address written in the code |
| [`hardcoded-uri`](#hardcoded-uri) | on, note | the same URL written twice in a file: make it a constant |
| [`sudo-in-script`](#sudo-in-script) | on | sudo in the middle of a script |
| [`arithmetic-injection`](#arithmetic-injection) | on | an argument evaluated as arithmetic unchecked: a[$(cmd)] runs cmd |
| [`download-without-checksum`](#download-without-checksum) | on | a downloaded file is run or installed without a checksum or signature check |
| **Style and conventions** | | |
| [`variable-naming`](#variable-naming) | on, pattern | a local variable name does not follow the naming convention |
| [`constant-naming`](#constant-naming) | on, pattern | a readonly or exported name does not follow the naming convention |
| [`missing-readonly`](#missing-readonly) | on, note | a global assigned once and never changed is not readonly |
| [`main-function`](#main-function) | on, max 50 | a long script runs its code without a main function |
| [`functions-first`](#functions-first) | on, note | a function is defined after code that runs |
| [`function-keyword`](#function-keyword) | on, note | function declarations mix function f, f() and function f() |
| [`file-comment`](#file-comment) | on | a file has no comment at the top saying what it is |
| [`function-comment-sections`](#function-comment-sections) | on, note | a function comment does not describe the arguments the function reads |
| [`todo-format`](#todo-format) | on, pattern, note | a TODO without an owner: TODO(name) |
| [`formatting`](#formatting) | on, indent 2, note | the code is not formatted like shfmt formats it |
| [`indentation`](#indentation) | on, indent 2, note | a line is not indented with the configured width |
| [`trailing-whitespace`](#trailing-whitespace) | on, note | a line ends with blanks |
| [`final-newline`](#final-newline) | on, note | a file does not end with a line feed |
| [`then-do-same-line`](#then-do-same-line) | on, note | then or do alone on its line |
| [`one-statement-per-line`](#one-statement-per-line) | on, note | several commands on one line, separated by ; |
| [`braced-variables`](#braced-variables) | off, note | an expansion without braces: $var instead of ${var} |
| [`test-brackets`](#test-brackets) | on, note | [ … ] or test in a bash script instead of [[ … ]] |
| [`alias-in-script`](#alias-in-script) | on | an alias in a script: use a function |
| [`string-as-array`](#string-as-array) | on | a list of words in a string, split unquoted: use an array |
| [`duplicated-string`](#duplicated-string) | on, max 2, note | the same string written several times: make it a constant |
| [`magic-number`](#magic-number) | on, note | a number with no name |
| [`file-extension`](#file-extension) | on, note | an executable script ends in .sh or .bash |
| [`shebang-style`](#shebang-style) | on, note | the scripts of a project mix shebangs |
| [`setuid`](#setuid) | on, error | a script with the setuid or setgid bit |
| **Copies, ShellCheck, and the checks of the check itself** | | |
| [`duplication`](#duplication) | on | a block of code is a copy of another one |
| [`shellcheck`](#shellcheck) | on when installed | ShellCheck findings, one rule per SC code |
| [`parse-error`](#parse-error) | always | a file is not valid bash |
| [`baseline-stale`](#baseline-stale) | always, with a baseline | a baseline row tolerates more than the code needs: lower it |
| [`disable-directive`](#disable-directive) | always | a bashq-disable comment with no reason, an unknown rule, or nothing to turn off |

A rule with a max reports a value **over** it: a function at exactly 15
passes `cognitive-complexity`, a line of exactly 100 characters passes
`line-length`.

## cognitive-complexity

A function's [cognitive complexity](metrics.md#cognitive-complexity) is over
the max. The default, 15, is SonarQube's usual threshold.

The code outside functions is held to the same max, as `(top level)`: a
script with no function at all is not exempt. Its finding is on the line of
its first `if`, loop or operator that costs something.

```text
deploy.sh:15 warning deploy::main has a cognitive complexity of 19 (max 15) [cognitive-complexity]
```

**Fix it.** Run `bashq explain <file>:<function>` and look for the biggest
increments. They are the deepest structures:

- return early instead of nesting: `[[ -f $f ]] || continue` rather than
  `if [[ -f $f ]]; then …; fi` around the whole loop body;
- move a nested loop or a `case` branch into a function of its own;
- replace an `if`/`elif` ladder on one value with a `case`, which costs 1
  in total.

## cyclomatic-complexity

A function's [cyclomatic complexity](metrics.md#cyclomatic-complexity) is
over the max, the code outside functions included. Off by default:
cognitive complexity says more about readability. Turn it on when you want a bound on the test cases a function
needs:

```yaml
rules:
  cyclomatic-complexity: {enabled: true, max: 10}
```

## function-length

A function is longer than the max, in lines, from its name to its closing
brace. The default of 70 lines is a screen, as in
[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md).

**Fix it.** Split along the comments: a comment that announces a step
("# Upload the archive") is usually the name of a function waiting to be
extracted.

## nesting-depth

A function opens more than the max control structures inside each other.
The line reported is the structure that goes over. The default of 4 allows a
loop in a loop in an `if` in a `case`. The code outside functions is held to
the same max, as `(top level)`.

**Fix it.** As for cognitive complexity: early returns, and inner loops in
functions of their own.

## condition-complexity

A condition holds more `&&` and `||` than the max (default 3, SonarQube's).

```text
check.sh:31:5 warning condition has 5 logical operators (max 3) [condition-complexity]
```

What counts as one condition:

- the condition of an `if`, `elif`, `while` or `until`: the `&&` and `||`
  between its commands, plus those inside its `[[ … ]]`, `(( … ))` and
  `[ … -a … -o … ]`. `if [[ a && b ]] && c; then` has 2;
- every other `[[ … ]]` and `(( … ))`, on its own.

A chain of commands outside a condition, `mkdir -p d && cd d && make`, is
not a condition: it runs steps, and the cognitive complexity counts it.

`condition-complexity` is a measure rule: a baseline row holds the most
operators tolerated in one condition of the function.

**Fix it.** Name the parts: `local is_release=false; [[ … ]] && is_release=true`,
or move the test into a function, `if is_deployable "$host"; then`.

## function-parameters

A function reads a positional parameter higher than the max (default 5):
`$6`, `${10}`. A caller has to pass them all, in order, with no name to say
which is which.

```text
lib.sh:12 warning backup::run takes 7 positional parameters (max 5) [function-parameters]
```

The value is the highest `$N` the function reads, in its body or in a
`$( … )` in it, but not in the functions it declares, which count for
themselves. `$0`, `$@`, `$*` and `$#` are not parameters. The code outside
functions reads the script's arguments and is not checked.

**Fix it.** Take options (`--host`, `--retries`), parsed with `getopts` or a
`case`, or pass an array name (`local -n hosts=$1`).

## file-length

A file has more lines than the max (default 1000, as in SonarQube).

**Fix it.** Split the file into libraries that the script `source`s.

## functions-per-file

A file defines more functions than the max (default 30). Nested functions
count. The finding is on line 1, for the whole file.

**Fix it.** Group the functions by what they work on, one library per
group: `lib/net.sh`, `lib/fs.sh`.

## line-length

A line is wider than the max, in characters (Unicode characters, not
bytes; a tab counts 1). The default of 100 is
[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)'s:
a line you can read without scrolling, and two files side by side on one
screen. Each long line is a finding, attributed to the function it is in.

```text
deploy.sh:31:101 warning line is 117 characters long (max 100) [line-length]
```

Unlike the other measures, width is read on the text: every line counts,
comments, strings and heredoc bodies included, since a reader has to scroll
them all the same. Where long lines are the point (generated files,
templates, a heredoc that must stay as it is), exclude the paths:

```yaml
rules:
  line-length:
    exclude: ["templates", "*.generated.sh"]
```

`line-length` is a [count rule](baseline.md) with a max: a baseline row
holds the number of long lines tolerated in a function, not the widest one.
A row keyed on the widest line would let a function gain long lines as long
as each stays under the widest, and the ratchet would only notice when that
one line is shortened. A count fails on every new long line, and turns stale
as soon as one is fixed.

**Fix it.** Break the command at its arguments with `\`, one option per
line; move a long pipeline's stages to their own lines after `|`; give a
long string a variable, or build it with `printf`.

## unbounded-loop

A `while` or `until` loop whose condition is a constant that never ends it:
only a `break`, a `return` or an `exit` inside gets out.

```text
deploy.sh:40:3 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]
```

The conditions reported are one command among `true`, `:`, `false` and
`(( n ))` with a number, negated with `!` or not, that keeps the loop
running: `while true`, `while :`, `while (( 1 ))`, `until false`,
`while ! false`. They are read on the syntax tree, so the same words in a
string, a heredoc or a comment are not loops. A condition that can change,
such as `while read -r line` or `while [[ $i -lt 3 ]]`, is a bound and is
not reported.

[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)
puts a limit on everything: a loop that waits for a service, polls a job or
retries a download needs a number of tries or a deadline, or it hangs a
deploy forever the day the service does not come back. Every such loop is
reported, even one with a counter and a `break` inside: the bound belongs in
the condition, where a reader sees it. A daemon's main loop, unbounded on
purpose, goes in the [baseline](baseline.md) or the rule's `exclude`.

**Fix it.** Put the bound in the condition:

```bash
# Before
while true; do
  curl -fsS "$url" && break
  sleep 2
done

# After: 30 tries, then a clear error
tries=0
until curl -fsS "$url"; do
  tries=$((tries + 1))
  ((tries < 30)) || { echo "gave up on $url" >&2; return 1; }
  sleep 2
done
```

## missing-local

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

## strict-mode

A script does not stop on errors: it does not turn on `errexit`
(`set -e`), `nounset` (`set -u`) and, in bash, ksh and zsh, `pipefail`.
Without them a failed command, an unset variable or a failure on the left
of a pipe goes unnoticed, and the script carries on with what is left.

```text
backup.sh:1 warning script does not set nounset, pipefail: an error does not stop it; start it with set -euo pipefail [strict-mode]
```

A script is a file with a shebang (`#!`). A file without one is a library,
sourced by scripts whose options it inherits, and is not checked. The
options count when the shebang passes them (`#!/bin/bash -eu`,
`#!/usr/bin/env -S bash -euo pipefail`; they apply only when the script
runs as a program, `./backup.sh`: `bash backup.sh` reads the shebang as a
comment) or when a `set` at the top level of the file turns them on, in
any spelling: `set -euo pipefail`,
`set -e -u -o pipefail`, `set -o errexit -o nounset`, over one or several
lines. A later `set +u` turns one off again. A `set` inside a function
(`main`) does not count: bashq cannot tell whether it runs first.

**Fix it.** Put `set -euo pipefail` (`set -eu` in sh) right after the
shebang.

## function-naming

A function name does not match the convention: by default,
`^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$`, lowercase words separated by
`_`, with optional `::` namespaces, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-names).

```text
lib.sh:3 warning function name fetchAll does not match ^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$ [function-naming]
```

Set your own convention with `pattern`, a [Go regular
expression](https://pkg.go.dev/regexp/syntax) the whole name must match:

```yaml
rules:
  function-naming:
    pattern: '^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$'   # lib.fetch_all
```

## function-comment

A function longer than the max (default 20 lines) has no comment right
above it. Below 20 lines a good name is often enough; above, a reader needs
to know what the function does, what it takes and what it prints or returns
without reading it all, as
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-comments)
asks.

```text
sync.sh:12 warning sync::all is 32 lines long and has no comment above it: say what it does, its arguments and what it prints or returns (max 20) [function-comment]
```

The comment must be on the lines right above the function, with no blank
line in between. ShellCheck directives (`# shellcheck disable=…`) do not
count as a comment, but a comment above them does.

**Fix it.**

```bash
# Uploads <version> to every host, then switches them to it.
# Arguments: [-n] <version> <host>...; -n prints instead.
# Returns 1 when an upload fails, 2 on bad usage.
deploy::main() {
```

## commented-code

A block of comment lines holds code. Commented-out code rots: nobody knows
whether it still works, or why it was turned off. Version control keeps the
old code; delete it.

```text
cleanup.sh:40 warning commented-out code: delete it, version control keeps it [commented-code]
```

Most English sentences are valid bash, a command and its arguments, so a
comment is code only when it parses and holds something prose does not:

- an assignment (`# retries=3`), a declaration with a value
  (`# export PATH=…`);
- a compound command (`# if [[ -n $x ]]; then`, `# for f in *; do`), a test
  (`# [[ -f $f ]] || exit`), a function header (`# old_main() {`), a keyword
  alone (`# fi`, `# done`);
- a pipe or a list where one side is code, or both are commands bashq knows
  (`# cat file | sort`, `# make && make install`);
- a command bashq knows (`echo`, `rm`, `git`, `curl`… or a function of the
  file) with an option, an expansion, a `"string"` or a redirection
  (`# rm -rf "$dir"`, `# echo "$x"`).

Prose is not reported: a sentence (a capital, then a full stop), a usage
line with `<placeholders>`, a phrase in parentheses, a table drawn with
`|`, a known command with plain words (`# cd into the build directory`).
Trailing comments, the shebang and directives (`shellcheck`, `vim:`) are
never code. A block is reported once, on its first line of code.

**Fix it.** Delete the code. If it documents how to call something, say so
in prose, or write it as an example: `# Example: deploy.sh -n 1.2 web1`.

## todo-comment

A comment holds `TODO`, `FIXME`, `XXX` or `HACK`, as a word. Off by
default, with severity `note`: turn it on to see the work left, or to
forbid new markers with a baseline.

```yaml
rules:
  todo-comment: {enabled: true}
```

**Fix it.** Do the work, or open an issue and link it from the comment.

## dynamic-code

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

## remote-code

Code is downloaded and run in one go, without being read or checked:

- `curl … | bash`, `wget -O- … | sudo sh -s -- --yes`, through other
  stages too (`curl … | tee log | bash`), or into an interpreter reading
  its standard input (`| python3 -`);
- `bash <(curl …)`, `bash < <(curl …)`, `source <(curl …)`,
  `. <(wget -O- …)`;
- `eval "$(curl …)"`, `sh -c "$(curl …)"`.

```text
install.sh:8 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
```

A compromised or spoofed server, or a download cut halfway, runs on your
machine with your rights, often root. The severity is `error`.

Downloading to a file and running that file is not reported, nor is
`curl … | jq`, `curl … | python3 -m json.tool`, or `| bash -c '…'`, which
does not run its input.

**Fix it.**

```bash
curl -fsSLo install.sh "https://example.com/install-${version}.sh"
echo "${expected_sha256}  install.sh" | sha256sum -c - || exit 1
bash install.sh
```

The `|| exit 1` stops the script on a wrong checksum even without
`set -e`.

## hardcoded-tmp

A path inside `/tmp`, `/var/tmp` or `/dev/shm` is written in the code:
`/tmp/app.log`, `"/tmp/build-$$"`. Every user can write there: another one
can create the file first, as a link to one of your files that the script
then overwrites, or as a file of theirs that it then reads. (Linux's
`fs.protected_symlinks` and `fs.protected_regular`, on in most
distributions, refuse to follow such a link or to write to such a file:
the script then fails instead.) Two runs at once also share it.

```text
release.sh:5:9 warning /tmp/release.lock is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
```

Arguments, assignments and redirections are checked. Not reported: the
directories themselves (`cd /tmp`, `mktemp -p /tmp`), `mktemp`'s templates
(`mktemp /tmp/app.XXXXXX`), the default of an expansion
(`${TMPDIR:-/tmp}`), paths built from a variable (`"$tmp/out"`), and
heredoc bodies, which are text.

**Fix it.**

```bash
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT
echo x >"${tmp}/out.log"
```

## hardcoded-secret

A secret is written in the code. Anyone who can read the script, its
history or its CI logs has it, and changing it means changing the code.
The severity is `error`.

```text
db.sh:4 error DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
```

Reported, one finding per line:

- an assignment of a literal to a variable whose name ends in `PASSWORD`,
  `PASSPHRASE`, `SECRET`, `TOKEN`, `API_KEY`, `ACCESS_KEY`, `SECRET_KEY`,
  `PRIVATE_KEY`, `CLIENT_SECRET` or `CREDENTIALS`, in any case, through
  `local`, `export` and `declare` too;
- a literal given to an option of that name: `--password=hunter2`,
  `--token=…`;
- anywhere, heredoc bodies and comments included, a value with the format
  of a known credential: AWS access keys, GitHub, GitLab and Slack tokens,
  Google API, Stripe and Anthropic keys, private keys
  (`-----BEGIN … PRIVATE KEY-----`), and passwords in URLs
  (`https://user:password@host`).

A value with an expansion comes from elsewhere and is not reported:
`TOKEN="$(vault read …)"`, `PASSWORD="${PASSWORD:?}"`, `--password="$pw"`.
Nor are empty values, names that only start like a secret (`TOKEN_FILE`,
`PASSWORD_URL`), or `passwd`, which is `/etc/passwd` far more often than a
password.

**Fix it.** Read the secret from the environment (`: "${DB_PASSWORD:?set
DB_PASSWORD}"`), a file outside the repository, or a secret store, and
revoke the one that was committed: it stays in the history.

## too-many-returns

A function has more `return` and `exit` statements than the max (default
5). Each one is a way out a reader has to keep in mind, and a place where
the cleanup at the end of the function is skipped.

```text
lib.sh:12 warning install::run has 7 return and exit statements (max 5) [too-many-returns]
```

Every `return` and `exit` in the body counts, in guards (`|| return 1`)
too, but not those of the functions it declares, which count for
themselves. The code outside functions is not checked.

**Fix it.** Validate the arguments once at the top, move the steps that
each fail in their own way to functions, and let `set -e` stop the script
where a check only re-raises an error.

## case-too-many-branches

A `case` has more branches than the max (default 30, SonarQube's). One
branch is one pattern list: `a|b|c)` is one branch.

```text
cli.sh:40:3 warning case has 34 branches (max 30) [case-too-many-branches]
```

**Fix it.** Dispatch to functions named after the values (`"cmd::$1"`
after checking `declare -F "cmd::$1"`), or split the values into groups,
each handled by a `case` in its own function.

## case-branch-length

A branch of a `case` is longer than the max (default 10 lines), from its
pattern to its `;;` (or to its last command when it has none).

```text
cli.sh:52:3 warning case branch deploy) is 18 lines long (max 10) [case-branch-length]
```

**Fix it.** Move the body of the branch to a function, so that the `case`
reads as a table of what each value does: `deploy) cmd::deploy "$@" ;;`.

## nested-case

A `case` sits in a branch of another `case`, directly or in a `$( … )`.
Each inner `case` is reported once. A `case` in a function declared inside
a branch is that function's, and is not reported.

```text
cli.sh:61:7 warning case inside a case: move the inner one to a function [nested-case]
```

**Fix it.** Move the inner `case` to a function named after what it
decides.

## nested-ternary

A `?:` sits inside another one, in its condition or in either of its
values: `(( x = a ? b ? 1 : 2 : 3 ))`, `$(( a ? 1 : b ? 2 : 3 ))`. Each
inner `?:` is reported once.

```text
calc.sh:8:15 warning nested ?: operators: use an if [nested-ternary]
```

**Fix it.** Use an `if` / `elif`, or a `case`.

## pipeline-length

A pipeline has more stages than the max (default 5). `|&` counts like `|`.
A pipeline in a `$( … )` is measured on its own.

```text
report.sh:14:3 warning pipeline has 7 stages: name the steps with functions, or do the work in one awk (max 5) [pipeline-length]
```

Long pipelines are hard to debug: an error in the middle is lost (unless
`pipefail` is set), and no step has a name.

**Fix it.** Give the steps names (`extract_urls | count_by_host | top 10`,
each a function), or do the filtering, counting and sorting in one `awk`.

## substitution-depth

Command and process substitutions nest deeper than the max (default 2):
`$(dirname $(cd $(dirname "$1") && pwd))` is 3 deep. Backticks count like
`$( … )`. The finding is on the outermost substitution, with the depth of
its deepest branch; substitutions side by side do not add up.

```text
setup.sh:18:12 warning command substitutions nested 3 deep: give the inner results a name (max 2) [substitution-depth]
```

**Fix it.** Give the inner results a name, one per line:

```bash
dir="$(dirname "$1")"
dir="$(cd "${dir}" && pwd -P)"
root="$(dirname "${dir}")"
```

## embedded-program-length

A program in another language, written inside the script, is longer than
the max (default 20 lines):

- the program of `awk` (and `gawk`, `mawk`, `nawk`), `sed` and `jq`;
- the code given to `perl -e` / `-E`, `python -c`, `ruby -e`, `node -e`,
  `php -r`;
- a heredoc that `python`, `perl`, `ruby`, `node` or `php` reads as its
  program (`python3 - <<'EOF'`).

```text
stats.sh:30:3 warning awk program is 34 lines long: move it to a file of its own (max 20) [embedded-program-length]
```

A program read from a file (`awk -f prog.awk`, `jq -f filter.jq`,
`python3 tool.py`) is not reported, nor a module (`python3 -m json.tool`).
Inside a script, such a program has no syntax highlighting, no linter and
no tests, and its quoting mixes with the shell's.

**Fix it.** Move the program to a file next to the script (`stats.awk`) and
run it with `awk -f "$(dirname "${BASH_SOURCE[0]}")/stats.awk"`, or rewrite
the script in that language.

## global-variables

A file has more global variables than the max (default 20). The finding is
on line 1, for the whole file.

A global is a name assigned outside functions (a plain assignment,
`declare`, `typeset`, `export`, a `for` variable), or declared with
`declare -g` in a function; each name counts once. Names made `readonly`
anywhere in the file (`readonly A=1`, `declare -r`) are constants, not
state, and do not count. Neither do assignments in a subshell (`( … )`,
`$( … )`) nor prefix assignments (`LC_ALL=C sort`), which do not last.

```text
release.sh:1 warning file has 26 global variables: pass values as arguments, or make the constants readonly (max 20) [global-variables]
```

Every function can read and change a global, so each one is state that
the whole file shares.

**Fix it.** Make the constants `readonly`, pass values to functions as
arguments, and keep the state a function needs in its `local` variables.

## file-complexity

The [cognitive complexity](metrics.md#cognitive-complexity) of a whole
file, its functions and its top level added up, is over the max (default
200). The finding is on line 1, for the whole file.

```text
tool.sh:1 warning file has a cognitive complexity of 240 in total: split it into libraries (max 200) [file-complexity]
```

Every function can be under `cognitive-complexity`'s max and the file still
be too much to hold in mind.

**Fix it.** Split the file into libraries by topic, sourced by the script.

## heredoc-length

The body of a heredoc is longer than the max (default 50 lines). The
finding is on the `<<`. A heredoc an interpreter reads as its program is
[`embedded-program-length`](#embedded-program-length)'s, not this rule's.
A here-string (`<<<`) is not a heredoc.

```text
render.sh:22:7 warning heredoc is 80 lines long: move it to a template file (max 50) [heredoc-length]
```

**Fix it.** Move the text to a template file next to the script, and fill
it with `envsubst` or `sed`.

## unused-function

A function is never called, in any file analysed in the same run. Dead
functions mislead: a reader assumes they matter, and they rot unnoticed.

```text
lib/net.sh:42:1 warning fetch_retry is never called, in any file: remove it [unused-function]
```

Any word of the code that names the function counts as a use, not only a
call: a callback passed as an argument (`with_retry ping_host`), a `trap '…'`
string, `complete -F _comp`, `export -f f` for a `bash -c f`. Even a word
that cannot call it counts: `xargs -n1 f` and `timeout 5 f` run a program
named `f`, never the function. A use inside the function itself
(recursion) does not count, nor does a comment. `main "$@"` at the bottom of a script is a call like any other.
In a [bashx](https://github.com/XavierChevalier/bashx) test file
(`*.test.sh`), the cases (`test_*`) and the hooks `before_all`,
`before_each` and `after_each` are not reported: bashx runs them.

The rule stays silent where it cannot be sure:

- on a file that runs a command whose name is built at run time (`"$cmd"`,
  `$1`, `"cmd_${action}"`, `eval "$x"`), and on the files it sources: any
  of their functions may be the one called;
- on a library (a file without a shebang) that no analysed file sources:
  its functions are an API for scripts bashq does not see.

Analyse the whole project in one run (`bashq check .`): a function called
only from a file left out looks unused.

**Fix it.** Delete the function. Version control keeps it.

## argument-count-mismatch

A call passes more arguments than the function reads, or fewer than it
needs. Bash checks neither: extra arguments are dropped, missing ones are
empty strings (only `set -u` stops at one, when the function reads it).

```text
release.sh:31:3 warning copy reads $2 but is called with 1 arguments: pass them all, or give $2 a default [argument-count-mismatch]
release.sh:40:3 warning log is called with 2 arguments but reads only up to $1: remove the extra ones, or use them [argument-count-mismatch]
```

Only what can be counted for sure is checked:

- the function takes a fixed number of arguments: it reads none of `$@`,
  `$*`, `$#`, `${!i}`, and does not call `shift`, `set`, `getopts` or
  `eval` (which reads parameters inside strings);
- it is defined once among the files loaded with the call (the calling
  file and the files it sources, transitively): a function defined in two
  branches of an `if`, or a command of the same name in an unrelated
  script, is not checked;
- the call names the function directly (`copy a b`, not `with_retry copy a b`).

Too many: the call passes more words that are surely one argument each (a
literal, or a double-quoted word that is not `"$@"` nor `"${a[@]}"`) than
the highest `$N` the function reads.

Too few: every argument of the call can be counted (no unquoted `$x`, no
glob, no array), and no call anywhere passes the parameter. A parameter is
optional, and never reported, when the function tests it (`[[ -n $2 ]]`),
gives it a default or takes its length (`${2:-}`, `${2:?}`, `${#2}`), or
passes it whole to another function of the project (`inner "$2"`), which
decides; and when some call passes it (`usage 1` makes `usage` alone fine).

**Fix it.** Pass what the function reads, remove what it ignores, or make
the parameter optional on purpose: `local level="${2:-info}"`.

## dead-store

A variable is assigned, then assigned again before anything can read the
first value: the first assignment does nothing.

```text
setup.sh:14:3 warning the value of mode is overwritten before it is read: remove this assignment [dead-store]
```

Bash variables are dynamic: a function, or a child process when the
variable is exported, can read a value without naming it in the code. So
the rule only reports what is certain: the second assignment follows the
first in the same block, with only assignments of other variables in
between, and neither their values nor the new one expands the variable,
uses indirection (`${!name}`) or runs code (`$( … )`, `<( … )`), which
could read it. Plain assignments count, `x=v` and `local x=v` (also
`declare`, `typeset`); appends (`x+=v`), array elements, `declare -n` and
variables whose assignment does something (`SECONDS`, `RANDOM`, `OPTIND`)
do not.

`local out=""` followed by `out=$(cmd)` is not reported: the substitution
could read `out`, and the empty first value is a common style.

**Fix it.** Remove the first assignment, or use the value before replacing
it.

## empty-function

A function does nothing: its body is only `:`, `true`, `return` or
`return 0`.

```text
hooks.sh:3:1 warning pre_deploy does nothing: remove it, or say why in a comment [empty-function]
```

A `:` with arguments does something (`: "${X:=default}"` sets `X`), and
`return 1` is a behaviour: neither is reported. A comment in the body says
the emptiness is deliberate, and the function is not reported:

```bash
pre_deploy() {
  : # deploy.local.sh, when there is one, defines the real hook
}
```

**Fix it.** Remove the function and its calls. A hook that callers may
override on purpose can stay: say so in a comment in its body.

## empty-block

A `then`, `elif … then`, `else`, a loop body, or the last branch of a
`case` holds only `:` or `true`.

```text
check.sh:12:7 warning then does nothing: remove it, or invert the condition [empty-block]
```

A comment in the block says the emptiness is deliberate, and the block is
not reported:

```bash
if [[ -f $lock ]]; then
  : # another run holds the lock: nothing to do
fi
```

An empty `case` branch other than the last one is not reported: it keeps
its values out of the branches after it (`-v) ;;` before `*) usage ;;`).

**Fix it.** For `if a; then :; else b; fi`, write `if ! a; then b; fi`.
Remove an empty `else` or last `case` branch.

## redundant-jump

A `return` with no status as the last command of a function, or a
`continue` (`continue 1`) as the last command of a loop body. Both do what
reaching the end does anyway. Severity `note`.

```text
lib.sh:18:3 note return at the end of a function changes nothing: remove it [redundant-jump]
```

`return 1`, a `return` that is not the last command, `continue 2`, and a
function whose only command is `return` (that is `empty-function`) are not
reported. Nor is the `return` of a function that a trap runs, directly or
through other functions: there, bash 5.2 and earlier return the status
from before the trap, not the status of the last command (bash 5.3 returns
the last command's), so removing the `return` can change the status.

**Fix it.** Remove the jump.

## else-after-return

Every branch of an `if` (and its `elif`s) ends with `return`, `exit`,
`break` or `continue`, and an `else` follows. The `else` is useless: its
body can follow the `fi`, one level less nested. Severity `note`.

```text
sync.sh:9:3 note else after a branch that leaves: move its body after the fi [else-after-return]
```

A branch that ends with a `{ …; return 1; }` group counts as leaving. If
any branch does not leave, nothing is reported.

**Fix it.**

```bash
# Before
if [[ -z $host ]]; then
  return 1
else
  ssh "$host" true
fi

# After
[[ -n $host ]] || return 1
ssh "$host" true
```

## duplicate-function

A function is defined twice where both definitions run together: the later
one silently replaces the first.

```text
run.sh:12:1 warning log is already defined at lib/log.sh:3: this definition replaces it [duplicate-function]
```

Two definitions run together when they are both at the top level of one
file, or in two files of which one sources the other (directly or not),
or that a third one sources. Sourcing is read from `source x` and `. x`,
matched on the literal end of the path (`"$(dirname "$0")/lib/log.sh"`
matches `lib/log.sh`; of several, the one beside the script). The later
definition is the one bash runs last: a sourced file's definitions come
where the `source` is, so a library sourced after the script's own `log`
replaces it. Not reported:

- two independent scripts that each define `usage` or `main`;
- alternatives in the branches of an `if`
  (`if mac; then f() { …; }; else f() { …; }; fi`), and functions declared
  inside a function.

**Fix it.** Keep one definition. If the script overrides a library
function on purpose, give the new one its own name.

## identical-functions

Two functions have the same body, in any files of the project: a copy that
will drift. The finding is on the later one and names the first.

```text
tools/rollback.sh:8:1 warning rollback_switch has the same body as switch_release at tools/release.sh:46: keep one, in a library both source [identical-functions]
```

Bodies are compared once printed in canonical form, one command per line:
`{ a; b; c; }` and the same commands over three lines are the same body.
Quoting and comments count. Bodies of fewer than 3 commands are not
compared: two one-line wrappers alike are no copy worth a library. A
function with a `( … )` body runs in a subshell and never matches one with
a `{ … }` body. The same function defined twice in one file is
`duplicate-function`'s finding, not this one's.

Larger copies are also `duplication` findings; this rule finds the short
ones it misses, and names the function.

**Fix it.** Keep one function in a library that both scripts source.

## loop-runs-once

A `for`, `while` or `until` loop whose body ends with `break`, `return` or
`exit`, outside any `if`: it never reaches a second iteration.

```text
find.sh:4:1 warning loop always stops in its first iteration: remove the loop, or the break at its end [loop-runs-once]
```

A loop with a `continue` anywhere in its body is not reported: the
`continue` can skip the end (the first file that matches,
`[[ -f $f ]] || continue; …; break`).

**Fix it.** If the loop is a way to jump forward with `break` (a
"one-time loop"), write a function and `return` from it. If only the first
item matters, take it directly: `read -r first < file`, `set -- *.log`.

## identical-branches

Two branches of an `if` / `elif` / `else` chain, or two items of a `case`,
have the same body. One of them is probably a copy that was never edited,
or the conditions should be merged.

```text
backup.sh:14 warning this branch does the same as an earlier one: merge their conditions [identical-branches]
```

Bodies are compared once printed canonically, so indentation, line breaks
and comments do not matter; quoting does (`echo "$2"` and `echo $2` print
`1  2` differently). The later branch is reported. Empty `case`
items and items that fall through (`;&`, `;;&`) are not compared.

**Fix it.** Merge the conditions (`if a || b; then`) or the patterns
(`start|restart)`), or fix the branch that was meant to differ.

## duplicate-condition

An `elif` tests a condition already tested earlier in the same chain: its
branch never runs.

```text
backup.sh:20 warning this condition was already tested earlier in the chain: its branch never runs [duplicate-condition]
```

Only conditions made of tests count: `[[ … ]]`, `[ … ]`, `test`, `(( … ))`,
joined with `&&`, `||` and `!`, with no `$( … )`, `$RANDOM` or assignment.
A command (`read`, `shift`, a function) may answer differently the second
time, and is not reported. The same pattern twice in a `case` is
ShellCheck's (SC2221, SC2222).

**Fix it.** Test what the branch was meant to test, or delete it.

## identical-operands

Both sides of an operator are the same: `[[ "$a" == "$a" ]]` is always
true, `(( n - n ))` always 0, `[[ -f $f ]] || [[ -f $f ]]` is one test. One
side is probably a typo. (`[[ $a == $a ]]` is reported too; unquoted, its
right side is a pattern, so it is false when `$a` is `[ab]`.)

```text
backup.sh:9:9 warning both sides of == are the same: one of them is probably a typo [identical-operands]
```

Checked: the binary operators of `[[ ]]`, `[ ]` and `test`; the arithmetic
`-`, `/`, `%`, comparisons, `&&`, `||` and bit operators (not `+` or `*`:
`a * a` is a square); `&&` and `||` between two identical tests. A side
with a command substitution or `$RANDOM` may differ and is not reported.
Two literals (`test yes = yes`) are
[`constant-condition`](#constant-condition)'s.

**Fix it.** Compare with what was meant: `[[ $a == "$b" ]]`.

## collapsible-if

An `if` with no `elif` or `else` holds only another `if` with no `elif` or
`else`. One `if` with both conditions says the same with one level of
nesting less, which is also one point of cognitive complexity less.

```text
backup.sh:30 note this if only holds another if: join their conditions with && [collapsible-if]
```

**Fix it.** `if a && b; then …; fi`.

## case-without-default

A `case` on an argument (`$1`, `${2}`, `"$@"`…) has no `*)` branch: an
unexpected value, a typo of the user, passes silently.

```text
backup.sh:41 warning case on an argument with no *) branch: an unexpected value passes silently; add *) with an error [case-without-default]
```

A `*` pattern anywhere counts, alone or among others (`c|*)`). A quoted
`'*'` is a literal and does not. Not reported: a `case` on another variable,
on `$0`, or on the output of a command (`case $(kind "$1") in`).

**Fix it.**

```bash
case "$1" in
  start) start ;;
  stop) stop ;;
  *) echo "unknown command: $1" >&2; exit 2 ;;
esac
```

## self-assignment

A variable is assigned its own value: `x=$x`, `x="${x}"`. The line does
nothing to a set variable. An unset one becomes set and empty (say so with
`x=${x-}`), or, under `set -u`, the line stops the script.

```text
backup.sh:7 warning x is assigned its own value: the line does nothing [self-assignment]
```

Not reported: `local x=$x` and `export X=$X`, which copy the value into a
new scope or export it; `x=${x:-default}` and any other expansion with an
operator; `x+=$x`.

**Fix it.** Delete the line, or assign what was meant.

## boolean-literal

The two traps of `true` and `false` in bash:

- the word alone in a test, `[[ false ]]`, `[ false ]`, `test false`: a
  non-empty string, so always true;
- a variable that only ever holds `true` or `false` in the file, run as a
  condition, `if $verbose`: its value runs as a command. Whatever it holds
  one day, a path or a typo, runs.

```text
backup.sh:12:4 warning $verbose runs its value as a command: test it with [[ $verbose == true ]] [boolean-literal]
```

`[[ $flag == true ]]` is the safe idiom and is not reported. Neither are the
commands `true` and `false` themselves (`if true`, see
[`constant-condition`](#constant-condition)).

**Fix it.** Compare the variable: `if [[ $verbose == true ]]; then`.

## inverted-condition

A negated comparison that has an opposite operator: `! [[ a != b ]]` is
`[[ a == b ]]`, `[[ ! $n -lt 3 ]]` is `[[ $n -ge 3 ]]`, `! (( a < b ))` is
`(( a >= b ))`. They give the same answer on numbers and strings; on a
value that is not a number (`1.5`), bash prints an error and fails, and the
`!` turns that failure into a success, while the opposite operator fails.

```text
backup.sh:18:4 note negated comparison: use -gt instead of the ! [inverted-condition]
```

Not reported: negated file tests (`! [[ -f $f ]]`, no opposite operator),
negated `&&` and `||`, string `<` and `>` in `[[ ]]` (no `>=`), and negated
commands.

**Fix it.** Use the opposite operator and drop the `!`.

## constant-condition

A condition made only of literals, whose answer never changes:
`[[ yes ]]`, `[[ -n x ]]`, `[[ 1 -eq 1 ]]`, `[ a = b ]`, `(( 2 > 1 ))`,
`if true`, `if false`, and loops that never run (`while false`,
`until true`, `while (( 0 ))`).

```text
backup.sh:3:4 warning this condition is made of literals: its answer never changes [constant-condition]
```

Often a leftover of a configure-time substitution (`if test "no" = yes`), or
a variable whose `$` was forgotten (`[[ -n name ]]`). Not reported: loops
that never end (`while true`, `until false`, `while (( 1 ))`), which are
[`unbounded-loop`](#unbounded-loop)'s; the words `true` and `false` alone in
a test, which are [`boolean-literal`](#boolean-literal)'s; file tests
(`[ -d /tmp ]`), which read the disk; a literal next to an expansion
(`[[ -n "$x " ]]`), which is ShellCheck's SC2157.

**Fix it.** Remove the dead branch, or test the variable that was meant
(`[[ -n $name ]]`).

## infinite-recursion

A function calls itself as one of its statements, not inside an `if`, a
`case`, a loop or a `&&` / `||` list, and no `return`, `exit` or `exec`
comes before the call: every call makes another one, until bash runs out of
stack. The severity is `error`.

```text
backup.sh:5:3 error retry calls itself on every path: it never stops; return before the call when the work is done [infinite-recursion]
```

A guard before the call, even a conditional one
(`[[ $1 -le 0 ]] && return`), makes the recursion bounded and is not
reported, nor is a call in the background.

**Fix it.** Return before the call when the work is done, or write a loop.

## shadowed-variable

A function declares a `local` that hides a global from the functions it
calls. Bash scopes are dynamic: while `run`, which declares `local count`,
calls `bump`, the `count` that `bump` reads and changes is `run`'s local,
not the global it means.

```text
counter.sh:6:9 warning local count in run hides the global count that bump uses: rename one of them [shadowed-variable]
```

A global is a variable assigned outside functions. The local is reported
when a function called from its function, directly or through other calls
in the same file, uses the global (reads or assigns it) without declaring
it local itself. A local named like a global is not reported on its own:
that is what `local` is for. `declare -g` names the global and is not a
local.

**Fix it.** Rename the local, or pass the value as an argument.

## loop-variable-modified

The variable of a `for` loop is assigned inside the loop: the next
iteration overwrites it, and a reader no longer knows which value the body
works on.

```text
backup.sh:22:3 warning f is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]
```

Every assignment counts: plain, arithmetic (`(( x++ ))`), `read x`, a
nested `for x`, and a `local x` in the loop: it is not a new variable, the
loop assigns that same local on the next iteration, and a bare `local x`
empties `x` the first time. Not reported: an assignment in a subshell, and
the counter of a C-style loop (`for ((i = 0; …; i++))`), which is the
loop's own.

**Fix it.** `name=${f%.txt}` instead of `f=${f%.txt}`.

## arithmetic-errexit

In a script with `set -e` (from a top-level `set` or the shebang), an
arithmetic command whose value can be 0: `(( i++ ))` when `i` is 0,
`(( n = 0 ))`, `(( total - 1 ))`, `let count--`. A value of 0 is a status
of 1, and `set -e` stops the script there, typically on the first
iteration of a counter. The severity is `error`.

```text
backup.sh:12:3 error this arithmetic command fails when its value is 0, and set -e stops the script: write i=$((i + 1)), or add || true [arithmetic-errexit]
```

Not reported: comparisons and logical tests written as statements
(`(( a < b ))`, `(( !done ))`), which are asserts, stopping is what they
mean; pre-increments (`(( ++i ))`, 0 only when `i` was -1); a non-zero
number; commands in a condition or a list (`(( i++ )) || true`); scripts
without `set -e`, or that turn it off again (`set +e`).

**Fix it.** `i=$((i + 1))`, or `(( ++i ))` for a counter that starts at 0.

## missing-double-dash

A file command (`rm`, `cp`, `mv`, `ln`, `touch`, `mkdir`, `rmdir`, `cat`,
`ls`, `chmod`, `chown`, `chgrp`) or `grep` takes an operand that starts
with an expansion, with no `--` before it. A value starting with `-` is
read as an option: `rm "$f"` with `f=-rf` is `rm -rf`.

```text
cleanup.sh:9:7 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]
```

For `grep`, the pattern counts too, unless it is given with `-e` or `-f`.
`chmod`'s mode and `chown`'s owner are skipped. Not reported:

- a word that starts with a literal (`./"$f"`, `"/srv/$f"`);
- a word that starts with a variable that, in the whole file, only ever
  holds a value starting with `/`, `./`, `../` or `~`, or the output of
  `mktemp`, `pwd`, `realpath` or `readlink -f` (`-e`, `-m`), or of
  `dirname` of such a path or of the script's own (`$0`,
  `${BASH_SOURCE[0]}`) (assignments and the words of `for` loops). A plain
  `readlink` prints a link's target as it is stored, and `dirname -- -rf/x`
  prints `-rf`: both are reported;
- `"$@"` and `$*`: a wrapper passes its own arguments, options included, on
  purpose.

**Fix it.** `rm -f -- "$f"`, or prefix relative names: `./"$f"`.

## glob-without-nullglob

A `for` loop iterates over an unquoted glob (`*.log`, `"$dir"/*/`) in a file
that never sets `nullglob` or `failglob`, and its body does not start by
checking that the file exists. With no match, bash leaves the pattern as it
is, and the body runs once on a file named `*.log`.

```text
rotate.sh:8:1 warning with no match, the loop runs once on the pattern itself: shopt -s nullglob, or start the body with [[ -e $f ]] || continue [glob-without-nullglob]
```

The check counts when the first statement of the body tests a path built
from the loop variable: `[[ -e $f ]] || continue`, `[ -f "$f" ] || break`,
`if [[ -d $d ]]; then`. `shopt -s nullglob` or `failglob` anywhere in the
file turns the rule off for it.

**Fix it.** `shopt -s nullglob` before the loop, or
`[[ -e $f ]] || continue` as its first line.

## read-without-ifs

`while read` into one variable without `IFS=`: `read` trims the blanks at
both ends of every line.

```text
import.sh:14:7 warning read trims the blanks around each line: write while IFS= read -r line [read-without-ifs]
```

Only `read` in the condition of a `while` loop, reading one variable, is
reported. With several variables (`read -r key value`), splitting on `IFS`
is the point; `read -a` splits into an array on purpose. A missing `-r`
is ShellCheck's (SC2162).

**Fix it.** `while IFS= read -r line; do`.

## error-to-stdout

An error message is written to standard output, where it mixes with the
data a caller reads or pipes, instead of standard error.

```text
deploy-db.sh:17:5 warning error message written to standard output: add >&2 [error-to-stdout]
```

An `echo` or `printf` is an error message when:

- its text reads as one: it starts with `error`, `fatal`, `failed`,
  `failure`, `cannot`, `can't`, `could not`, `couldn't` or `unable to`
  (any case, as a word), or holds `error:`;
- or it comes right before an `exit` or a `return` with a non-zero status,
  in the same block: the message of a failure, `usage:` included.

Not reported: output redirected to stderr (`>&2`, `1>&2`,
`>/dev/stderr`) or elsewhere, by the command itself or around its block,
loop or function (`die() { …; } >&2`); output captured by `$( … )` or
piped; `usage:` on its own, which a `--help` rightly prints to standard
output.

**Fix it.** `echo "error: no config" >&2`, or a `die` function that
redirects once. Prefer `>&2` to `>/dev/stderr`: the latter opens the file
again, so when the caller sends standard error to a file (`2>err.log`),
each message truncates it and erases the ones before.

## ifs-not-restored

`IFS` is assigned for the rest of the script, or for the callers of a
function: at the top level, or in a function without `local IFS`, with no
restore after it in the same scope. Every later unquoted expansion and
every `read` splits on the new value.

```text
import.sh:6:3 warning IFS is changed for everything that follows: use local IFS, a prefix (IFS=, read …), or restore it [ifs-not-restored]
```

A restore is an assignment of a saved value (`IFS=$old_ifs`), of the
default (`IFS=$' \t\n'`), or `unset IFS`, after the change. Not reported: a
prefix assignment (`IFS=, read -r a b`), which lasts one command; a change
in a subshell; the strict mode's `IFS=$'\n\t'` at the top level, set for
the whole script on purpose.

**Fix it.** `local IFS=,` in a function, or `IFS=, read -r a b` for one
command.

## curl-without-fail

`curl` without `--fail` when its output is used: piped, captured by
`$( … )`, or written with `-o`, `-O`, `--output` or a redirection. Without
`--fail`, an HTTP error (404, 500) still exits 0, and the error page
becomes the output: the script carries on with it, or saves it as the
file it downloaded.

```text
fetch.sh:4:8 warning curl exits 0 on an HTTP error and its error page becomes the output: add --fail (-f) [curl-without-fail]
```

`-f` counts in combined options (`-fsSL`, `-sf`), and so does
`--fail-with-body`. `--fail-early` alone does not: it stops a run of
several transfers at the first that fails, and without `--fail` an HTTP
error is not a failure. The value of an option (`-o file`, `-ofile`) is
not read as options. Not reported: `curl` whose
status is checked by hand with `-w '%{http_code}'`, and `curl` printing to
the terminal.

Neither is a `curl` the file replaces: a function of the same name, or a
bashx mock (`mock curl`, `test::mock_command curl`) in a test file.

**Fix it.** `curl -fsSL "$url" -o app.tgz`.

## exit-status-lost

`exit` and `return` with no status use the status of the last command. Right
after an error message, that command is the `echo` that printed it, which
succeeded: the script or the function reports success after a failure, and
the CI job that runs it stays green. `exit 0` after an error message does the
same in plain words.

```text
build.sh:4:43 error exit after an error message exits with the message's status, 0: the failure reports success; exit 1 [exit-status-lost]
```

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

Not reported:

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

**Fix it.** Give the status: `exit 1`, `return 1`, or a status of your own
(`exit 2` for wrong arguments). When success is meant, say it with `exit 0`
and a message that is not an error.

```bash
# Before
die() { echo "$*" >&2; exit; }

# After
die() { echo "$*" >&2; exit 1; }
```

## short-circuit-at-end

A function returns the status of its last command. When that command is a
`test && command` list, a false test makes the list, and so the function,
return 1: under `set -e` the caller stops, `if f` takes the wrong branch,
`f || die` dies. The author meant "run the command when the test holds",
not "fail when it does not". A `cleanup` function run by `trap … EXIT` in
a `set -e` script turns a successful run into exit status 1. The same goes
for the last line of a file: the script exits 1, and a `source` of it
returns 1, which stops a `set -e` script that sources it. A script that
ends with `[[ ${BASH_SOURCE[0]} == "$0" ]] && main "$@"` fails every
`source` of it, a test's included.

```text
lib/log.sh:5:3 warning the function ends with a test && command: it returns 1 when the test is false, which stops a set -e caller; use if … then … fi, or add return 0 [short-circuit-at-end]
```

Reported: the last command of a function, or of a file, that is an `&&`
list whose first command is a test and whose last command acts.

- A test is `[[ … ]]`, `[ … ]`, `test`, `(( … ))`, a negated command
  (`! grep -q x f`), a check that a command exists (`command -v`, `type`,
  `hash`, `which`), a call to a predicate (`is_ci`, below), or an `&&` or
  `||` of tests.
- A command acts unless its status is its answer: a test, `grep`, `cmp`,
  `diff`, `pgrep`, `pidof`, `getent`, `id`, `ping`, `mountpoint`, `read`,
  `wait`, `kill -0`, `nc -z`, `git rev-parse` (and `diff`, `show-ref`,
  `merge-base`, `cat-file`, `ls-files`…), `systemctl is-active` (and
  `is-enabled`, `is-failed`), a call to a predicate, a check or a lookup
  (below), `return`, `true`, `false`, `:`. An assignment (`x=1`, `local`,
  `(( n += 1 ))`) and `exit` act. A `{ … }` group acts when its last
  command does: `{ usage; exit 1; }` acts, `{ echo; return 1; }` does not.
- The last command is also looked for at the end of a `{ … }` group, a
  `( … )` subshell (an `f() ( … )` body too), and each branch of an `if`
  or a `case`. Nested functions are checked on their own.

Not reported:

- a list that ends with a test or a query (`[[ -n $x ]] && [[ -f $x ]]`,
  `[[ -f $f ]] && grep -q x "$f"`), or with `return`
  (`[[ $x ]] && return 0`): a predicate, which returns its truth on purpose;
- a list that starts with an action: `cd "$d" && [[ -f x ]] && make` fails
  when a step fails, as it should;
- `a || b`, `a && b || c`, `a && b || true`, an `if` (it returns 0 when its
  test is false), a function that ends with `return`, a list followed by
  another command, a list in a loop body, in the background, or that runs
  a command from an expansion (`[[ $x ]] && "$@"`);
- a list that prints, with `echo`, `printf`, `cat` or a function whose
  name ends with `print`, and no redirection, a variable its test reads:
  `[[ -n $branch ]] && echo "($branch)"` prints a value when there is one,
  and fails when there is none, like `grep`;
- the functions whose status is their answer, by name: the test functions
  of bashx (`test_*`) and shunit2 (`testX`), whose status is the verdict,
  and predicates. A name is cut into words on `_`, `-`, `:`, `.`, `/` and
  camelCase; a predicate has one of the words `is`, `has`, `have`, `can`,
  `should`, `must`, `needs`, `supports`, `contains`, `does`
  (`is_ready`, `git::hasChanges`), starts with `in` or `exists`
  (`in_array`), or ends with a state: `exists`, `available`, `installed`,
  `running`, `enabled`, `present`, `ready`, `alive`, `healthy`,
  `reachable`, `valid`, `empty`, `dirty`, `readable`, `writable`,
  `executable` (`file_exists`, `db_ready`), or with `p` after another word
  (`func_lalib_p`);
- in a check or a lookup, a name with one of the words `check`, `verify`,
  `validate`, `assert`, `get`, `find`, `lookup`, `locate`, `resolve`,
  `detect`, `calc` or `list`, a list that runs a command: `check_port` may
  fail when the port is closed, `get_pid` when there is no pid file. A list
  that assigns a variable, exits, writes to standard error or calls an
  error function (a name that ends with `die`, `fatal`, `abort`, `panic`,
  `bail`, `usage`, `error`, `err`, `fail`, `warn` or `warning`) is reported
  there too: `check_root() { [[ $EUID -ne 0 ]] && die "…"; }` returns 1
  for root;
- completion functions, which read `COMPREPLY` or `COMP_*`, call
  `compgen`, `compopt`, `complete` or bash-completion's helpers (`_comp_*`,
  `_init_completion`, `_filedir`, `_get_comp_words_by_ref`), or are
  registered with `complete -F`: readline ignores their status.

**Fix it.** Use an `if`, which returns 0 when its test is false, or end
the function with `return 0`. When failing is the point, say it:
`[[ -f $f ]] || return 1`.

```bash
# Before
log::debug() {
  [[ ${DEBUG:-} == 1 ]] && echo "debug: $*" >&2
}

# After
log::debug() {
  if [[ ${DEBUG:-} == 1 ]]; then
    echo "debug: $*" >&2
  fi
}
```

## exit-in-subshell

An `exit` or a `return` runs in a subshell: a stage of a pipeline (the
last one too), `( … )`, `$( … )`, `<( … )`. It only ends that subshell:
the script, or the function, goes on with the next command, and the
status is lost or ignored.

```bash
find . -name '*.lock' | while read -r f; do
  echo "locked: $f" >&2
  exit 1          # ends the loop's subshell: make release runs anyway
done
make release
```

```text
release.sh:5:3 warning exit in a pipeline only ends the subshell of this stage: the script goes on; run the loop in this shell: done < <(…) instead of a pipe [exit-in-subshell]
```

What bash 5.2 does:

| Code | What happens |
| --- | --- |
| `cmd \| while …; do exit 1; done; next` | `next` runs |
| the same, with `set -e` | the pipeline fails: the script stops, with 1 |
| the same, `exit 0` with `set -e` | `next` runs: a status of 0 never stops it |
| the same, with `shopt -s lastpipe` | the last stage runs in the script's shell: `exit` ends the script |
| `{ …; exit 1; } \| tee log` with `set -e` | the script goes on: the status of a pipeline is its last stage's |
| the same, with `set -eo pipefail` | the script stops |
| `f() { cmd \| while …; do return 1; done; next; }` | `next` runs: `f` returns its status |
| the same, `set -e`, `f` called alone | the script stops instead of `f` returning 1 |
| the same, `set -e`, `if f; then` | `set -e` is off in `f`: `next` runs |
| `x=$(cmd \|\| exit 1)` with `set -e` | the assignment fails: the script stops |
| `local x=$(cmd \|\| exit 1)` with `set -e` | `local` returns 0: the script goes on, `x` empty |

An `exit` or `return` is reported unless its status gets out of the
subshell and ends the script (`exit`) or the function (`return`) anyway,
or is tested. The status of a subshell is:

| Subshell | Its status becomes the status of |
| --- | --- |
| a stage of a pipeline | the pipeline, for the last stage; for another stage, only under `set -o pipefail`, and not for a 0 |
| `( … )` | the command `( … )` |
| `$( … )` | an assignment with no command, `x=$(…)`; it is lost in `local`, `declare`, `export`, `readonly`, an argument, a `for` list |
| `<( … )`, `>( … )` | nothing: it is lost |

From there, the status ends the script or the function when:

- it is the last thing the script runs (for `exit`), or the function (for
  `return`), through the ends of blocks, of `if` and `case` branches and
  the right of `&&` and `||`, not in a loop. For an `exit` at the end of a
  function, the status becomes the function's: it counts when every call
  of the function in the file does the same (`main "$@"` on the last
  line), or when the file never calls it;
- `set -e` stops on it, for an `exit` with a status that may not be 0:
  `set -e` is on (the shebang, or a `set` anywhere in the file) and not
  ignored where the status lands: not in a condition, left of `&&` or
  `||`, after `!`, nor in a `$( … )` without `shopt -s inherit_errexit`.

It is tested in the condition of an `if`, `while` or `until`, left of
`&&` or `||` (a status of 0 goes on past `||`), after `!`, or when the
next command reads `$?` or `PIPESTATUS`. `set -e` never helps a `return`:
the script stops where the function should have returned, and the
function goes on when it is called in a condition.

Not reported:

- an `exit` in `( … )`, `$( … )` or `<( … )` that skips the rest of it:
  `( cd "$dir" || exit; make )` is the usual guard, in a subshell written
  on purpose, and does what it says. Only an `exit` with nothing left to
  skip, whose one effect is the status, is checked:
  `[[ -f $f ]] || ( echo "no $f" >&2; exit 1 )`. A stage of a pipeline is
  a subshell nobody wrote, unless it is a `( … )`: every `exit` there is
  checked. A `return` is checked in every subshell, guards and `return 0`
  included: in a function, it reads as leaving the function;
- `exit 0` in `( … )`, `$( … )` or `<( … )`: it ends the subshell early,
  on success. In a stage of a pipeline, it is reported: a loop ends with
  `break`;
- `( exit 3 )` alone, which sets `$?`;
- `return` outside a function: `(return 0 2>/dev/null)` tells whether the
  file is sourced; and in a function whose body is the subshell,
  `f() ( … )`;
- the last stage of a pipeline when `shopt -s lastpipe` is set anywhere in
  the file;
- a subshell in the background, `( … ) &` or `coproc`, whose status
  `wait` reads; an `exit` in a function called from a subshell
  (`cmd | die`), or in a string (`bash -c 'exit 1'`, a heredoc).

**Fix it.** Run the loop in the script's shell, fed by a process
substitution instead of a pipe: `exit`, `return` and the variables the
loop sets then work.

```bash
while read -r f; do
  echo "locked: $f" >&2
  exit 1
done < <(find . -name '*.lock')
make release
```

Group with `{ …; }` when no subshell is needed:
`[[ -f $f ]] || { echo "no $f" >&2; exit 1; }`. Otherwise, test the
status where it lands: `( cd "$dir" && make ) || exit`, `x=$(cmd) || exit`
in an assignment of its own (`local x` first), `cmd | while …; done || exit`
(with `set -o pipefail` for an earlier stage).

## readonly-in-function

`readonly NAME=value` in a function does not make a constant of the
function: it makes `NAME` a global, read-only variable. The first call
works. The second assigns `NAME` again and fails with `NAME: readonly
variable`: a `set -e` script stops there. For an array
(`readonly -a NAME=(…)`), bash goes further, `set -e` or not: it drops
the rest of the top-level command that made the call, `main "$@"`
included. And from the first call on, no other function can use the name,
not even as a `local`.

```text
lib/config.sh:4:3 warning readonly in a function makes CONFIG_DIR a global constant: the second call fails with "readonly variable"; use local -r, or move it to the top level [readonly-in-function]
```

Reported, in the body of a function, each name given a value (`=`, `+=`,
`=(…)`, even an empty one) by:

- `readonly`, `readonly -a`, `readonly -A`;
- `declare`, `typeset` or `local` with both `-g` and `-r`, in any order:
  `declare -gr`, `declare -r -g`, `typeset -gra`.

Not reported:

- `local -r`, and `declare -r` or `typeset -r` without `-g`: they are local,
  made again at each call;
- a name without a value, `readonly NAME`: marking a variable read-only
  again does not fail;
- `readonly NAME=…` after `local NAME` in the same function: it makes the
  local read-only;
- a name tested earlier in the function, the include guard:
  `[[ -v NAME ]] || readonly NAME=…`, `if [[ -z ${NAME:-} ]]; then …`,
  `[[ -n ${NAME+x} ]] || …`, `[[ -v NAME ]] && return`;
- a run-once function: a test on a global the function sets itself, around
  the readonly or before a `return`
  (`[[ -n ${loaded:-} ]] && return; loaded=1`);
- readonly in a subshell, `( … )`, `$( … )`, a pipeline or `&`, or in a
  function whose body is a subshell, `f() ( … )`: the variable ends with it;
- in a [bashx](https://github.com/XavierChevalier/bashx) test file
  (`*.test.sh`), the `test_*` functions and the
  `before_all`, `before_each` and `after_each` hooks: bashx runs each case
  in a subshell of its own, and `before_all` once.

A readonly at the top level is where a constant belongs, and is not
reported. A function that runs once, `main`, is reported all the same: the
test or the change that calls it twice fails.

**Fix it.** Move a constant of the script to the top level, or make a
constant of the function `local -r`.

```bash
# Before
config::load() {
  readonly CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/app"
  source "${CONFIG_DIR}/app.conf"
}

# After
readonly CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/app"
config::load() {
  source "${CONFIG_DIR}/app.conf"
}
```

## function-shadows-builtin

A function is named like a bash builtin: `test() { … }`, `echo() { … }`,
`read() { … }`. Bash looks a name up among the functions before the
builtins, so from the definition on, every `test -f`, `echo` or `read` runs
the function: in the script, in the libraries it sources, and in the script
that sources it, when the file is a library. Code far from the definition
breaks, and the reader of a call cannot tell which one runs. A function
named like a keyword is the opposite trap: `function time { … }` is
allowed, but a call to `time` always runs the keyword, never the function.

```text
run.sh:12 warning function test replaces the builtin test for the whole script and the libraries it sources: every test call runs the function; rename it, e.g. app::test [function-shadows-builtin]
```

Reported, once per definition, on the whole function:

- a builtin of bash 5.2 (`compgen -b`), the punctuation ones included:
  `.`, `:`, `[`, `cd`, `echo`, `printf`, `read`, `set`, `exit`, `kill`,
  `wait`…
- a reserved word (`compgen -k`): `time`, `coproc`, `select`, `if`… Only
  the `function` keyword defines one; `time() { … }` is a syntax error.

Not reported:

- a wrapper, which calls the builtin it replaces on purpose:
  `builtin cd`, `command cd`, `command -p cd`, or a name bashq cannot read
  (`builtin "${FUNCNAME[0]}"`), anywhere in its body. `command -v cd` does
  not call it.
- the builtins of an interactive shell, which a script never calls: `help`,
  `history`, `fc`, `bind`, `bg`, `fg`, `logout`, `suspend`. `help` is the
  usual name of a script's usage function.
- an external command, `ls`, `curl`, `date`: a function in its place is how
  a test stubs it.
- a definition that runs in a subshell and ends with it: in `( … )`,
  `$( … )`, `<( … )`, a pipeline, a command run with `&` or `coproc`; and
  in a test case, `test_*`, `before_each` or `after_each`, which bashx runs
  in a subshell of its own, where replacing `read` is the point. A heredoc,
  such as the body of a bashx `mock`, is text, not a definition.
- a polyfill: a definition under an `if`, a `case`, or a `&&` / `||` whose
  condition names the function or reads `BASH_VERSINFO` or `BASH_VERSION`:
  `command -v mapfile >/dev/null || mapfile() { … }`,
  `if (( BASH_VERSINFO[0] < 4 )); then readarray() { … }; fi`.
- in a script for another shell (`#!/bin/sh`), the builtins that only bash
  has: `builtin`, `caller`, `compgen`, `complete`, `compopt`, `declare`,
  `dirs`, `disown`, `enable`, `let`, `mapfile`, `popd`, `pushd`,
  `readarray`, `shopt`, `source`, `typeset`. A sh script that defines
  `pushd` adds what dash lacks.

**Fix it.** Give the function a name of its own, with the prefix of the
script or the library. To change a builtin on purpose, call it from the
function with `builtin`:

```bash
# Before: every test -f of the script now runs the tests of the project.
test() { go test ./...; }

# After
app::test() { go test ./...; }
cd() { builtin cd "$@" && ls; }   # a wrapper, on purpose
```

## network-timeout

A network command has no timeout. The day the other end stops answering, a
dropped connection or a firewall that swallows packets, it waits forever
(wget, for hours: its defaults are 20 tries of 15 minutes), and so does
the script: a deploy or a CI job hangs until someone kills it.

```text
sync.sh:14:3 warning ssh has no timeout: it hangs the script when the other end does not answer; add -o ConnectTimeout=10 [network-timeout]
```

| Command | Counts as a timeout |
| --- | --- |
| `curl` | `--max-time`, `-m` |
| `wget` | `--timeout`, `-T`, `--read-timeout` |
| `ssh`, `scp`, `sftp` | `-o ConnectTimeout=…`, in any case and spelling (`-oConnectTimeout=5`) |
| `rsync`, only with a remote path (`host:path`, `host::module`, `rsync://`) | `--timeout`, or `-e 'ssh -o ConnectTimeout=…'` |
| `nc`, `ncat`, `netcat` | `-w` (`ncat`: also `-i`, `--wait`, `--idle-timeout`); `-l` listens, and waits on purpose |

A timeout on the connection alone does not count: curl's and wget's
`--connect-timeout`, wget's `--dns-timeout`, rsync's `--contimeout`. A
server that accepts the connection, then does not answer, still hangs the
command. ssh's `ConnectTimeout` counts: it covers the SSH handshake too.

A command run through `timeout 30 …` has its timeout and is not reported.
Through `sudo`, `env` and the other wrappers it is checked like any other.
Settings in `~/.curlrc`, `~/.wgetrc` or `~/.ssh/config` cannot be seen
from the script: they depend on the machine, so bashq asks for the option
on the command line, where every run gets it.

A command the file replaces, by a function of the same name or a bashx
mock (`mock ssh`, `test::mock_command curl`), is not the real one and is
not reported.

**Fix it.** `curl --max-time 30`, `wget --timeout=30`,
`ssh -o ConnectTimeout=10`, `nc -w 5`, or wrap the command:
`timeout 60 rsync -a src/ host:dst/`.

## tmp-without-cleanup

A variable is assigned a file or directory made by `mktemp`, and no trap
removes it when the script ends. An error, `set -e`, or Ctrl-C between
the `mktemp` and the `rm` leaves it behind, in `/tmp`, run after run.

```text
build.sh:8:3 warning work holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf "$work"' EXIT [tmp-without-cleanup]
```

A trap counts when it runs on every exit, `EXIT` (or `0`), anywhere in
the file, before or after the `mktemp`, and when its action mentions the
variable, runs `rm`, or calls a function of the file that does
(`trap cleanup EXIT`). A trap whose action is a variable
(`trap "$cleanup" EXIT`) cannot be read and is given the benefit of the
doubt. A trap on `INT` or `TERM` alone misses the normal exit and does not
count. A trap on `RETURN` misses the others: an `exit`, `set -e` or
Ctrl-C in the function ends the script without running it. A `rm` at the
end of the function does not count either: it is exactly what an error
skips. Each variable is reported once, on its first
`mktemp`.

**Fix it.**

```bash
work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
```

## background-not-waited

A command runs in the background (`cmd &`) and nothing after it in the
file waits for it. Its failure goes unnoticed, and the script may end, and
report success, while it still runs.

```text
fetch.sh:12:3 warning command runs in the background and nothing waits for it: its failure goes unnoticed; wait for it, or disown it on purpose [background-not-waited]
```

The command is handled when a `wait` (any form), a `disown` or a `kill`
comes after it in the file. A command started with `nohup`, `setsid`,
`daemonize` or `start-stop-daemon` detaches on purpose and is not
reported.

**Fix it.** Keep the pid and wait for it: `fetch & pid=$!` … `wait "$pid"`.
For a daemon the script leaves running, say so: `disown`, or `nohup`.

## wait-without-status

A `wait` whose status nobody reads. `wait "$pid"` returns the status of the
background command: ignored, its failure goes unnoticed.

```text
fetch.sh:20:3 warning the status of wait is not checked: a failed background command goes unnoticed; use wait "$pid" || …, or set -e [wait-without-status]
```

The status is read when the `wait` is the condition of an `if`, `while` or
`until`, an operand of `&&` or `||`, or when the next command reads `$?`.
In a file with `errexit` (`set -e`, or `-e` in the shebang), a failed
`wait` stops the script, and the status counts as checked.

`wait` without a pid always returns 0, whatever the commands it waited for
returned: it is reported in any case, under `set -e` and in a condition
too, when the file starts background commands.

```text
fetch.sh:30:1 warning wait without a pid always returns 0: the failures of the background commands are lost; wait for each pid and check it [wait-without-status]
```

**Fix it.**

```bash
pids=()
for host in "${hosts[@]}"; do
  sync_host "${host}" & pids+=("$!")
done
for pid in "${pids[@]}"; do
  wait "${pid}" || failed=1
done
```

## library-side-effects

A library runs code when a script sources it. A library should only define
functions and constants: anything else it runs at load time changes the
script that sources it, often without that script knowing.

```text
lib/log.sh:3:1 warning set runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants [library-side-effects]
```

A library is a file with no shebang that defines at least one function and
does not read the script's arguments outside its functions. A file with
no shebang and no function, or one that runs `main "$@"`, is a script run
as `bash x.sh`, and is not checked.

Allowed at the top level of a library: function definitions, assignments
and declarations (`readonly`, `declare`, `export`), `source` and `.` of
other libraries, defaults (`: "${LEVEL:=info}"`), tests, and an include
guard (`[[ -n ${LOADED:-} ]] && return 0`). Anything else is reported, one
finding per top-level statement: `set`, `shopt`, `cd`, `trap`, `umask` and
`exit` with what they do to the script, other commands as code to move
into a function.

**Fix it.** Move the code into a function the script calls when it wants
it: `log::init() { exec 3>>"${LOG_FILE}"; }`. Leave the shell options to
the script: it sets `set -euo pipefail` itself.

## exit-in-library

A function of a library calls `exit`. Called from a script that sourced the
library, `exit` ends that script, which cannot handle the error, clean up,
or try something else.

```text
lib/net.sh:12:5 warning exit in a library function ends the script that sourced it, which cannot handle the error: return a status instead [exit-in-library]
```

A library is defined as for [`library-side-effects`](#library-side-effects).
`exit` in a subshell, `( … )` or `$( … )`, only ends the subshell and is not
reported. A script (with a shebang) may exit from its own functions:
`die() { echo "$1" >&2; exit 1; }` is fine there.

**Fix it.** `return 1`, and let the caller decide: `net::fetch "$url" || exit 1`.

## pushd-without-popd

A function, or the code outside functions, calls `pushd` more often than
`popd`. The caller is left in another directory, and its relative paths
point somewhere else.

```text
build.sh:9:3 warning pushd with no popd: the caller is left in another directory; popd before returning, or cd in a subshell [pushd-without-popd]
```

The `pushd` calls left over are reported: with two `pushd` and one `popd`,
the second. Code in a subshell is not counted, nor the functions declared
inside the function, which count for themselves.

**Fix it.** Pair them, `pushd "$dir" >/dev/null || return` … `popd >/dev/null`,
or change directory in a subshell, which cannot leak: `( cd "$dir" && make )`.

## missing-arg-check

A function reads a positional parameter without checking that the caller
gave it. Called with one argument too few, it goes on with an empty value:
`rm -rf "$1/"` becomes `rm -rf /`.

```text
lib/fs.sh:4:13 warning fs::clean reads $1 without checking that it was given: an empty value goes on silently; use ${1:?…}, a default ${1:-…}, or test $# [missing-arg-check]
```

One finding per function, on the first parameter read unchecked. A
parameter is checked by:

- an expansion that handles a missing value: `${1:?usage: …}`,
  `${1:-default}`, `${1-…}`, `${1:+…}`, anywhere in the function;
- a test on it: `[[ -z $1 ]]`, `[[ -n $1 ]]`, `[[ $1 ]]`, `[ -n "$1" ]`,
  `[ "$1" = "" ]`, `[ "x$1" = "x" ]`, `[[ $1 == "" ]]`.

Any use of `$#`, or a `shift`, counts as checking them all: the function
looks at how many arguments it has. A file with `nounset` (`set -u`, or
`-u` in the shebang) is not checked: the shell already stops on a missing
argument, with an error that names it.

**Fix it.** `local dir="${1:?usage: fs::clean <dir>}"`, or turn on
`set -u` in the script.

## bash-version

The code uses a feature newer than the bash version the project targets.
The default target is 3.2, the bash that macOS still ships: a script that
must run there cannot use bash 4.

```text
sync.sh:5:1 warning declare -A (associative array) needs bash 4.0, newer than the 3.2 targeted: macOS still ships bash 3.2; raise rules.bash-version.options.target if you do not support it [bash-version]
```

| Version | Features |
| --- | --- |
| 4.0 | `declare -A` / `local -A` / `typeset -A`, `${v,,}` `${v^^}` `${v,}` `${v^}`, `mapfile` / `readarray`, `\|&`, `&>>`, `;&` and `;;&` in a `case`, `coproc`, `{1..9..2}`, `shopt -s globstar` |
| 4.2 | `[[ -v var ]]`, `declare -g`, a negative length `${v:1:-1}` |
| 4.3 | a negative index `${a[-1]}`, `declare -n` / `local -n`, `wait -n` |
| 4.4 | `${v@Q}` and the other `@` transformations |
| 5.0 | `$EPOCHSECONDS`, `$EPOCHREALTIME`, `$BASH_ARGV0` |
| 5.1 | `$SRANDOM` |

They are read on the syntax tree: the same text in a string or a comment
is not reported. Set the oldest bash you support as `major.minor`:

```yaml
rules:
  bash-version:
    options: {target: "4.4"}
```

A target bashq cannot read (`latest`) turns the rule off.

**Fix it.** Use the older form (`tr '[:upper:]' '[:lower:]'` for `${v,,}`,
a `while read` loop for `mapfile`, `"${a[${#a[@]}-1]}"` for `${a[-1]}`), or
raise the target.

## missing-usage

A script takes arguments, and says nowhere how to call it. Whoever runs it
with no argument, the wrong one, or `--help` learns nothing.

```text
backup.sh:1 warning script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments [missing-usage]
```

A script is a file with a shebang. It takes arguments when its top level,
or its `main` function, reads `$1`… or `$#`, calls `shift`, or `getopts`.
It says how to call it when its text holds `usage` (in any case), `--help`
or a `-h` option, or `getopts` handles `h`. A wrapper that hands `"$@"` to
`exec` leaves the usage to the program it runs and is not reported.

**Fix it.**

```bash
usage() { echo "usage: backup.sh [-n] <host> <dir>" >&2; }
[[ $# -eq 2 ]] || { usage; exit 2; }
```

## retry-without-backoff

A retry loop waits the same time between tries. When a service struggles,
every client retrying at the same fixed pace keeps it down: the wait
should grow with each try.

```text
deploy-check.sh:7:3 note retry waits a constant 2 between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt)) [retry-without-backoff]
```

A retry loop runs until a command succeeds: `until cmd; do …`, or any loop
with a `break` inside. Its `sleep` with a literal duration (`2`, `0.5`,
`5s`) is reported. A duration from an expansion, `$((attempt * 2))` or
`"$delay"`, is taken as a backoff. A loop without `break` whose condition is
a test (`while [[ $i -lt 5 ]]`, `until [[ -f ready ]]`) paces or polls, it
does not retry, and is not reported. A `sleep` in an inner loop belongs to
that loop.

**Fix it.**

```bash
for attempt in 1 2 3 4 5; do
  curl -fsS --max-time 10 "${url}" && break
  sleep $((2 ** attempt))
done
```

## trap-overwritten

A `trap` sets the handler of a signal and drops the one it had. A script
that sets `trap 'rm -rf "${tmp}"' EXIT`, then, in a helper,
`trap 'kill "${server_pid}"' EXIT`, has lost its cleanup without a word:
the temporary directory stays behind, run after run.

```text
serve.sh:10:3 warning this trap on EXIT replaces the one at line 5: its handler never runs; set one trap that calls both cleanups [trap-overwritten]
```

A trap is reported when it sets a handler on `EXIT` (or `0`), `ERR`,
`HUP`, `INT`, `QUIT` or `TERM` (in any case; the last four also as
`SIGINT` or by number, `2`) and another trap has set a different handler
on the same signal before it, in the same run. bashq follows the run as
bash does: from the top level of the file into the functions of the file
it calls, in the order they run, not in the order they are written. A
function the file never calls, a library's, is followed on its own. One
finding per trap, on the first signal it replaces.

A `RETURN` trap is compared only while the function that set the first
one still runs: in the same function, or in a function it calls. Two
functions that each set a `RETURN` trap for their own cleanup do not
replace each other: each handler runs when its function returns. `DEBUG`
is not followed.

Not reported:

- a reset or an ignore (`trap - EXIT`, `trap EXIT`, `trap '' INT`), and a
  trap set after one;
- the same handler again, however it is quoted (`'rm -rf "$tmp"'`,
  `"rm -rf ${tmp}"`);
- a handler that holds the other one, as text or through the functions of
  the file it calls: the new one chains the old
  (`trap 'stop_server; cleanup' EXIT` after `trap cleanup EXIT`), or keeps
  part of it once a step is over;
- a handler changed for a while: the trap that changes it, when a later
  trap puts the old handler back, and the trap that puts it back;
- a file that reads the traps in force, `trap -p EXIT` (`trap -p` or `trap`
  alone: every signal), to chain them; a file that defines a function
  named `trap`;
- a handler bashq cannot read: `trap "$cleanup" EXIT`;
- a trap in a subshell, `( … )`, `$( … )`, a pipeline, or a command run in
  the background (`worker &`), against one outside it: the subshell has
  traps of its own, which end with it;
- two traps that do not both run: in two branches of one `if` or `case`,
  on the two sides of `||`, or one in a branch that ends with `exit`,
  `exec`, a function of the file that ends with `exit`, or `return` from
  the function the other one runs in; two calls of one function are not
  compared with each other.

**Fix it.** Set one trap, early, that cleans everything the script may
have left, and keep in variables what there is to clean:

```bash
tmp="$(mktemp -d)"
cleanup() {
  [[ -z "${server_pid:-}" ]] || kill "${server_pid}"
  rm -rf "${tmp}"
}
trap cleanup EXIT

start_server() {
  ./server --dir "${tmp}" &
  server_pid=$!
}
```

To replace a handler on purpose, for one step of the script, say so with
a reset first: `trap - ERR`, then `trap 'echo "deploy failed" >&2' ERR`.

## signal-trap-without-exit

A trap gives `INT` or `TERM` a handler that does not end the script. Once
a signal has a handler, it no longer kills the script: bash runs the
handler, then goes on with the next command. With `trap cleanup EXIT INT
TERM` and a `cleanup` that only removes files, Ctrl-C, or a CI job
cancelled with `TERM`, removes the temporary files, then the script
carries on without them, runs the cleanup again when it ends, and exits
with status 0. `set -e` does not save it: it stops the script only when the
command the signal interrupted fails, and a `kill` sent to the script
alone interrupts nothing.

```text
build.sh:7:1 warning the handler of INT does not exit: after Ctrl-C the script goes on; trap the cleanup on EXIT only, or end the handler with exit 130 [signal-trap-without-exit]
```

A trap is reported when it names `INT` or `TERM`, in any of the forms bash
accepts (`INT`, `SIGINT`, `int`, `2`; `TERM`, `15`), and bashq can read its
whole handler: a string, parsed as bash, or a function of the file,
followed into the functions of the file it calls. The handler runs at
least one command that changes something (`rm`, `umount`, `docker`…), and
nothing that ends the script. The finding is on the `trap`.

Not reported:

- a handler that ends the script, even in an `if`: `exit`, `exec cmd`, or
  `kill`, which re-raises the signal (`trap - INT; kill -INT $$`) or passes
  it on to the processes the script waits for (`kill -TERM "$child"`, as
  in the entrypoint of a container);
- a handler that sets a variable (`stop=1`, `((stop++))`, `declare -g`,
  `printf -v`): the script reads it and stops on its own terms; or that
  runs `return`, `break` or `continue`;
- a handler that only prints (`echo`, `printf`, `:`): nothing is lost when
  the script goes on, and a script may ignore Ctrl-C on purpose during a
  step that must not be cut;
- a handler bashq cannot read: a variable (`trap "$on_int" INT`), a command
  substitution, `eval`, a function the file does not define, or any command
  that could be one (`die`, `log::fatal`): it may exit. Only builtins and
  the common commands of a cleanup count as known;
- `trap '' INT`, which ignores the signal on purpose, and `trap - INT`,
  `trap INT`, `trap 2 15`, which reset it;
- `HUP` alone: a long-running script traps it to reload its settings and
  go on. Next to `INT` or `TERM`, it is part of their finding;
- `QUIT`: a script ignores it when it has no handler, so it goes on after
  `QUIT` with or without one;
- a trap in a subshell, a pipeline or the background: the subshell's;
- a trap whose signal the traps right after it set again (`trap cleanup
  EXIT INT TERM`, then `trap 'exit 130' INT`): its handler never runs, see
  [`trap-overwritten`](#trap-overwritten).

**Fix it.** Trap the cleanup on `EXIT` only: bash runs the `EXIT` trap when
`INT`, `TERM` or `HUP` kills the script, then the script dies of the
signal, as its caller expects. If the signal needs a handler of its own,
end it with the status of a script the signal kills, 128 + its number:
`exit 130` for `INT`, `exit 143` for `TERM`, `exit 129` for `HUP`. A bare
`exit` keeps the status of the last command before the signal, which can
be 0.

```bash
# Before: Ctrl-C removes the work directory, then the build goes on.
trap cleanup EXIT INT TERM

# After: Ctrl-C ends the script, and the EXIT trap removes the directory.
trap cleanup EXIT
```

## exit-trap-status

An EXIT trap ends with an `exit` that has a status of its own. When the
trap does not exit, bash ends the script with the status it was exiting
with: under `set -e`, the failed command's. An `exit 0` in the trap
replaces it: `trap 'rm -rf "$tmp"; exit 0' EXIT` turns every failure into
a success, and the CI job that runs the script stays green.

```text
build.sh:4:24 warning exit 0 in the EXIT trap replaces the script's status: a failed run exits 0; save the status first, rc=$?, and exit "$rc" [exit-trap-status]
```

What the script exits with, measured with bash 5.2 on a script that fails
with 3:

| In the EXIT trap | The script exits with |
| --- | --- |
| no `exit` | 3: bash restores the status after the trap, whatever its last command returned (under `set -e`, a command that fails in the trap ends it with its own status) |
| `exit` alone, in the trap or in a function it calls | 3: in an EXIT trap, bash takes the status from before the trap, as POSIX requires |
| `exit 0` | 0 |
| `exit 1` | 1, and 1 for a run that succeeded too |
| `exit $?` as the first command | 3 |
| `exit $?` after another command: `rm -f "$lock"; exit $?` | the status of that command: 0 |
| `exit $?` in double quotes: `trap "rm -f $lock; exit $?" EXIT` | the `$?` of when `trap` ran, expanded then: 0 |
| `rc=$?` or `local rc=$?` first, then `exit "$rc"` | 3 |
| `return 0` in the handler function | 3: `return` leaves the function, not the script |
| `return 1` in the handler function | 3; under `set -e`, 1: the call of the handler fails, as any command that fails in the trap |
| `exit 0` in `( … )`, `$( … )`, a pipeline or `&` | 3: the exit leaves the subshell |

Reported, in the trap's action and in the functions of the file it calls,
directly or not: the forms that turn a failure into a success.

- `exit 0`, also written `exit "0"` or `exit 256`;
- `exit $?` right after a command whose status has nothing to do with the
  script's: an assignment, `local`, a common command (`rm`, `echo`, `kill`,
  `cd`, `wait` with no job…), or a function of the file that neither reads
  `$?` nor returns a status;
- `exit $?` in a double-quoted trap: bash expands `$?` when `trap` runs,
  not when the trap fires. An escaped `\$?` is read when the trap fires,
  like `$?` in single quotes.

A trap counts when it is on `EXIT` or `0`, alone or with other signals
(`trap '…' INT TERM EXIT`), wherever it is set, in a function or a
subshell. Bash refuses `SIGEXIT`: that trap is never set. The finding points at the `exit`, in the trap string or in the
function; an exit that several traps run is reported once.

Not reported:

- a bare `exit`, a `return`, an exit in a subshell: they keep the status;
- an exit with a variable: `exit "$rc"`, `exit "$status"`;
- an `exit 0` under a condition that reads the status: `$?`, a variable it
  was saved in, or the handler's arguments
  (`trap 'cleanup $?' EXIT`, then `(( $1 == 0 )) && exit 0`);
- an exit with another status, `exit 1`: a failure stays a failure, and it
  is often on purpose, `rm -rf "$tmp" || exit 1`, or a trap that the script
  resets with `trap - EXIT` once it succeeded;
- `exit $?` after a command bashq does not know, such as a function of
  another file, which may return the saved status; after
  `wait "$pid"`, which hands on the job's status; and in
  `rm -rf "$tmp" || exit $?`, which only exits when the cleanup fails;
- traps on other signals: an `INT` or `TERM` trap that exits 130 or 143 is
  right (see [`signal-trap-without-exit`](#signal-trap-without-exit));
- a trap whose action bashq cannot read: a variable (`trap "$on_exit" EXIT`),
  a function of another file, a `$'…'` string.

**Fix it.** Do not exit in the trap: bash keeps the status. To leave a
handler function early, use `return`. When the trap must exit, save the
status first and exit with it:

```bash
cleanup() {
  local rc=$?
  rm -rf "${tmp}"
  exit "${rc}"
}
trap cleanup EXIT
```

A script that must succeed whatever happens says so with a
[disable comment](disable.md) and its reason.

## err-trap-without-errtrace

A script sets an ERR trap and never turns on `errtrace` (`set -E`). Without
it, bash does not pass the ERR trap on to functions, command substitutions
and subshells: it clears the trap when one starts and puts it back when it
returns. A command that fails in there does not run the handler where it
fails:

- under `set -e`, a failure in a function stops the script at once, and
  the handler never runs. A failure in a `( … )` or in a loop at the end
  of a pipe ends the subshell; the handler runs after it, with the line
  and the command of the subshell or of the pipeline, not those of the
  command that failed;
- without `set -e`, the failure is lost, unless it is the last command of
  the function or subshell: then the handler runs once, at the call, with
  the line of the call;
- a failure in a `$( … )` whose status nobody reads, `echo "$(cmd)"` or
  `local v=$(cmd)`, never runs it.

An error handler that logs the failing line or cleans up misses the errors
of every function.

```text
deploy.sh:3:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
```

The first `trap … ERR` of a file that sets a handler is reported (also
`trap … ERR EXIT`, signals in any order, `err` in lower case), when
errtrace is on nowhere: not in the shebang (`#!/bin/bash -eE`,
`#!/usr/bin/env -S bash -Eeuo pipefail`), not in a `set` or `shopt`
anywhere in the file, a function included (`set -E`, `set -Eeuo pipefail`,
`set -o errtrace`, `shopt -s -o errtrace`), not in a file it sources, nor
in a file that sources it.

It is reported only where errtrace changes something:

- the file, a file it sources, or a file that sources it defines a
  function. The handlers do not count: the functions a trap action names
  (`trap 'on_error $LINENO' ERR`, `trap cleanup EXIT`) and those only they
  call. Nor do the functions that set the trap, or call one that does
  (`main() { trap … ERR; … }`): their own commands after it run under the
  trap;
- or the file runs, after the trap is set, a `( … )`, a `<( … )`, a
  compound command in a pipeline (`… | while read -r line; do …; done`),
  or a `$( … )`.

These do not count, errtrace changes nothing for them:

- what runs in a condition (`if`, `while`, `until`, left of `&&` or
  `||`): bash runs no ERR trap there, errtrace or not;
- `x=$(cmd)` and `( cd dir && make )`: one command, or commands joined by
  `&&`, `||` or `|`, whose failure is the status of the assignment or of
  the subshell, which the trap sees on that line;
- a `$( … )` of one command that does not fail: `basename`, `dirname`,
  `pwd`, `echo`, `printf`, `date`, `uname`, `whoami`, `hostname`, `id`,
  `nproc`.

Not reported either: `trap - ERR` and `trap '' ERR`, a trap whose action is
a variable (`trap "$handler" ERR`), a trap set in a subshell, which only
lasts as long as the subshell, and a script whose shebang runs another
shell than bash (sh, ksh, zsh): errtrace is an option of bash.

**Fix it.** Turn errtrace on with the other options. The handler then runs
where the command fails, with its line and its command.

```bash
#!/usr/bin/env bash
set -Eeuo pipefail
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}" >&2' ERR
```

## pipefail-sigpipe

In a script with `pipefail`, a stage of a pipeline stops reading before
the end of its input: `grep -q` at its first match, `head -n 1` after its
first line. When the command that writes into it still writes after
that, the writer is killed by SIGPIPE, status 141, and `pipefail` makes
that the status of the pipeline: `if git log | grep -q fix` takes the
else branch although the fix is there, and `first=$(find . | head -n 1)`
stops a `set -e` script. It is certain when the output is more than the
pipe holds (64 KiB on Linux). A short output written at once fits in the
pipe and passes, so the tests pass and production fails; a short one
written in pieces fails at times. `set -o pipefail; seq 1000000 | head -n 1; echo $?` prints `141`.

```text
release.sh:6:30 warning grep -q stops reading at the first match: git gets SIGPIPE when its output is long, and pipefail fails the pipeline; use grep … >/dev/null, or match on a variable [pipefail-sigpipe]
```

The finding is on the reader. These readers stop early:

| Reader | Stops | Reads to the end instead |
| --- | --- | --- |
| `grep -q`, `--quiet`, `--silent`, also combined (`-qE`) or after the pattern | at the first match | `grep … >/dev/null` (GNU grep then reads the rest), `grep -c`, or a test of a variable |
| `grep -m N`, `--max-count` | after N matches | `grep … \| sed -n 1,Np` |
| `head`, with any count of lines (`-n 1`, `-1`, none) | after its lines | `sed -n 1p`, `sed -n 1,Np`, `awk 'NR <= N'` |
| `head -c N` | after N bytes | `{ head -c N; cat >/dev/null; }` |
| `sed` with a `q` or `Q` command: `sed 5q`, `sed -n '1p;q'`, `sed '/^$/q'` | at the `q` | the same script without `q`: `sed -n 1p`, `sed -n '1,/^$/p'` |
| `awk` with `exit` in a rule or in `BEGIN`: `awk 'NR == 1 { print; exit }'` | at the `exit` | a condition: `awk 'NR == 1'`, `awk '/re/ && !n++'` |
| `read` (`cmd \| read -r line`, with `lastpipe`) | after one line | `line=$(cmd \| sed -n 1p)` |

Not reported, because they read to the end: `grep` without `-q` or `-m`,
`grep -c`, `wc`, `sort`, `tail`, `cut`, `sed` without `q` or with `$q`,
`awk` whose only `exit` is in `END` or in a function, `head -n -5` (all
but the last lines), `read -d` and `read -u`. Nor are readers that fail
when they stop, `awk '… { exit 1 }'`, `sed q1` and `cmp -s`: `pipefail`
keeps the rightmost failure, theirs. A reader that takes a file
(`grep -q x file`, `head < file`) does not read the pipe at all: that is
another mistake, not this one. A `while read` loop with a `break` stops
early too, but bashq does not follow loops.

**The writer.** bashq cannot know how much a command writes, so any
command, function, loop or block just before the reader counts as able to
write a lot, except those that write little:

- `echo` and `printf`, which write once; a variable larger than the pipe
  fails too, `grep -q x <<<"$var"` reads it without a pipe;
- commands that print a line or two: `uname`, `id`, `whoami`, `hostname`,
  `date`, `pwd`, `basename`, `dirname`, `readlink`, `type`, `which`,
  `command -v`, `wc`, `sha256sum` and the other sums, `file`, `stat`,
  `git rev-parse`, `git describe`, `git config`, `git remote`, any
  `--version`, `-version` or `--help`, `docker version`; `cat` of a small
  system file: `/etc/os-release`, `/proc/version`, `/sys/…`;
- readers that bound what they write: `head`, `tail` without `-f` or
  `+N`, `grep -q`, `-c`, `-l` or `-m`. Only the stage just before the
  reader counts: in `git log | tail -n 20 | grep -q fix`, `tail` reads all
  of `git log` and writes 20 lines, which fit in the pipe;
- a filter (`tr`, `cut`, `sort`, `uniq`, `sed`, `awk`, `grep`, `tee`…)
  that reads one of the above, a here-string or a heredoc:
  `echo "$PATH" | tr ':' '\n' | grep -qx /usr/bin`;
- a writer whose output goes elsewhere (`make >build.log | …`), and a
  writer that ignores its status on purpose: `{ yes || true; } | head`.

**Where the status counts.** The pipeline is reported only where its
failure changes what the script does: in the condition of an `if`,
`while` or `until`; before `&&`, or before `||` unless it is `|| true`,
`|| :` or a test of status 141; as a statement of a `set -e` script, or
in an assignment from `$( … )` (`x=$( … )`, `a=($( … ))`) in one; as the
last command of a function or of the script, whose status it becomes.
Not reported: `local`, `export`, `declare` or `readonly x=$( … )`, which
return their own status; a `$( … )` in an argument
(`echo "$(… | head -n 1)"`, `[[ -n $( … ) ]]`) or a `<( … )`; a pipeline
that is not the last command of its `$( … )`; a statement in a script
without `set -e`; a pipeline in the background.

`pipefail` is on when the shebang or a `set` at the top level of the file
turns it on, as for [`strict-mode`](#strict-mode); a `set +o pipefail`
above the pipeline, in its function or at the top level, turns it off
again. A library that sets nothing is not checked.

**Fix it.** Let the reader read to the end, with the form of the table,
or test a variable. When the output is small for sure (one package, one
process), say so with a
[disable comment](disable.md) and its reason.

```bash
# Before: fails when git log has more than 64 KiB after the first fix.
if git log --oneline | grep -q fix; then release; fi
first=$(find . -name '*.log' | head -n 1)

# After.
if git log --oneline | grep fix >/dev/null; then release; fi
first=$(find . -name '*.log' | sed -n 1p)
```

A writer that never ends (`yes`, `tail -f`, `journalctl -f`,
`kubectl logs -f`, a command that reads `/dev/urandom` or `/dev/zero`)
only stops by SIGPIPE, and reading to the end would hang: the message
then asks to ignore its status on purpose.

```bash
password=$({ tr -dc 'A-Za-z0-9' </dev/urandom || true; } | head -c 32)
```

## polling-without-timeout

A `while` or `until` loop waits for something outside the script, a
service, a file, a job, and nothing ends it when that never comes. The day
the database does not start or the file is never written, the script hangs,
and the deploy or the CI job with it, until something kills it, with no
message to say what it waited for.

```text
deploy.sh:31:3 warning this loop waits for curl with no count and no deadline: it hangs forever when the condition never holds; count the tries, or check a deadline with $SECONDS [polling-without-timeout]
```

A loop is reported when all of these hold, one finding per loop, at its
`while` or `until`:

- **Its condition reads the world outside the script**: a command
  (`until curl …`, `while ! pg_isready`, `until out=$(curl …)`), a pipeline
  whose first command is one (`kubectl get pods | grep -q Running`), a file
  test (`[[ -f … ]]`, `[ ! -S … ]`, any of `-e -f -d -s -S -p -b -L…`), a
  command substitution in a test (`[[ $(docker inspect …) == healthy ]]`),
  a port opened with `/dev/tcp`, or a function of the file whose last
  command is one of these. In a `&&` or `||` list, every branch must be
  one: a variable next to a command may be a flag that ends the loop.
- **Its body waits**: it runs `sleep`, and nothing else than output
  (`echo`, `printf`, a function whose name says it logs: `log`,
  `log_info`, `ui::warn`), counters and tests, directly or through
  functions of the file.
- **Nothing bounds it**, as below.

| Bound | Where |
| --- | --- |
| a counter or a clock: arithmetic `(( tries++ < 30 ))`, a test on numbers `[[ $i -lt $max ]]`, `$SECONDS`, `$EPOCHSECONDS`, `date` | anywhere in the condition, joined with `&&` or `\|\|` |
| a test on a number, even before a command bashq cannot read: `(( SECONDS < deadline )) \|\| die` | in the body |
| `break`, `return`, `exit`, in an `if` on a counter or not; `break 2` or `continue 2` from a nested loop, when it reaches the loop | in the body |
| a function of the file that counts or exits | called in the condition or the body |
| the loop runs in the background (`{ until …; done; } &`), or in a function the file runs in the background (`wait_db &`) or under `timeout` (`timeout 60 bash -c wait_db`) | around the loop |

A `break` in a nested loop only leaves that loop, and in a subshell
`( … )` or a pipeline it leaves nothing, and bash goes on: in a subshell
after "only meaningful in a `for', `while', or `until' loop", in a pipeline
(`… | break`) without a word. Neither is a bound. A
`continue 2` with no loop around the one checked starts it again. A
counter that only counts, `(( tries++ ))` or `tries=$((tries + 1))` with no
test, bounds nothing.

Not reported:

- a constant condition, `while true`, `until false`: it is
  [`unbounded-loop`](#unbounded-loop)'s;
- a loop on the script's input or its own state: `while read -r line`,
  `getopts`, a test on a variable (`[[ $status != done ]]`), a variable the
  body sets (`until [[ -f part$i ]]` with `i=$((i + 1))`), `echo "$out" |
  grep`;
- a loop on the script's own background job, `kill -0 "$pid"` or
  `ps -p "$pid"` with `pid=$!`: it waits no longer than `wait` would;
- a loop with no `sleep`, or whose body does other work between its
  sleeps (`docker compose up`, `du`, a command or a function of another
  file): a worker or a monitor, not a wait;
- a loop in a string: `timeout 60 bash -c 'until …; done'` is bounded, and
  is not a loop of the file.

A bound bashq cannot see, the script run under `timeout` by its caller,
the `timeout-minutes` of a CI step, a watchdog that kills the script, a
function of another file that exits, goes in the [baseline](baseline.md),
or better, in the loop, where every run gets it.

**Fix it.** Check a deadline, and fail with a message that says what did
not come:

```bash
# Before
while ! pg_isready -h db; do sleep 1; done

# After: 60 seconds, then a clear error
deadline=$((SECONDS + 60))
while ! pg_isready -h db; do
  ((SECONDS < deadline)) || { echo "db not ready after 60s" >&2; exit 1; }
  sleep 1
done
```

Or put the whole loop under a timeout:
`timeout 60 bash -c 'until pg_isready -h db; do sleep 1; done'`.

## getopts-optind

A function runs `getopts` without `local OPTIND`. `getopts` keeps its place
in the global `OPTIND`: the first call of the function leaves it past its
options, and the next call starts there. That call ignores its options, or
reads its operands as options: after `f -v`, `f -v` sees no `-v`, and after
`f -a file`, `f file -b` takes `-b` for an option.

```text
lib/log.sh:6:9 warning getopts in log::say without local OPTIND: the next call of log::say starts where this one stopped, and ignores its options; add local OPTIND at the top of log::say [getopts-optind]
```

The first `getopts` of the function is reported (`command getopts` and
`builtin getopts` too), once per function, unless the function's own body
resets `OPTIND`, before or after the `getopts`:

- a declaration: `local OPTIND`, `local OPTIND=1`, `local OPTIND OPTARG opt`,
  `declare OPTIND`, `typeset OPTIND`;
- an assignment, `OPTIND=1` or `(( OPTIND = 1 ))`, or `unset OPTIND`. One
  after the loop counts too, though a `return` before it skips it.

Not reported:

- `getopts` at the top level, which runs once, and `getopts` in a subshell,
  `f() ( … )`, `( … )` or `$( … )`, whose `OPTIND` dies with it. A function
  declared inside another is checked on its own.
- A function the script runs once: the file calls it once, outside any
  loop, from the top level of a script (`main "$@"`, a branch of a `case`,
  a dispatch such as `"cmd_$1" "$@"`), from a function that resets
  `OPTIND`, or from a function that runs once itself. It is reported when
  `OPTIND` may have moved before that call: the script runs `getopts` at its
  top level too, or calls another such function before it in the same list
  of commands (`parse_global "$@"; parse_cmd "$@"`). In a library, as
  defined for [`library-side-effects`](#library-side-effects), a call from
  the top level does not count: other files call its functions too.

A parser called once from a function that declares `local OPTIND`, to read
it after (`shift $((OPTIND - 1))`), must not declare it itself: that is why
it is not reported.

**Fix it.** Declare it at the top of the function. It needs no value: a new
local `OPTIND` starts `getopts` over, and the caller's comes back when the
function returns.

```bash
log::say() {
  local OPTIND opt newline=1
  while getopts 'n' opt; do
    case "${opt}" in
    n) newline=0 ;;
    *) return 2 ;;
    esac
  done
  shift $((OPTIND - 1))
  printf '%s' "$*" >&2
  ((newline == 0)) || printf '\n' >&2
}
```

## getopts-without-shift

`getopts` reads the options but does not remove them. After the
`while getopts` loop, `$1` is still the first option, not the first
operand, and `$#` still counts the options, until the script runs
`shift $((OPTIND - 1))`. Forget it, and `release.sh -n build` takes `-n`
for the directory to release.

```text
release.sh:13:5 warning $1 is read after getopts without shift $((OPTIND - 1)): it is still the first option, not the first operand; shift the options away after the loop [getopts-without-shift]
```

In each function, and in the code outside functions, the first read of the
positional parameters after a `while getopts` loop is reported, when
nothing moves the parameters between the loop and the read. A read is:

- `$1`…`$9`, `${10}`, in any form: `${1:-…}`, `${#1}`;
- `$#`;
- `$@` or `$*` as a whole word, quoted or not: `main "$@"`,
  `files=("$@")`, `for f in "$@"`, `"${@:2}"`;
- `for f; do` and `select f; do`, which loop over `"$@"`;
- `shift` and `shift 2`, which drop options rather than operands.

Not a read:

- a read that uses `OPTIND` in the same command, test or arithmetic:
  `"${@:OPTIND}"`, `${!OPTIND}`, `[ $# -ge "$OPTIND" ]`,
  `$(( $# - OPTIND + 1 ))`, `for (( i = OPTIND; i <= $#; i++ ))`;
- `$0`, the code inside the loop (`$OPTARG`, an error message), and the
  words of `getopts` itself (`getopts spec opt "$@"`);
- the last argument, `${!#}` or `${@: -1}`, and a slice from a computed
  offset, `"${@:$i}"`;
- `$@` or `$*` within a longer string (`"called with: $*"`), or in a
  command that runs the script again (`exec sudo "$0" "$@"`): the whole
  command line is wanted there.

The parameters are moved by any `shift` by an expansion, even under a
condition: `shift $((OPTIND - 1))`, `shift "$((OPTIND-1))"`,
`(( OPTIND > 1 )) && shift $((OPTIND - 1))`, `shift $(expr $OPTIND - 1)`,
`shift "$n"`; by `set -- …`, which replaces them; by an `eval` of a
`shift` or a `set`.

A read that cannot run after the loop is not looked at: in the `else` of
the `if` whose `then` holds the loop, in a later item of the `case` whose
item holds it, or past the end of the subshell that holds it. Nor are the
functions declared in the scope, which have parameters of their own: a
loop in a function `parse` says nothing of the code that calls it.

Loops not checked:

- a loop that shifts or sets the parameters in its body;
- `getopts` on other words than the arguments: `getopts spec opt "${args[@]}"`;
- a loop in a pipeline, which runs in a subshell and loses `OPTIND`;
- a loop whose every option ends the script: its body is a `case` whose
  every item, a catch-all `*` or `\?` among them, ends with `exit`,
  `return`, or a call to a function of the file that does. When such a
  loop ends, no option was given: only a `--` can be left in `$1`.

**Fix it.** Shift the options away right after the loop. In a function,
also declare `local OPTIND` ([`getopts-optind`](#getopts-optind)).

```bash
while getopts 'nt:' opt; do
  case $opt in
    n) dry_run=1 ;;
    t) tag=$OPTARG ;;
    *) exit 2 ;;
  esac
done
shift $((OPTIND - 1))
dir=${1:?usage: release.sh [-n] [-t tag] <dir>}
```

## option-not-restored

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

## interactive-command

A command asks a question, opens an editor or needs a terminal. In CI,
cron, a Dockerfile or over ssh there is no terminal and nobody to answer:
the command waits until the job times out, or gives up at once. `apt-get`
reads no answer and aborts, `docker run -it` refuses to start, `git commit`
finds no editor.

```text
setup.sh:12:3 warning apt-get install asks for confirmation: with no terminal the script hangs or fails; add -y [interactive-command]
```

One finding per command:

| Command | Waits for | Does not wait with |
| --- | --- | --- |
| `apt-get`, `apt` `install`, `remove`, `purge`, `upgrade`, `dist-upgrade`, `full-upgrade`, `autoremove`, `build-dep`… | "Do you want to continue?" | `-y`, `--yes`, `--assume-yes`, `-qq` (or `-q -q`, `-q=2`), `-s` and the other no-action options |
| `yum`, `dnf`, `microdnf` `install`, `remove`, `erase`, `update`, `upgrade`, `downgrade`, `reinstall`, `autoremove`… | "Is this ok [y/N]" | `-y`, `--assumeyes` |
| `zypper` `install`, `remove`, `update`, `dist-upgrade`, `patch` (`in`, `rm`…) | "Continue?" | `-n`, `--non-interactive` before the subcommand; `-y`, `--no-confirm` after it |
| `pacman -S`, `-R`, `-U` | "Proceed with installation?" | `--noconfirm`; `-S` that only refreshes (`-Sy`) or searches (`-Ss`, `-Si`) |
| `terraform`, `tofu` `apply`, `destroy` | "Enter a value:" | `-auto-approve`, or a saved plan: `terraform apply tfplan` |
| `git commit` | an editor for the message | `-m`, `-F`, `-C`, `--fixup=<commit>`, `--no-edit` |
| `git tag -a`, `-s`, `-u` | an editor for the message | `-m`, `-F` |
| `git rebase -i` | an editor for the todo list | `GIT_SEQUENCE_EDITOR` |
| `docker run`, `docker exec` with `-i` and `-t` (`-it`, `--interactive --tty`) | a terminal on its input | `-d`; `-t` or `-i` alone |

`DEBIAN_FRONTEND=noninteractive` does not answer apt: it is for debconf's
questions, not apt's. Neither does `< /dev/null`: apt reads no answer and
aborts. apt asks when it does more than it was told, when it installs a
dependency or removes a package: `apt-get install curl` on a
machine that has curl's dependencies goes on without asking, so the same
line passes on one image and hangs on the next. Not reported:

- input piped in or read from a file: `yes | apt-get install …`,
  `echo yes | terraform apply`, a function called with `yes | install`;
- an argument that may hold options bashq cannot see: `"$@"`,
  `"${opts[@]}"`, `$APT_OPTS`, `$(…)`. Options assigned in the file
  (`APT_OPTS='-y'`) are read;
- a file that answers some other way: `Assume-Yes` or `APT_CONFIG` for
  apt, `assumeyes` for dnf, `TF_CLI_ARGS`, an editor set with `GIT_EDITOR`,
  `GIT_SEQUENCE_EDITOR`, `EDITOR`, `VISUAL` or `core.editor`;
- a script written for a person: it reads its input itself (`read`,
  `select`) or tests for a terminal (`[ -t 0 ]`, `tty`); and a command
  that runs only after a test for a terminal, for `CI` or for a variable
  like `INTERACTIVE` or `ASSUME_YES`: `[[ -t 0 ]] && docker exec -it app make`;
- `docker -it` that runs the image's command, a shell, a REPL, a database
  client or an editor, for a person: `docker exec -it app bash`,
  `docker exec -it db psql`, `rails console`. With `sh -c`, `psql -c`, a
  script or any other program it is reported; and always when its input
  comes from a pipe or a file, where docker refuses to start:
  `docker exec -it db psql < dump.sql`;
- a function of the file or a bashx `mock` with the command's name, and
  the same words in a string or a heredoc;
- `ssh-keygen` without `-N`: with its input closed, as in CI, it takes an
  empty passphrase without waiting, and in a script for a person the
  question is wanted. `podman -it` only warns. `git merge` opens no editor
  without a terminal.

Settings outside the script (`/etc/apt/apt.conf.d`, `~/.gitconfig`, a
`TF_CLI_ARGS` set by the CI) cannot be seen from it: bashq asks for the
option on the command line, where every run gets it.

**Fix it.** Answer on the command line: `apt-get install -y`,
`dnf install -y`, `zypper --non-interactive install`,
`pacman -S --noconfirm`, `terraform apply -auto-approve` (or apply a saved
plan), `git commit -m`, `git commit --amend --no-edit`, `git tag -a -m`,
`GIT_SEQUENCE_EDITOR=: git rebase -i`. Drop `-t` from `docker run -it`, and
`-i` too when the command reads no input.

```bash
# before
apt-get install curl
docker exec -it db psql -U app -c 'select 1'
# after
apt-get install -y curl
docker exec db psql -U app -c 'select 1'
```

## undefined-function

A function in a namespace, `deploy::switch`, is called, and no file
defines it. Bash finds out only when it runs the line: the call fails with
`command not found` (status 127), often in a branch that rarely runs, after
a rename or with a typo. ShellCheck reads one file at a time and cannot see
it; bashq reads every file of the run.

```text
bin/deploy:7:3 warning deploy::swtich is not defined in any file: the call fails with command not found; did you mean deploy::switch? [undefined-function]
lib/net.sh:12:5 warning net::cleanup is not defined in any file analysed: the call fails with command not found [undefined-function]
```

Only names with `::` are checked: no program on the PATH is named so, so
the name can only be a function's. A call is reported when:

- no analysed file defines a function of that name: at the top level, in
  a branch, in another function, in any file, sourced by the caller or not;
- the namespace is the project's: an analysed file defines a function
  `deploy::…` (for `a::b::c`, `a::b::…`). The API of a library left out of
  the run is not, so a test that calls bashx's `test::cases` or
  `mock::calls` without `bashx.sh` in the run is not reported.

The suggestion is the function of the same namespace one or two edits away
(Levenshtein), when there is one; among several, a swap of two letters
counts as one edit (`log::wran`: `log::warn`, not `log::run`).

Besides a command, bashq reads as calls:

| Where | Example |
| --- | --- |
| the action of a `trap` | `trap 'rm -f "$tmp"; deploy::cleanup' EXIT` |
| the code of an `eval` | `eval 'deploy::setup'` |
| an argument that a function of the project runs as a command: it runs `"$1"`, `"$2"`…, or `"$@"` after a fixed number of `shift` at the top of its body | `retry 3 deploy::fetch`, with `retry() { local n=$1; shift; …; "$@"; }` |

Not reported:

- a name built at run time: `"deploy::$action"`, `deploy::"$step"`;
- a name written anywhere else in the analysed code, other than as the
  command: in a check that it exists
  (`declare -F deploy::hook >/dev/null && deploy::hook`, `type -t`,
  `command -v`), an argument (`mock deploy::fetch`,
  `register deploy::build`), a string, a heredoc, an
  `alias deploy::log=…`. That code may define the function, or call it
  only when it exists;
- a name that a string defines at run time:
  `eval "config::get_${key}() { …; }"` defines every `config::get_…`;
- the calls of a file that may load functions bashq does not see: it, or
  a file it sources (transitively), sources a path that is not an analysed
  file (`source "$HOME/.deployrc"`, `. /etc/os-release`, `source "$f"`,
  `source <( … )`), or evals the output of a command
  (`eval "$(tool init bash)"`); and the calls of a library (no shebang)
  that only such files source, since it runs in their shell. A test file
  that sources a test framework left out of the run is such a file, and so
  is a helper library only tests source; a library that a script sources
  too is still checked. A sourced path is matched on its literal end
  (`"$(dirname "$0")/../lib/log.sh"` is `lib/log.sh`), and `source "$0"`
  is the script itself;
- anything, in a project that defines `command_not_found_handle`: it runs
  instead of the error.

Analyse the whole project in one run (`bashq check .`): a function defined
only in a file left out looks undefined.

**Fix it.** Correct the name, or define the function. A hook that the
scripts using a library may define or not: call it only when it exists.

```bash
if declare -F deploy::post_hook >/dev/null; then
  deploy::post_hook
fi
```

## source-not-found

`source` or `.` reads a file from the script's own directory, and the file
is not there: it was renamed, moved, or never committed. The script fails
at that line. With `set -e` it stops; without, it goes on with none of the
file's functions and variables, and fails further on, far from the cause.
ShellCheck does not tell it apart: it gives any file it does not follow
SC1091, at info level, which `-S warning` hides, and with `-x` it resolves
the path from the current directory: run from another directory that has a
`lib/log.sh`, it finds nothing wrong.

```text
deploy.sh:4:1 warning lib/log.sh is sourced from the script's directory but does not exist: the script fails at this line; fix the path [source-not-found]
```

The path is resolved from the directory of the analysed file, on disk, when
it starts with an anchor to that directory and goes on with literal text:

| Anchor | Example |
| --- | --- |
| `BASH_SOURCE` | `"${BASH_SOURCE%/*}/lib/log.sh"`, `"${BASH_SOURCE[0]%/*}/…"`, `"$(dirname "${BASH_SOURCE[0]}")/…"`, `"$(dirname "$BASH_SOURCE")/…"` |
| `$0`, in a file with a shebang | `"$(dirname "$0")/…"`, `"${0%/*}/…"` |
| `cd … && pwd`, `realpath`, `readlink -f` of one of these | `"$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/lib/log.sh"`, `"$(dirname "$(realpath "$0")")/…"` |
| a variable set once from one of these, by a statement of its own, at the top level or in the function that sources | `SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"`, then `source "$SCRIPT_DIR/lib/log.sh"` or `"${SCRIPT_DIR}/../lib/log.sh"` |

A file without a shebang may be sourced, and its `$0` is then the script
that sources it: `$0` is followed only in a file with one. The finding is
on the `source` command; the path it shows is relative to the script's
directory.

Not reported:

- a path with any other expansion (`"$LIB_DIR/log.sh"` from the
  environment, `"lib/$name.sh"`), a glob, or a variable set twice, in a
  branch, read from input, or also set by a file the script sources;
- in a library (no shebang), a variable of its top level used in its
  functions: they run when the caller calls them, after it may have set a
  global of the same name;
- a relative path (`source lib/log.sh` reads from the current directory:
  [`source-from-untrusted`](#source-from-untrusted) reports it), an absolute
  path (it exists on the machine that runs the script, not in the
  repository), a process substitution;
- shell code embedded in a workflow, a Dockerfile or a Makefile, which has
  no directory of its own, and a file analysed through a symlink, which may
  run from the directory of the link;
- a source whose failure is handled or expected: `source … || true`,
  `if source …`, `source … && …`, and `source … 2>/dev/null`, which only
  hides the message (with `set -e` the script still stops). With
  `source … || exit 1` the script still stops: it is reported;
- a file the script tests or writes: `[[ -f $f ]] && source "$f"`, a test
  of its directory, `curl -o "$DIR/log.sh"`, `./configure > env.sh`, or a
  command given the same path;
- a file that is not meant to be committed: a hidden file or directory
  (`.env`, `.venv/bin/activate`), a virtualenv's `activate`,
  `node_modules`, a file with a template next to it (`config.sh.example`,
  `config.sample.sh`, `env.sh.in`…), a file a `.gitignore` of the
  repository matches, a file outside the git repository of the script, a
  file in an empty directory (a submodule not checked out).

**Fix it.** Correct the path, or commit the file. When the file may be
missing on purpose, test it first:

```bash
if [[ -f "${SCRIPT_DIR}/config.sh" ]]; then
  source "${SCRIPT_DIR}/config.sh"
fi
```

## dollar-zero-path

The code finds its own directory from `$0`. `$0` is the name of the script
bash runs, not of the file the code is in. In a file that is sourced, a
library or a script that a test loads with `source`, `$0` is the script
that sourced it, or `bash`: `dirname "$0"` is another directory, and the
files the code loads from there are not found. `${BASH_SOURCE[0]}` names
the file the code is in, whether it is run or sourced.

```text
release.sh:4:20 warning dirname "$0" gives the directory of the script bash runs, not of this file: it is wrong when this file is sourced, by a test or another script; use dirname "${BASH_SOURCE[0]}" [dollar-zero-path]
```

Reported, one finding per `$0`, on the `$0`:

- `$0` given to `dirname`, `realpath` or `readlink` (also `grealpath`,
  `greadlink`), in any form: `dirname "$0"`, `dirname -- $0`,
  `readlink -f "${0}"`. `cd "$(dirname "$0")"` and
  `"$(cd "$(dirname "$0")" && pwd)"` are reported once;
- `${0%/*}`, quoted or not.

Not reported:

- `$0` as the name of the program: messages (`echo "usage: $0 <host>"`),
  `basename "$0"`, `${0##*/}`, a file named after it (`"$0.lock"`);
- `$0` as the script itself: `exec "$0" "$@"`, `bash "$0"`, `sudo "$0"`,
  `source "$0"`, `tail -n +5 "$0"`;
- the fallback `${BASH_SOURCE[0]:-$0}`, and a `$0` under a condition on
  `BASH_SOURCE`, `BASH_VERSION` or `ZSH_VERSION`, in an `if` or after `&&`
  or `||`: there `$0` is chosen for a script run directly
  (`[[ ${BASH_SOURCE[0]} == "$0" ]] && cd "$(dirname "$0")"`) or for another
  shell;
- `$0` in a heredoc body (a generated script, a bashx `mock` or
  `test::cases` table) or in single quotes (`bash -c '… "$0"' "$f"`);
- a file whose shebang runs another shell than bash (`#!/bin/sh`): `dash`
  has no `BASH_SOURCE`.

A `$0` first copied into a variable (`self=$0`) is not followed.

**Fix it.** Put `${BASH_SOURCE[0]}` in place of `$0` (bash 3.0 and later).
In a function too, it is the file that defines the function.

```bash
# before
source "$(dirname "$0")/lib/common.sh"
# after
source "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"
```

## tls-verification-disabled

A command is told not to check the TLS certificate of the server. Anyone on
the network path (a café Wi-Fi, a compromised proxy, a hostile CI runner
neighbour) can then pose as the server and send what they like: a
different binary, a different package, a different answer. The severity is
`error`.

```text
install.sh:12:6 error curl --insecure does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
```

Reported:

| Form | Example |
| --- | --- |
| curl | `curl -k`, grouped (`curl -sSkL`), `curl --insecure` |
| wget | `wget --no-check-certificate` |
| git | `git -c http.sslVerify=false …`, `git config [--global] http.sslVerify false` (also `0`, `no`, `off`) |
| environment | `GIT_SSL_NO_VERIFY` set to anything (git turns checking off whatever the value, even `false`), `NODE_TLS_REJECT_UNAUTHORIZED=0`, `PYTHONHTTPSVERIFY=0` (read by the Pythons that apply PEP 493, such as Red Hat's; python.org's and Ubuntu's ignore it): assigned, exported, as a command prefix or through `env` |
| package managers | `pip install --trusted-host …`, `npm`/`yarn`/`pnpm config set strict-ssl false` |
| Kubernetes | `kubectl`, `helm`, `oc` with `--insecure-skip-tls-verify` (or `=true`) |

Short options are parsed: the `k` in `curl -o key.txt` or `curl -H k` is a
value, not `-k`. Commands are read through `sudo` and `env`. Text (`echo
'curl -k'`, comments) is never a command.

**Fix it.** Fix the certificate of the server, or trust its CA:
`curl --cacert ca.pem`, `git config http.sslCAInfo ca.pem`,
`NODE_EXTRA_CA_CERTS=ca.pem`, `pip --cert ca.pem`.

## host-key-verification-disabled

ssh, or a tool that runs it, is told not to check the host key. The first
connection then trusts whoever answers, and so does every later one: a
machine in the middle gets the session, the commands and the files. The
severity is `error`.

```text
sync.sh:8:8 error StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
```

Reported in the arguments of `ssh`, `scp`, `sftp`, `autossh`, `sshfs`,
`rsync` (in `-e "ssh -o …"`), `mosh` and `git`, and in the value of
`GIT_SSH_COMMAND` and `RSYNC_RSH`: `StrictHostKeyChecking=no` (or `off`,
`false`, `StrictHostKeyChecking no`, glued `-oStrictHostKeyChecking=no`)
and `UserKnownHostsFile=/dev/null`, which forgets every key: each
connection is a first one, trusted with `accept-new`, asked about again on
a terminal (without one, it is refused). One finding per command.

Not reported: `StrictHostKeyChecking=accept-new`, which trusts a host on
the first connection only and still rejects a changed key, and `=yes`.

**Fix it.** Record the host key once, after checking its fingerprint, and
commit or provision the `known_hosts` file:

```bash
ssh-keyscan -t ed25519 deploy.example.com >> ~/.ssh/known_hosts
ssh-keygen -lf ~/.ssh/known_hosts   # compare with the fingerprint the host's admin published
```

## clear-text-protocol

A download, a clone or a package installation goes over `http://` or
`ftp://`, or a tool that only speaks clear text runs. Anyone on the network
can read what goes through, passwords included, and change what comes
back.

```text
fetch.sh:4:6 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https [clear-text-protocol]
```

Reported:

- an `http://` or `ftp://` URL given to `curl`, `wget`, `aria2c`, `axel`,
  `git` (`clone`, `remote add`, `fetch`…), `svn`, `hg`, `pip`, `npm`,
  `yarn`, `pnpm`, `gem` or `bundle`, as an argument or as the value of an
  option (`--index-url=http://…`, `--registry http://…`), even when the host
  is a variable (`"http://${host}:8080/health"`);
- the clear-text tools `telnet`, `ftp`, `tftp`, `rsh`, `rlogin` and `rcp`.

Not reported: this machine (`localhost`, `127.*`, `[::1]`, `*.localhost`),
where nothing crosses a network; URLs in text: `echo`, comments, heredocs.

**Fix it.** Use `https://` (or `sftp`, `scp`, `ssh` instead of `ftp`,
`rcp`, `telnet`). For a server that only has http, download over https from
elsewhere, or check a signature or a checksum published over https.

## remote-dynamic-code

A string built at run time runs as code on another host, as another user,
or in a container: the shell over there parses the values again, so a
value with a space, a quote or a `;` changes the command. This is
[`dynamic-code`](#dynamic-code) across a boundary.

```text
release.sh:14:3 warning ssh runs a string built at run time on the host, whose shell parses the values again: quote them with printf %q, or pass them to a script on the host [remote-dynamic-code]
```

Reported:

- `ssh host "…$x…"`: a remote command with an expansion. ssh's options and
  their values (`-p 2222`, `-i key`, `-o …`, `-l user`) are skipped to find
  the host; a variable host with a static command (`ssh "$host" uptime`) is
  fine;
- `su -c "…$x…"`, `su --command="…$x…"`;
- `docker`/`podman exec … sh -c "…$x…"`, `kubectl`/`oc exec … -- bash -c "…$x…"`,
  `xargs sh -c "…$x…"`;
- `find … -exec sh -c '…{}…'`, `xargs -I{} sh -c '…{}…'`: the file name is
  put inside the code, where a name like `a';rm -rf ~;'` runs.

Not reported: static code (`su app -c 'deploy --all'`), values passed as
arguments (`find … -exec sh -c 'gzip "$1"' _ {} \;`), and `sudo sh -c
"$x"`, which [`dynamic-code`](#dynamic-code) already reports.

**Fix it.** Pass the values as arguments, never inside the code:
`sh -c 'cd "$1" && make' _ "$dir"`. Over ssh, where the command is always a
string, quote each value for the remote shell with `printf %q`:

```bash
ssh "$host" "cd $(printf %q "$dir") && make"
```

or put the code in a script on the host and pass it the values.

## secret-on-command-line

A password or a token is in the arguments of a command. Every user of the
machine can read the arguments of every process (`ps`, `/proc/*/cmdline`),
and CI systems, audit logs and shell histories record them. It does not
matter whether the secret is written in the script or comes from a
variable: once expanded, it is on the command line. Some tools, `curl -u`
for one, blank a password in their own arguments once started: it is
there until then, and anything that records the commands run (auditd,
`strace`) still sees it. The severity is `error`.

```text
backup.sh:7:13 error mysqldump --password puts a secret on the command line, where any user can read it with ps: set MYSQL_PWD or use --defaults-extra-file [secret-on-command-line]
```

Reported:

| Command | Form | Instead |
| --- | --- | --- |
| `mysql`, `mariadb`, `mysqldump`, `mysqladmin` | `-p"$pw"` (glued), `--password=…` | `MYSQL_PWD`, `--defaults-extra-file` |
| `curl` | `-u user:pass`, `--user …:…`, `-H "Authorization: …"` (also `X-Api-Key`, `Private-Token`, `Cookie`…) | `.netrc` (`--netrc-file`), `-K config`, `-H @file` |
| `sshpass` | `-p "$pw"` | `sshpass -e` (`SSHPASS`), `-f file` |
| `wget` | `--password=`, `--http-password=`, `--ftp-password=`, `--proxy-password=` | `.netrc`, `.wgetrc`, `--ask-password` |
| `docker`, `podman`, `helm`, `nerdctl` | `login -p …`, `login --password …` | `--password-stdin` |
| `htpasswd` | `-b` | `htpasswd -i` (standard input) |
| `openssl` | `-pass pass:…`, `-passin pass:…`, `-passout pass:…` | `pass env:VAR`, `pass file:path`, `pass stdin` |
| any command | a URL with a password, `"postgresql://app:$pw@db/app"`, `"https://bot:${TOKEN}@github.com/…"` | `.pgpass`, a git credential helper |

Not reported: `mysql -p` alone and `curl -u user` alone, which prompt;
`docker run -p 8080:80`, a port; and literal secrets that
[`hardcoded-secret`](#hardcoded-secret) reports already (`--password=hunter2`,
a URL with a literal password): fixing that finding fixes this one.

**Fix it.** Give the secret through the environment, a file readable by
the user only, or standard input, as each tool allows (the last column).

## secret-echoed

`echo`, `printf` or `logger` prints a variable named like a secret
(`TOKEN`, `DB_PASSWORD`, `API_KEY`…, the names of
[`hardcoded-secret`](#hardcoded-secret)), its length included. The value
ends up on a screen, in a terminal scrollback, in CI logs that many people
read and that are kept for months, in syslog.

```text
release.sh:21:3 warning echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]
```

Reported when the output goes to the terminal, to standard error
(`>&2`, `/dev/stderr`), or to a file ending in `.log`, and always for
`logger`.

Not reported:

- a pipe into a command: `echo "$TOKEN" | docker login --password-stdin`
  is how a secret should be passed;
- a redirection to another file: writing a secret into a configuration or
  a credentials file (`> "$HOME/.token"`, `>> .env`) is how it is stored;
- `printf -v var …`, and `$( echo … )`, whose output is captured;
- `${TOKEN:+set}` and `${TOKEN+set}`, which print their word, never the
  value.

**Fix it.** Say that the secret is set, not what it is:

```bash
if [[ -n "${GITHUB_TOKEN:-}" ]]; then echo "GITHUB_TOKEN is set"; else echo "GITHUB_TOKEN is missing"; fi
```

Not `${GITHUB_TOKEN:-missing}`: when the token is set, that is the token.

## secret-read-visible

`read` reads a secret without `-s`: what the user types is shown on the
screen, to anyone looking at it or at a recording of the session.

```text
setup.sh:5:3 warning read shows DB_PASSWORD on the screen as it is typed: use read -s [secret-read-visible]
```

Reported: `read` without `-s` (alone or grouped: `-rs`, `-srp`) into a
variable named like a secret, or after a prompt that asks for one
(`-p 'Password: '`, also passphrase, token, secret, API key, PIN).

**Fix it.** `read -rsp 'Password: ' password; echo`: `-s` hides the
input, and the `echo` ends the line the user did not see.

## xtrace-with-secrets

`set -x` prints every command before it runs, its expansions done: a
secret in a command, or assigned to a variable, is printed on standard
error, and lands in the CI log.

```text
publish.sh:3:1 warning set -x prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets [xtrace-with-secrets]
```

The file is read in source order. `set -x`, `set -o xtrace` (also grouped:
`set -eux`) and `-x` in the shebang (when the script runs as a program,
`./publish.sh`: `bash publish.sh` ignores the shebang) turn tracing on; `set +x` and
`set +o xtrace` turn it off. A `set -x` is reported, once, when a secret
variable (named like one, see [`hardcoded-secret`](#hardcoded-secret)) is
read or assigned while it is on. A secret used between `set +x` and the
next `set -x` is fine. Source order is an approximation: a function
defined before `set -x` but called after it is traced too, and is not
reported.

**Fix it.** Trace only what needs it, and turn tracing off around the
secrets:

```bash
set +x
npm config set //registry.npmjs.org/:_authToken "$NPM_TOKEN"
set -x
```

## weak-hash

md5 or sha1 checks the integrity of a download. Both are broken: anyone
who can change the file can make another one with the same digest, so the
check passes on a file you did not mean to run.

```text
install.sh:9:1 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
```

Reported: `md5sum`, `md5`, `sha1sum`, `sha1`, `shasum` without `-a` or
with `-a 1` (its default is sha1), `openssl md5`, `openssl sha1`,
`openssl dgst -md5`/`-sha1`, when they check digests (`-c`, `--check`) or
when the file downloads something (`curl`, `wget`, `fetch`, `aria2c`,
`scp`, `rsync`).

Not reported: md5 or sha1 used to notice a local change (a configuration
file edited since the package installed it), where nobody crafts the
input; `sha256sum`, `shasum -a 256`, `openssl dgst -sha256`.

**Fix it.** `sha256sum -c app.tar.gz.sha256`, or better, check a signature
(`gpg --verify`, `cosign verify-blob`, `minisign -V`).

## weak-cipher

openssl encrypts with a broken cipher, or derives the key from a password
the fast, old way. The data can be decrypted without the key. The severity
is `error`.

```text
backup.sh:12:13 error des3 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
backup.sh:15:1 error openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000 [weak-cipher]
```

Reported in `openssl` commands:

- a broken cipher: DES and triple DES (`-des`, `-des3`, `-des-ede3-cbc`…),
  RC2, RC4, Blowfish (`-bf`), CAST, SEED, IDEA, as an option or a
  subcommand (`openssl rc4`), also protecting a key (`openssl genrsa
  -des3`);
- the ECB mode (`-aes-128-ecb`), which encrypts equal blocks the same way
  and lets the shape of the data show through;
- `openssl enc` with a cipher and a password but neither `-pbkdf2` nor
  `-iter`: the key is one round of hashing of the password.

Not reported: `-aes-256-cbc -pbkdf2`, `openssl enc` with a raw key
(`-K`), `openssl enc -base64` alone, which only encodes.

**Fix it.** `openssl enc -aes-256-cbc -pbkdf2 -iter 600000 …`, or a tool
made for files: `age`, `gpg --symmetric`.

## insecure-random

`$RANDOM` makes something that must be unguessable. It has 32768 values
and comes from a generator seeded with the process ID and the time: an
attacker tries them all in a second.

```text
provision.sh:6:1 warning $RANDOM makes db_password: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32) [insecure-random]
```

Reported:

- an assignment of a value using `$RANDOM` (or `RANDOM` in `$(( … ))`) to
  a variable named like a secret: password, passphrase, secret, token,
  key, salt, nonce, OTP, PIN, session ID, cookie;
- a path in `/tmp`, `/var/tmp` or `/dev/shm` named with `$RANDOM`
  (`/tmp/build.$RANDOM`): another user guesses it and creates it first;
- `$RANDOM` hashed into something that looks random
  (`echo $RANDOM | md5sum`): still 32768 values.

Not reported: `$RANDOM` for jitter or a port (`sleep $((RANDOM % 5))`),
and `$SRANDOM` (bash 5.1), which reads the system's cryptographic
generator.

**Fix it.** `openssl rand -hex 32`, `head -c 32 /dev/urandom | base64`,
`$SRANDOM` in bash 5.1 and later; `mktemp` for temporary files.

## permissive-permissions

A mode lets any user write: `chmod 777`, `chmod -R 0666`, `chmod o+w`,
`chmod a=rwx`, `install -m 777`, `mkdir -m 0777`, or `umask 000`, which
gives every file the script creates afterwards to everyone. Another user
can then change a script, a configuration or a log that the script, or
root, trusts later.

```text
setup.sh:14:1 warning chmod 777 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
```

Reported: octal modes with the write bit of others (`777`, `0666`, `776`),
symbolic clauses that add or set `w` for `o` or `a` (`o+w`, `ugo+rwx`,
`u+x,o+w`), and `umask` values that do not mask the write bit of others
(`000`, `0`, `001`). Through `sudo` too.

Not reported: modes for the owner and the group (`775`, `g+w`, `umask 002`:
a group-writable directory is often what a team wants); a clause with no
"who", `chmod +w`, which follows the umask and usually leaves others out;
a sticky directory, `chmod 1777`, the deliberate form of a shared directory
where users cannot remove each other's files; a mode from a variable.

**Fix it.** Give write to the owner only: `chmod 755` for a directory or a
program, `644` for a file, `600` for a secret. For a shared directory, make
a group and `chmod 2775` it.

## unsafe-mktemp

`mktemp -u` (or `--dry-run`, `-du`…) prints a name that is free now and
creates nothing. Between that and the moment the script creates the file,
another process can create it first, or a link of that name to a file of
yours.

```text
build.sh:8:7 warning mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory) [unsafe-mktemp]
```

**Fix it.** Drop `-u`: `tmp="$(mktemp)"` creates the file, readable by you
only, and `mktemp -d` a directory. When a tool insists on creating the file
itself, give it a name inside a directory made by `mktemp -d`.

## relative-path-entry

An assignment to `PATH` has an empty entry (`PATH=:/usr/bin`,
`PATH="$PATH:"`, `/usr/bin::/bin`) or a relative one (`.`, `./tools`,
`bin`, a quoted `"~/bin"`, which stays in the value as is: bash expands it
when it looks a command up, but `env`, `xargs`, `sh` and `bash --posix`
read it as a directory named `~` in the current one). The shell then looks
up commands in the current directory: whoever controls that directory can
plant an `ls` or a `git` that the script runs.

```text
env.sh:3:8 warning PATH has the relative entry ./tools: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
```

Every assignment counts: plain, `export`, `local`, `+=`, and the prefix of a
command (`PATH=./bin make`). For `PATH+=:/opt/bin`, the leading colon only
separates the new entry from the old value and is not an empty entry.
Entries that start with an expansion (`$PATH`, `$HOME/bin`, `${dir}`) are not
judged, and an unquoted `~/bin` is the home directory: the shell expands it,
even after a colon. Other variables (`MANPATH`, `CDPATH`) are not checked.

**Fix it.** Use absolute directories: `PATH="${PWD}/tools:${PATH}"`, or
`PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/bin:${PATH}"` for a
directory next to the script.

## source-from-untrusted

`source` or `.` reads a file that is not under the script's control:

- a file in `/tmp`, `/var/tmp` or `/dev/shm`, where any user can create it
  first, with the code they want;
- a relative path, `source ./lib.sh`, `. lib/net.sh`, `source "lib/$name.sh"`,
  which resolves from the current directory, not from the script's: run
  from elsewhere, the script reads another file, or the one an attacker
  left there. A bare name (`. config.sh`) is searched in the `PATH` first.

```text
release.sh:4:1 warning . sources lib/net.sh from the current directory, not from the script's: anchor it, . "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh" [source-from-untrusted]
```

Not reported: absolute paths (`/etc/os-release`), the home directory
(`~/.bashrc`), and paths that start with an expansion, which anchor the file
to the script or are not judged: `"$(dirname "$0")/lib.sh"`,
`"${BASH_SOURCE%/*}/lib.sh"`, `"$SCRIPT_DIR/lib.sh"`, `"$HOME/.env"`.

**Fix it.** Anchor the path to the script:
`source "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"`. The shorter
`"${BASH_SOURCE%/*}/lib/net.sh"` fails when the script is run as
`bash release.sh` from its own directory: `${BASH_SOURCE%/*}` is then
`release.sh` itself. Keep the files it sources in directories only their owner can write.

## archive-extraction

An archive is extracted without care:

- `tar -P` (`--absolute-names`) extracts absolute paths and `..` as they
  are: the archive can write anywhere the script can, `/etc` included;
- an archive downloaded (`curl -o`, `curl -O`, `wget -O`, `wget URL`), then
  extracted (`tar x`, `unzip`) with no check of a checksum or signature in
  between, in source order: a compromised mirror or a cut download unpacks
  whatever it sent;
- a download piped straight into tar: `curl … | tar xz`.

```text
install.sh:12:1 warning app.tgz is extracted right after its download, unchecked: verify its checksum or signature first (sha256sum -c) [archive-extraction]
```

The download and the extraction are matched by the file name, as the script
writes it. Any checksum or signature command between them counts as the
check: `sha256sum` (and the other `sha*sum`, `shasum`, `b2sum`), `gpg
--verify`, `gpgv`, `cosign`, `minisign`, `openssl … -verify`. Not followed:
a download sent to standard output and redirected to a file
(`wget -qO- … > a.tgz`), and extractions in another file. `tar -P` when
creating an archive is not reported.

**Fix it.** Under `set -e`, which stops the script when the check fails
(without it, `sha256sum -c` prints `FAILED` and tar extracts the archive
all the same):

```bash
set -euo pipefail
curl -fsSLo app.tgz "https://example.com/app-${version}.tgz"
echo "${expected_sha256}  app.tgz" | sha256sum -c -
tar -xzf app.tgz
```

## unauthenticated-packages

Packages are installed without checking their signature, so a mirror or a
network in between can serve any package:

| Tool | Reported |
| --- | --- |
| `apt-get`, `apt` | `--allow-unauthenticated`, `--allow-insecure-repositories`, `--force-yes`, `-o Acquire::AllowInsecureRepositories=true`, `-o APT::Get::AllowUnauthenticated=true` |
| `aptitude` | `--allow-untrusted` |
| `yum`, `dnf`, `microdnf` | `--nogpgcheck` |
| `zypper` | `--no-gpg-checks`, `--gpg-auto-import-keys` |
| `rpm` | `--nosignature`, `--nodigest`, `--nogpgcheck` |
| `apk` | `--allow-untrusted` |
| a sources line | `[trusted=yes]` anywhere in the code (`echo 'deb [trusted=yes] …' > …`) |
| `apt-key add`, `apt-key adv` | the key is trusted for every repository of the host, not only the one it signs |

```text
provision.sh:7:1 error yum --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
```

The severity is `error`. Comments are not read.

**Fix it.** Keep the check, and give the repository its key:
`curl -fsSL "$key_url" | gpg --dearmor -o /etc/apt/keyrings/app.gpg`, then
`deb [signed-by=/etc/apt/keyrings/app.gpg] https://… stable main`.

## unpinned-dependency

A package is installed without a version. The same script installs
different code from one run to the next, a build that passed yesterday
breaks today, and a compromised release gets in unnoticed.

```text
build-image.sh:5:1 warning apt-get installs curl, git without a version: pin it (curl=<version>), so that every run installs the same code [unpinned-dependency]
```

| Tool | Installs | Pinned |
| --- | --- | --- |
| `apt-get install`, `apt install` | packages | `curl=7.88.1-10` |
| `yum`, `dnf`, `microdnf install` | packages | `nginx-1.20.1` |
| `apk add` | packages | `curl=8.5.0-r0`, `curl~8.5` |
| `pip install`, `pip3`, `python -m pip` | packages | `requests==2.31.0`, `~=`, a URL with `@`, a wheel or an archive |
| `npm install`, `npm i`, `npm add`, `yarn add`, `yarn global add`, `pnpm add` | packages | `typescript@5.4.5`, `@scope/pkg@1.2.3` |
| `gem install` | gems | `-v 2.5.6`, `bundler:2.5.6` |
| `go install` | modules | `gopls@v0.15.3`; `@latest` is not a version |
| `cargo install` | crates | `--version 14.1.0`, `ripgrep@14.1.0` |

Not reported: installs from a lockfile or a requirements file (`npm ci`,
`npm install`, `yarn install`, `pip install -r requirements.txt`), local
packages (`./tool.deb`, `pip install .`, `pip install -e .`,
`go install ./cmd/x`, `cargo install --path .`), a package list from a
variable (`"${pkgs[@]}"`), and other subcommands (`apt-get update`).

**Fix it.** Pin the versions in the script, or move them to a lockfile or a
requirements file the script installs from, and update them on purpose.

## npm-install-scripts

`npm install`, `npm ci` or `yarn` (bare, `install` or `add`) run the
install scripts (`preinstall`, `postinstall`…) of every dependency and of
their dependencies, with the rights of the script. A compromised
package anywhere in the tree runs code on the machine, the CI runner
included.

```text
ci.sh:9:3 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]
```

Not reported: installs with `--ignore-scripts`, other subcommands (`npm run`,
`npm test`), a file that turns the scripts off for good, with
`npm_config_ignore_scripts=true` (exported or not) or
`npm config set ignore-scripts true`, and `pnpm`, which since version 10
runs only the scripts of the dependencies listed in `onlyBuiltDependencies`.

**Fix it.** `npm ci --ignore-scripts`, then run the scripts you need by
name (`npm rebuild esbuild`), or set `ignore-scripts=true` in `.npmrc`.

## docker-privileged

`docker run` or `docker create` (also `docker container run`, `podman`,
`nerdctl`) gives the container root access to the host:

- `--privileged`;
- the Docker socket mounted (`-v /var/run/docker.sock:…`, `--mount
  source=/run/docker.sock,…`, the Podman socket), which lets the container
  start a privileged container of its own, or the root of the host
  (`-v /:/host`);
- the host's namespaces: `--pid=host`, `--net=host`, `--network host`,
  `--ipc=host`, `--uts=host`, `--userns=host`;
- capabilities that amount to root: `--cap-add=ALL`, `SYS_ADMIN`,
  `SYS_PTRACE`, `SYS_MODULE`;
- protections turned off: `--security-opt seccomp=unconfined`,
  `apparmor=unconfined`, `label=disable`, `systempaths=unconfined`.

```text
ci.sh:21:1 warning docker --privileged, --pid=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
```

The options are read up to the image: what follows is the container's
command. `docker exec` is not checked.

**Fix it.** Drop the option, and add only what the container needs:
`--cap-add=NET_BIND_SERVICE`, a volume of the one directory it works on, a
user network. To build images in CI, use a rootless builder (BuildKit
rootless, kaniko, buildah) rather than the host's socket.

## hardcoded-ip

An IP address is written in the code: in an argument, an assignment, a URL
or a heredoc body. When the host moves, every copy has to be found, and the
script cannot run against another environment.

```text
backup.sh:6:5 warning 10.0.4.12 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]
```

IPv4 and IPv6 addresses are read on the syntax tree, so comments are not
read. Not reported: addresses that mean the same on every host (`0.0.0.0`,
`127.x.x.x`, `255.x.x.x` and netmasks, the cloud metadata address
`169.254.169.254`, `::`, `::1`), the documentation ranges (`192.0.2.x`,
`198.51.100.x`, `203.0.113.x`, `2001:db8::`), and versions: a number after a
`v`, a letter, `-` or `_` (`v1.2.3.4`, `app-1.2.3.4.tgz`), the value of an
option or a variable named like a version (`--version 2.0.0.1`,
`VERSION=1.2.3.4`). `12:30:45`, MAC addresses and `a::b` function names are
not addresses. One finding per line.

**Fix it.** Take the address from the environment or a configuration file
(`db_host="${DB_HOST:?}"`), or use a DNS name.

## hardcoded-uri

The same URL is written several times in a file. When it changes, every
copy has to be found, and a copy that is missed keeps the old one. The
severity is `note`.

```text
release.sh:18:6 note https://api.example.com/v1 is written again (first on line 4): make it a constant [hardcoded-uri]
```

Each repetition after the first is reported, on another line than the first.
The literal start of a word counts, up to its first expansion, so a base URL
followed by different expansions is reported too
(`"https://x.io/dl/$v/app.tgz"` and `"https://x.io/dl/${w}.sig"`); two
literal URLs that differ in their path (`https://x.io/dl/app.tgz` and
`https://x.io/dl/app.sig`) are two URLs. A scheme
alone (`"http://$host/"`) is no URL. Heredoc bodies, which are text, and
comments are not read.

**Fix it.** `readonly API=https://api.example.com/v1` at the top, then
`curl "${API}/users"`.

## sudo-in-script

The script calls `sudo` along the way. In the middle of a run it asks for a
password: at a terminal the run stops and waits; with none, as in a CI job,
sudo fails at once (`sudo: a terminal is required to read the password`),
after part of the work is done. With credentials still cached, it runs a
command as root without the reader of the script noticing which parts need
it.

```text
setup.sh:22:3 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs [sudo-in-script]
```

Not reported:

- re-running the whole script as root, the recommended form:
  `[[ $EUID -eq 0 ]] || exec sudo "$0" "$@"`, `sudo -E "${BASH_SOURCE[0]}"`,
  `sudo -u app "$0"`;
- the credential checks a script does up front: `sudo -v`, `sudo -n true`,
  `sudo -k`, `sudo -l`;
- a `sudo` that is an argument of another command (`ssh "$host" sudo
  systemctl restart app`): it runs on the other host, whose sudo rules
  decide.

**Fix it.** Check for root at the top and re-run the script with `sudo`
once, or document in the script's comment which commands need which
privilege, and give the CI user a sudoers rule for exactly those.

## arithmetic-injection

A value from outside the script reaches arithmetic without a check that it
is a number. Bash evaluates the content of variables as arithmetic, and
expands the array subscripts it finds there: a value such as
`a[$(touch /tmp/pwned)]` runs the command the moment it is evaluated. A
script that does `(( $1 > 0 ))` on its argument, or on a line read from a
file, runs whatever code that input holds.

```text
resize.sh:10:12 warning $width is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $width =~ ^[0-9]+$ ]] || return 1 [arithmetic-injection]
```

The finding points at the value in the arithmetic, once per value and
function.

| Reported: bash evaluates the value | Not reported |
| --- | --- |
| `(( … ))`, `$(( … ))`, `let`, `for (( … ))` | `[ "$n" -eq 1 ]`, `test "$n" -gt 0`: the test builtin fails on anything but an integer, and runs nothing |
| `-eq -ne -lt -le -gt -ge` in `[[ … ]]` | `==`, `<`, `>` in `[[ … ]]`: string comparisons |
| a value assigned to a `declare -i` or `local -i` variable | `shift`, `return`, `exit`, `printf %d`: they reject a value that is not a number |
| the subscript of an indexed array, `${arr[$n]}`, `arr[$n]=…` (declared `-a`, or filled by `arr=(…)`, `read -a`, `mapfile`) | the key of an associative array (`declare -A`), or of an array the file does not declare |
| the offset and length of `${s:$n:$len}` | `${#n}`, `${n//[!0-9]/}`: a length, or digits, hold no subscript |

A value is from outside when it is:

- an argument: `$1`, `${2:-0}`, the items of `for x in "$@"` or `for x`.
  The script's arguments always are. A function's arguments are when the
  file never calls it (an entry point, or the API of a library), when a
  call passes it a value from outside (`main "$@"`, then `resize "$2"`),
  when it can be called with anything (its name kept in a variable,
  `export -f`, a trap built at run time), or when it is a public function
  of a library (no shebang, only functions). A function the file only
  calls with values it makes takes none from outside: `progress "$i" 10`,
  `trap 'cleanup $?' EXIT`, or `retry 3 wait_for 10`, where a function
  given to a command gets the arguments after its name;
- `$OPTARG`;
- a variable filled by `read`, from the input, a file, or a here-string of
  an outside value; not from the output of a command (`cmd | while read`,
  `done < <(cmd)`), nor `read -n 1`;
- a variable or an array assigned from one of these: `local n="$1"`,
  `n=${OPTARG#+}`, `args=("$@")` passed on with `"${args[@]}"`.

What the script computes is not (`$#`, `$?`, `${#arr[@]}`, `$RANDOM`,
counters, `$(cmd)`), nor are environment variables, nor the arguments of the
[bashx](https://github.com/XavierChevalier/bashx) test functions (`test_*`,
and the functions `test::cases` gives a table): their rows are written by
the test's author.

A check counts when it comes before the arithmetic, in the same function,
and the arithmetic runs only once the value passed it: in
`if check; then …`, after `check && …`, or after a failed check leaves with
`|| return`, `|| exit`, `|| continue` in a loop, `|| die …` (a function named
like die, fail, usage, error, or one of the file that exits), or
`if ! check; then …; exit 1; fi`. With `set -e`, a check alone on its line
counts too. The checks:

- a regex anchored with `^` and `$` that cannot match a `[` (without one,
  there is no subscript to expand): `[[ $n =~ ^-?[0-9]+$ ]]`,
  `^[0-9]{1,5}$`, or a variable set to such a regex. A quoted regex
  (`=~ "^[0-9]+$"`) matches its text literally, and is no check;
- a glob: `[[ $n == +([0-9]) ]]`, `[[ $n == *[!0-9]* ]] && return 1`,
  `case $n in ''|*[!0-9]*) return 1 ;; esac`;
- `[ "$n" -eq "$n" ]`, `printf -v n '%d' "$n"`;
- a call that receives the value, of a function of the file or of one named
  like a check (`is_number`, `require_int`): `require_integers "$@" || return`.
  A `for x in "$@"` loop that checks each `x` checks every argument.

`[[ $n -eq $n ]]` is no check: it evaluates `$n` itself, and is reported.

**Fix it.** Check the value where it enters the function, before any
arithmetic:

```bash
height_of() {
  local width=$1
  [[ $width =~ ^[0-9]+$ ]] || return 1
  echo $(( width * 3 / 4 ))
}
```

## download-without-checksum

A file is downloaded with `curl` or `wget`, then run or installed, with no
checksum or signature check in between. HTTPS proves which server sent the
bytes, not that they are the ones you expect: a compromised server, mirror
or release runs its code on the machine, with the script's rights, often
root. [`remote-code`](#remote-code) reports the download piped straight
into a shell; this rule reports the two-step form, just as unsafe when
nothing checks the file.

```text
install.sh:5:1 warning install.sh is downloaded at line 3 and run without a checksum or signature check: a tampered download runs with the script's rights; check it first, sha256sum -c [download-without-checksum]
```

| Step | Read as |
| --- | --- |
| download | `curl -o FILE`, `--output FILE`, `-O` (the end of the URL), with `--output-dir DIR`; `curl … > FILE`; `wget -O FILE`, `--output-document`, `wget -qO- … > FILE`, or by default the end of the URL, in `-P DIR` |
| run | `bash FILE` and the other shells, past their options (`bash -euo pipefail FILE`, `sh -s < FILE`); `source FILE`, `. FILE`; the file as the command (`./FILE`, `"$tmp/tool"`); `python3`, `perl`, `ruby`, `node` or `php FILE` |
| install | `dpkg -i`, `gdebi`, `apt-get install ./FILE`, `rpm -i`/`-U`/`-F`, `yum` or `dnf install`, `pip install FILE`; `install`, `mv` or `cp` into a bin directory (`/usr/local/bin`, `~/.local/bin`, `$PREFIX/bin`, `$BIN_DIR`), and `install -m 755` anywhere; `chmod +x` of a file downloaded into a bin directory |

Commands run through `sudo`, `env`, `exec` or `timeout` count too. The
download and the use are matched by the path as the script writes it,
quotes aside: `"$tmp/install.sh"`, `$tmp/install.sh` and
`"${tmp}"/install.sh` are the same file. One finding per download, on the
command that runs or installs it.

Any of these between the download and the use, in source order, counts as
the check, whatever file it checks:

- a digest: `sha256sum` and the other `sha*sum`, `shasum`, `b2sum`,
  `md5sum`, `cksum`, `openssl dgst` (bashq does not judge how the digest is
  compared; [`weak-hash`](#weak-hash) reports md5 and sha1);
- a signature: `gpg --verify`, `gpgv`, `cosign`, `minisign`, `signify`,
  `rpm -K`, `slsa-verifier`, `gh attestation verify`;
- a function of the file that runs one of them, a command the file does
  not define that is named like a check (`verify_download`,
  `lib::checksum`), or a command given one (`retry sha256sum -c sums`).

Not reported:

- files only read (`jq . data.json`, `grep`, `cat`), and files never run
  or installed;
- archives extracted, which [`archive-extraction`](#archive-extraction)
  reports;
- a download and a use in different functions, where the order depends on
  the calls; in two branches of an `if` or a `case` that never both run; or
  when a variable of the path is assigned in between;
- a name looked up in the `PATH` (`tool --version` after
  `curl -O …/tool`), `bash -n FILE`, `bash -c '…' FILE`, and
  `apt-get install name`, which installs a package of the repository;
- downloads from this machine (`file://`, `localhost`), to a path that
  `shift` changes (`"$1"`), or to a name the server picks (`curl -J`,
  `wget --content-disposition`, `wget -r`).

**Fix it.** Pin the version, and check the file against a digest written
in the script, or check its signature. Stop when the check fails: without
`set -e` or `|| exit 1`, the script prints that the digest did not match,
and runs the file anyway.

```bash
curl -fsSLo install.sh "https://example.com/install-${version}.sh"
echo "${install_sha256}  install.sh" | sha256sum -c - || exit 1
bash install.sh
```

The `|| exit 1` stops the script on a wrong checksum even without
`set -e`.

A checksum file downloaded from the same server proves less: whoever can
change the file can change it too. Check the signature of that file, or
write the digest in the script.

## variable-naming

A variable a function declares with `local`, `declare` or `typeset` has a
name that does not match the convention: by default
`^[a-z_][a-z0-9_]*$`, lowercase words separated by `_`, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#variable-names).

```text
sync.sh:14:9 warning variable name hostName does not match ^[a-z_][a-z0-9_]*$ [variable-naming]
```

Not reported:

- the variables of the shell and of the environment that a function makes
  local to change its behaviour for a while: `local IFS=,`, `local LC_ALL=C`,
  `PATH`, `OPTIND`, `OPTARG`, `REPLY`, `TMOUT`, `TMPDIR`, `TZ`, `LANG`,
  `HOME`, `PS4`… and every `LC_*` and `BASH_*`;
- a local constant (`local -r MAX_TRIES=3`, `declare -r`) or a local
  exported to the commands the function runs (`local -x NO_COLOR=1`,
  `declare -x`) named like a constant
  ([`constant-naming`](#constant-naming)'s pattern): either convention fits;
- globals: `declare -g`, `export`, `readonly`, and every variable outside
  functions, whose names [`constant-naming`](#constant-naming) checks when
  they are constants.

Set your own convention with `pattern`:

```yaml
rules:
  variable-naming:
    pattern: '^[a-z][a-zA-Z0-9]*$'   # camelCase
```

**Fix it.** Rename the variable: `local host_name`.

## constant-naming

A constant or an environment variable has a name that does not match the
convention: by default `^[A-Z_][A-Z0-9_]*$`, uppercase words separated by
`_`. A constant is a name declared with `readonly` or `export`, or with
`declare -r` / `declare -x` outside functions (or with `-g` inside one).

```text
release.sh:5:10 warning constant name releases does not match ^[A-Z_][A-Z0-9_]*$ [constant-naming]
```

`local -r` declares a local constant, checked by
[`variable-naming`](#variable-naming). `export -f` and `readonly -f` name
functions, and `declare -n` a reference: none of them is checked.

**Fix it.** Rename it in uppercase: `readonly RELEASES=/srv/app/releases`.

## missing-readonly

A global of a script is assigned once, at the top level, to a value with
no expansion, and nothing in the file ever changes it: a constant that
does not say so. `readonly` makes the intent plain and turns an accidental
change into an error.

```text
build.sh:6:1 note OUT_DIR is assigned once and never changed: declare it readonly [missing-readonly]
```

The variable counts as changed when the file, functions included, assigns
it again (`=`, `+=`, `${X:=…}`), declares it (`local`, `declare`, `export`,
`readonly`), uses it as the prefix of a command (`LANG=C sort`), reads into
it (`read`, `mapfile`, `printf -v`, `getopts`), loops over it, changes it
in arithmetic (`(( X++ ))`), or unsets it. Not reported either:

- a value with an expansion (`DIR=$(pwd)`, `LOG="$HOME/log"`): it may differ
  from one run to the next, so the name is not a constant of the code;
- an assignment inside an `if`, a loop or a function, or of an array;
- a library (a file without a shebang): sourcing it twice would fail on a
  readonly variable, and the script that sources it may set it first.

**Fix it.** `readonly OUT_DIR=/srv/build`.

## main-function

A script longer than the max (default 50 lines) does its work at the top
level instead of in a `main` function called on its last line. A reader
has to read the whole file to find where it starts, and the top-level
variables are globals of every function.

```text
backup.sh:1 warning script is 84 lines long and runs its code at the top level: move it into a main function, called last with main "$@" (max 50) [main-function]
```

The top level may hold, in any order, function definitions, assignments
and declarations (`readonly`, `export`, `declare`), and setup commands:
`set`, `shopt`, `trap`, `umask`, `source` and `.`. Its last statement may
call a function of the file: `main "$@"`, or the guarded forms
`[[ "${BASH_SOURCE[0]}" == "$0" ]] && main "$@"` and the same in an `if`.
Anything else, a command, a loop, an `if`, is code that runs at the top
level. Libraries (no shebang) are not checked.

**Fix it.** Move the top-level code into `main() { … }` and end the script
with `main "$@"`.

## functions-first

A function is defined, at the top level, after code that runs: a reader
has to look for the definitions between the steps, and a step that runs
before a definition cannot call it. Every function defined after the first
command that runs is reported, with the line of that command.

```text
sync.sh:40 note upload is defined after code that runs (line 12): define the functions first, after the constants [functions-first]
```

Assignments, declarations, `set`, `shopt`, `trap`, `umask`, `source` and
`.` do not count as code that runs: constants and setup may come first.
Functions defined inside other functions are not checked.

**Fix it.** Move the functions up, after the constants, and the code that
runs to the end of the file, ideally in a `main` function.

## function-keyword

A function is declared in a style other than the one most of the project
uses. Bash accepts `f() {`, `function f {` and `function f() {`; a project
should pick one. The style that most declarations of the analysed files
use is the convention; on a tie, `f()`, which
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-names)
recommends.

```text
lib/net.sh:12:1 note fetch is declared as function f, the project declares functions as f() (41 of 44): use one style [function-keyword]
```

**Fix it.** Rewrite the declaration in the project's style:
`fetch() {`.

## file-comment

A file does not start with a comment saying what it does. After the
shebang, blank lines and directives (`# shellcheck …`, `# vim: …`), the
first line must be a comment.

```text
release.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]
```

A comment further down, after the first command, does not count. Libraries
are checked too: they need a description as much as scripts do.

**Fix it.**

```bash
#!/usr/bin/env bash
# Builds the release archive of the app and uploads it.
# Usage: release.sh <version>
```

## function-comment-sections

A function has a header comment and reads its arguments (`$1`…, `$@`, `$*`,
`$#`, or `shift`), but the comment does not say what they are. Reported
when the comment has none of: an `Arguments:` section (also `Args`,
`Params`, `Parameters`, `Usage`), a `$1`-style reference, or a `<name>`
placeholder.

```text
lib/fs.sh:21 note the comment of copy_tree does not describe the arguments it reads: add an Arguments: section, or name them ($1, <name>) [function-comment-sections]
```

A function with no comment at all is
[`function-comment`](#function-comment)'s business, not this rule's.

**Fix it.** Follow
[Google's template](https://google.github.io/styleguide/shellguide.html#function-comments):

```bash
# Copies a directory tree, keeping modes and times.
# Arguments:
#   Source directory.
#   Destination directory, created when missing.
copy_tree() {
```

## todo-format

A `TODO`, `FIXME`, `XXX` or `HACK` comment does not follow the convention:
by default `^(TODO|FIXME|XXX|HACK)\([^)]+\):`, the marker followed by its
owner, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#todo-comments):
`TODO(alice): retry on timeout`. A marker nobody owns stays forever.

```text
release.sh:27:5 note TODO comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]
```

The pattern is matched from the marker, which may be anywhere in the
comment. Each comment is reported once. Set another convention, such as
an issue number, with `pattern`:

```yaml
rules:
  todo-format:
    pattern: '^(TODO|FIXME) #[0-9]+:'   # TODO #123: …
```

[`todo-comment`](#todo-comment) reports every marker, owned or not.

**Fix it.** Name the owner, or the issue that tracks the work.

## alias-in-script

A script defines an alias. Aliases are not expanded in a non-interactive
shell unless `shopt -s expand_aliases` is set, they are expanded when a
line is read rather than when it runs, and they take no arguments.

```text
build.sh:8:1 warning alias ll: a script does not expand aliases by default; define a function [alias-in-script]
```

`alias` alone (which lists them), `alias ll` (which prints one) and
`unalias` are not reported.

**Fix it.** Define a function: `ll() { ls -l "$@"; }`.

## string-as-array

A list of words is kept in a string and split by an unquoted expansion.
The split also applies globbing, and an argument holding a space or a
quote cannot be written in the list at all.
[BashFAQ/050](https://mywiki.wooledge.org/BashFAQ/050) explains it at
length.

```text
sync.sh:31:7 warning $opts splits a string of options into words: make it an array, opts=(…), and pass "${opts[@]}" [string-as-array]
```

Reported when a variable is assigned a string of at least two words with
an option among them (`opts="-a -v --delete"`, `cmd="ls -l"`), and later
expanded unquoted, alone, as an argument (`rsync $opts src dst`) or as the
command (`$cmd /srv`). A quoted expansion, an expansion with an operator
(`${opts:-}`), and a value built from other variables are not reported.

**Fix it.**

```bash
opts=(-a -v --delete)
rsync "${opts[@]}" src dst
```

## duplicated-string

The same string is written more times than the max (default 2) in a file:
a path, a host, a message. Changing it means finding every copy.

```text
release.sh:58:21 note "/srv/app/current" is written 3 times (first on line 12): make it a constant (max 2) [duplicated-string]
```

A string counts when it has no expansion and is at least 10 characters
long, as the argument of a command, an assigned value, or the target of a
redirection. Not counted: the command name itself (`journalctl_tail`),
options (`--no-pager`), URLs (see [`hardcoded-uri`](#hardcoded-uri)), and
heredoc bodies. Each occurrence after the max is reported, with the line of
the first one, so a baseline row tolerates a number of extra copies per
function.

**Fix it.** `readonly CURRENT=/srv/app/current`, then `"${CURRENT}"`.

## magic-number

A number in a computation or a numeric comparison has no name:
`(( tries > 5 ))`, `[[ $n -ge 30 ]]`, `$(( secs / 60 ))`. A name says
what it is, and changing it happens in one place.

```text
retry.sh:9:16 note 5 is a magic number: name it with a readonly constant [magic-number]
```

Read in `(( … ))`, `$(( … ))`, `let` (its quoted expressions too:
`let 'n = x * 8'`), `for (( … ))`, and the operands of
`-eq`, `-ne`, `-lt`, `-le`, `-gt`, `-ge` in `[[ … ]]`, `[ … ]` and `test`.
Not reported:

- 0, 1, 2 and -1;
- a number assigned to a variable, which names it: `(( max = 5 ))`,
  `let limit=40`;
- a number compared with `$#` (the count of arguments) or `$?` (a status,
  compared with 126, 127, 128…);
- array indexes, exit statuses and the arguments of commands (`sleep 5`,
  `head -n 20`), which are not computations.

**Fix it.** `readonly MAX_TRIES=5`, then `(( tries > MAX_TRIES ))`.

## file-extension

An executable script ends in `.sh` or `.bash`.
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#file-extensions):
executables have no extension, since the language is a detail of the
command and may change; libraries end in `.sh` and are not executable.
bashq reads the file mode, so a file it cannot `stat` is skipped.

```text
tools/release.sh:1 note release.sh is an executable with an extension: name it release, and keep .sh for libraries [file-extension]
```

**Fix it.** Rename the file without its extension, or remove its
executable bit if it is a library that scripts source.

## shebang-style

The scripts of the project run the same shell in different ways:
`#!/bin/bash` in some, `#!/usr/bin/env bash` in others. The way most
scripts running that shell use is the convention; on a tie, the first
script's, in path order.

```text
tools/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (12 of 13): use one [shebang-style]
```

Options do not count (`#!/bin/bash -e` is `#!/bin/bash`), and different
shells are compared apart: `#!/bin/sh` is not a variant of
`#!/usr/bin/env bash`. `env -S` and `env VAR=x` forms are read as `env`.
Libraries have no shebang and are not checked.

**Fix it.** Use the project's shebang.

## setuid

A script has the setuid or setgid bit. Most kernels ignore the bit on
scripts (Linux runs the interpreter with the caller's rights); where it is
honoured, the interpreter can be tricked into running other code with the
owner's rights.
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#suid-sgid)
forbids it. The severity is `error`.

```text
bin/rotate:1 error script has the setuid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command [setuid]
```

**Fix it.** `chmod u-s,g-s` the file, and give the users who need it a
`sudo` rule for this one command.

## formatting

The file is not formatted the way [shfmt](https://github.com/mvdan/sh)
formats it. bashq prints the syntax tree with the printer of shfmt (the
same library, comments kept) and compares the result with the file.

```text
backup.sh:18 note file is not formatted like shfmt formats it (4 lines differ from here): run shfmt -i 2 -w backup.sh [formatting]
```

One finding per file, on the first line that differs. The count is the
size of the range between the first and the last differing lines, once the
lines the file and the formatted text share at their start and end are set
aside. A missing final line feed alone is not reported here: that is
[`final-newline`](#final-newline).

The `indent` option is the indentation shfmt uses: a number of spaces
(default `2`, as `shfmt -i 2`), or `tab` (or `0`) for tabs, as plain
`shfmt`. Any other value turns the rule off.

```yaml
rules:
  formatting:
    options: {indent: tab}
```

**Fix it.** Run the command of the message, `shfmt -i 2 -w <file>`, and
commit the result on its own, so the diff of the next change stays
readable.

## indentation

Lines are not indented with the configured unit: by default 2 spaces, as
in [Google's shell style guide](https://google.github.io/styleguide/shellguide.html#indentation).
A line is wrong when its indentation holds a tab (in space mode) or a space
(in tab mode), or when its width is not a multiple of the unit.

```text
backup.sh:27:1 note 6 lines are not indented with 2 spaces [indentation]
```

One finding per function, and one for the code outside functions, on its
first wrong line, with the number of wrong lines. Not checked:

- blank lines;
- data: heredoc bodies and the lines of a quoted string over several
  lines, whose blanks belong to the text;
- continuation lines, after a line that ends with `\`, `|`, `&&` or `||`,
  which are often aligned with what they continue.

The `indent` option takes a number of spaces (default `2`) or `tab` (or
`0`). Any other value turns the rule off.

**Fix it.** Let [`formatting`](#formatting)'s shfmt reindent the file with
the same width.

## trailing-whitespace

A line ends with spaces or tabs. They are invisible, and every editor that
strips them on save turns a one-line change into a diff of the whole file.

```text
backup.sh:12:21 note line ends with blanks: remove them [trailing-whitespace]
```

One finding per line, at the first trailing blank. Comments count. Blanks
inside data do not: a heredoc body, or the end of a line inside a quoted
string over several lines. A carriage return alone (a file with CRLF line
ends) is not a blank.

**Fix it.** Configure the editor to strip trailing blanks, or run
`sed -i 's/[[:blank:]]*$//' <file>` outside heredocs.

## final-newline

The file does not end with a line feed. `wc -l` counts one line fewer,
`while read` skips the last line, and the next edit shows a change on a
line nobody touched. An empty file is fine.

```text
backup.sh:1 note file does not end with a line feed: add one [final-newline]
```

**Fix it.** Add a line feed after the last line; most editors can do it on
save.

## then-do-same-line

A `then` or a `do` stands on a line of its own, below its condition.
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#loops)
puts it on the line of the `if`, `elif`, `for`, `while` or `until`, after
`;`.

```text
backup.sh:14:1 note then is alone on its line: put it after the condition, `; then` [then-do-same-line]
```

Reported when the keyword is on a later line than the end of the condition
(or of the list of a `for`). A condition over several lines with `; then`
at the end of its last line is fine. The `for x in …; { …; }` form has no
`do`.

**Fix it.** `if [[ -f "${file}" ]]; then`, `for host in "$@"; do`.

## one-statement-per-line

Two commands of the same list stand on one line, separated by `;` or `&`:
`cd build; make`, a loop body `do a; b; done`. One command per line is
easier to read, to change and to blame.

```text
backup.sh:9:11 note several commands on one line: put each on its own line [one-statement-per-line]
```

`a && b` and `a | b` are one statement and are not reported. Neither is a
group that fits on one line, read as one unit:

- a one-line function, `die() { echo "$*" >&2; exit 1; }`;
- a one-line `{ …; }` or `( …; )`, as in `cd "$dir" || { log "no dir"; return 1; }`;
- a case branch, `-h) usage; exit 0 ;;`;
- a command substitution, `$(cd "$dir"; pwd)`.

One finding per line, on its second command.

**Fix it.** Put each command on its own line. If the commands belong
together, join them with `&&`, so that the second does not run when the
first failed.

## braced-variables

A variable is expanded without braces: `$name` instead of `${name}`, as
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#variable-expansion)
asks. With braces, `"${name}_backup"` cannot be misread as `$name_backup`,
and every expansion looks the same.

```text
backup.sh:21:9 note $name has no braces: write ${name} [braced-variables]
```

One finding per line, at its first unbraced expansion. Not reported:

- positional and special parameters, `$1`, `$@`, `$*`, `$#`, `$?`, `$$`,
  `$!`, `$0`, `$-`, which the guide leaves unbraced;
- arithmetic, `$(( n + 1 ))`, `(( i > 0 ))`, `let`, `for (( … ))`, where
  variables need no `$` at all;
- text: single quotes and quoted heredocs (`<<'EOF'`).

Off by default: it reports nearly every line of code that did not follow
the convention from the start (5,165 findings on 158 system scripts).
Turn it on when braces are your convention, and accept the existing
findings in the [baseline](baseline.md):

```yaml
rules:
  braced-variables: {enabled: true}
```

**Fix it.** Write `"${name}"`. In arithmetic, drop the `$`: `$(( n + 1 ))`.

## test-brackets

A `[ … ]` or `test …` in a script whose shell has `[[ … ]]`. `[[ … ]]` does
not split words nor expand globs in its operands, so `[[ -n $x ]]` works
when `$x` is empty or has spaces, and it knows `&&`, `||`, pattern `==` and
`=~`.

```text
backup.sh:30:6 note [ in a bash script: use [[ … ]], which does not split words nor expand globs [test-brackets]
```

A script has `[[ … ]]` when its shebang names bash, ksh, zsh or mksh
(`#!/bin/bash`, `#!/usr/bin/env bash`, `#!/usr/bin/env -S bash -e`), or,
without a shebang, when its name ends in `.bash`. A `#!/bin/sh` or
`#!/bin/dash` script is exempt: `[[` is not POSIX. So is a `.sh` file
without a shebang, which may be a POSIX library.

**Fix it.** `if [[ -f "${file}" ]]; then`; replace `-a` and `-o` with `&&`
and `||` inside `[[ … ]]`.

## duplication

A block of at least 15 commands and keywords, spanning at least 10 lines,
appears elsewhere ([how copies are found](metrics.md#duplicated-lines)). The
finding is on the later copy and names the earlier one. SARIF and Sonar
reports carry it as a related location.

```text
rollback.sh:9 warning 25 lines duplicate deploy.sh:52-76 [duplication]
```

A block found in three places is reported once for each pair of copies.
`bashq duplicates` lists every block.

**Fix it.** Move the code to a function in a library both scripts source.

## shellcheck

When [ShellCheck](https://www.shellcheck.net) is installed, `bashq check`
runs it on the same files and reports each of its comments as a rule named
after the code: `SC2086`, `SC2164`… Each finding is attributed to the
function it is in, so the baseline can tolerate it per function.

| ShellCheck level | bashq severity |
| --- | --- |
| error | error |
| warning | warning |
| info, style | note |

ShellCheck runs with `--severity=warning` by default (errors and warnings
only), and with the [`shellcheck.args`](configuration.md#shellcheck) you
give it. Use those to exclude codes (`-e SC1091`) or follow sources (`-x`).
`# shellcheck disable=…` directives work as usual. `--shellcheck never`
turns it off for one run.

## parse-error

The file is not valid bash. The finding gives the position of the error.
The file is not measured, and the check fails until it is fixed: neither a
baseline nor a disable comment can tolerate a parse error.

bashq parses every file as bash, including `#!/bin/sh` scripts: bash is a
superset of POSIX sh for parsing purposes. It does not parse zsh.

## baseline-stale

A [baseline](baseline.md) row tolerates more than the code needs. A function
got simpler, or a finding is gone. Run `bashq baseline` to rewrite the
baseline, and commit it with the improvement. This keeps the baseline
shrinking: debt paid off cannot come back unnoticed.

`--no-ratchet` turns this rule off for one run. A disable comment cannot
turn it off.

## disable-directive

A [disable comment](disable.md) is wrong: it has no reason after ` -- `,
names no rule, a rule that does not exist or one no comment can turn off
(`disable-directive`, `parse-error`, `baseline-stale`), or turns off nothing
(the code no longer breaks the rule). A wrong comment turns nothing off.

```text
deploy.sh:12 error bashq-disable-next-line has no reason: say why after " -- ", e.g. # bashq-disable-next-line magic-number -- <why> [disable-directive]
```

The rule always runs and cannot be turned off by a comment. `--no-ratchet`
skips the "turns off nothing" check for one run, as it does for
[`baseline-stale`](#baseline-stale).

