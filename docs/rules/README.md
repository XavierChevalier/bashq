[Documentation](../README.md) › Rules

# Rules

`bashq check` applies these rules. `bashq rules` lists them with the
settings in force (defaults, then [`.bashq.yaml`](../configuration.md)).

| Rule | Default | Reports |
| --- | --- | --- |
| **Measures of a function, and of the code outside functions** | | |
| [`cognitive-complexity`](cognitive-complexity.md) | on, max 15 | a function is hard to understand: too many branches, nested too deep |
| [`cyclomatic-complexity`](cyclomatic-complexity.md) | off, max 20 | a function has too many paths to test |
| [`function-length`](function-length.md) | on, max 70 | a function is too long to fit on a screen |
| [`nesting-depth`](nesting-depth.md) | on, max 4 | control structures are nested too deep |
| [`condition-complexity`](condition-complexity.md) | on, max 3 | a condition chains too many && and \|\| |
| [`function-parameters`](function-parameters.md) | on, max 5 | a function takes too many positional parameters |
| **Measures of a file** | | |
| [`file-length`](file-length.md) | on, max 1000 | a file is too long |
| [`functions-per-file`](functions-per-file.md) | on, max 30 | a file defines too many functions |
| [`line-length`](line-length.md) | on, max 100 | a line is too wide to read without scrolling |
| **Practices** | | |
| [`unbounded-loop`](unbounded-loop.md) | on | a loop has no upper bound: while true, while : |
| [`missing-local`](missing-local.md) | on | a function assigns a variable without local: it leaks out |
| [`strict-mode`](strict-mode.md) | on | a script does not set -euo pipefail |
| [`function-naming`](function-naming.md) | on, pattern | a function name does not follow the naming convention |
| [`function-comment`](function-comment.md) | on, max 20 | a long function has no comment above it |
| [`commented-code`](commented-code.md) | on | a comment holds code: delete it, version control keeps it |
| [`todo-comment`](todo-comment.md) | off, note | a TODO, FIXME, XXX or HACK comment |
| **Security** | | |
| [`dynamic-code`](dynamic-code.md) | on | eval or sh -c runs a string built at run time |
| [`remote-code`](remote-code.md) | on, error | code downloaded and run at once: curl \| bash |
| [`hardcoded-tmp`](hardcoded-tmp.md) | on | a fixed path in /tmp, which any user can create first |
| [`hardcoded-secret`](hardcoded-secret.md) | on, error | a password, token or key written in the code |
| **Complexity and size** | | |
| [`too-many-returns`](too-many-returns.md) | on, max 5 | a function has too many return and exit |
| [`case-too-many-branches`](case-too-many-branches.md) | on, max 30 | a case has too many branches |
| [`case-branch-length`](case-branch-length.md) | on, max 10 | a branch of a case is too long |
| [`nested-case`](nested-case.md) | on | a case inside a case |
| [`nested-ternary`](nested-ternary.md) | on | a ?: inside a ?: |
| [`pipeline-length`](pipeline-length.md) | on, max 5 | a pipeline has too many stages |
| [`substitution-depth`](substitution-depth.md) | on, max 2 | command substitutions nested too deep |
| [`embedded-program-length`](embedded-program-length.md) | on, max 20 | an awk, sed, jq or python program inside the script is too long |
| [`global-variables`](global-variables.md) | on, max 20 | a file has too many global variables |
| [`file-complexity`](file-complexity.md) | on, max 200 | the cognitive complexity of a whole file is too high |
| [`heredoc-length`](heredoc-length.md) | on, max 50 | a heredoc is too long: make it a template file |
| **Dead and useless code** | | |
| [`unused-function`](unused-function.md) | on | a function is never called, in any file |
| [`argument-count-mismatch`](argument-count-mismatch.md) | on | a call passes more or fewer arguments than the function reads |
| [`dead-store`](dead-store.md) | on | a value is assigned, then overwritten before it is read |
| [`empty-function`](empty-function.md) | on | a function does nothing |
| [`empty-block`](empty-block.md) | on | a then, else, loop body or case branch does nothing |
| [`redundant-jump`](redundant-jump.md) | on, note | a return or continue that changes nothing |
| [`else-after-return`](else-after-return.md) | on, note | an else after a branch that returns or exits |
| [`duplicate-function`](duplicate-function.md) | on | a function is defined twice: the last one wins |
| [`identical-functions`](identical-functions.md) | on | two functions have the same body |
| [`loop-runs-once`](loop-runs-once.md) | on | a loop always stops in its first iteration |
| **Logic** | | |
| [`identical-branches`](identical-branches.md) | on | two branches of an if or a case do the same thing |
| [`duplicate-condition`](duplicate-condition.md) | on | an if and elif chain tests the same condition twice |
| [`identical-operands`](identical-operands.md) | on | both sides of an operator are the same |
| [`collapsible-if`](collapsible-if.md) | on, note | an if holds only another if: join their conditions |
| [`case-without-default`](case-without-default.md) | on | a case on an argument has no *) branch |
| [`self-assignment`](self-assignment.md) | on | a variable is assigned its own value |
| [`boolean-literal`](boolean-literal.md) | on | a condition tests the words true or false |
| [`inverted-condition`](inverted-condition.md) | on, note | a negated comparison that has an opposite operator |
| [`constant-condition`](constant-condition.md) | on | a condition is always true or always false |
| [`infinite-recursion`](infinite-recursion.md) | on, error | a function calls itself with no condition |
| [`shadowed-variable`](shadowed-variable.md) | on | a local hides a global from the functions it calls |
| [`loop-variable-modified`](loop-variable-modified.md) | on | a for loop variable is assigned in the loop |
| [`arithmetic-errexit`](arithmetic-errexit.md) | on, error | (( … )) stops a set -e script when its value is 0 |
| [`missing-double-dash`](missing-double-dash.md) | on | a variable passed as a file to rm, cp, mv… without -- |
| [`glob-without-nullglob`](glob-without-nullglob.md) | on | a loop over a glob runs once on the pattern when nothing matches |
| [`read-without-ifs`](read-without-ifs.md) | on | while read without IFS= trims the lines |
| [`error-to-stdout`](error-to-stdout.md) | on | an error message is written to standard output |
| [`ifs-not-restored`](ifs-not-restored.md) | on | IFS is changed for the whole script |
| [`curl-without-fail`](curl-without-fail.md) | on | curl without --fail: an HTTP error passes |
| [`exit-status-lost`](exit-status-lost.md) | on, error | an exit or return after a failure reports success: exit with no status, exit 0 |
| [`short-circuit-at-end`](short-circuit-at-end.md) | on | a function or a script ends with test && command: it fails when the test is false |
| [`exit-in-subshell`](exit-in-subshell.md) | on | exit or return in a pipeline, ( … ) or $( … ) only leaves the subshell |
| [`readonly-in-function`](readonly-in-function.md) | on | readonly in a function makes a global constant: the second call fails |
| [`function-shadows-builtin`](function-shadows-builtin.md) | on | a function is named like a builtin or a keyword: test, cd, echo |
| **Reliability** | | |
| [`network-timeout`](network-timeout.md) | on | a network command has no timeout |
| [`tmp-without-cleanup`](tmp-without-cleanup.md) | on | a temporary file with no trap to remove it |
| [`background-not-waited`](background-not-waited.md) | on | a command runs in the background and is never waited for |
| [`wait-without-status`](wait-without-status.md) | on | the status of a background command is never checked |
| [`library-side-effects`](library-side-effects.md) | on | a library runs code, sets options or changes directory when sourced |
| [`exit-in-library`](exit-in-library.md) | on | a library function exits the script that sourced it |
| [`pushd-without-popd`](pushd-without-popd.md) | on | a pushd without popd in the same function |
| [`missing-arg-check`](missing-arg-check.md) | on | a function reads $1 without checking it was given |
| [`bash-version`](bash-version.md) | on, target 3.2 | a feature newer than the bash version targeted |
| [`missing-usage`](missing-usage.md) | on | a script takes arguments and has no usage |
| [`retry-without-backoff`](retry-without-backoff.md) | on, note | a retry loop waits the same time between tries |
| [`trap-overwritten`](trap-overwritten.md) | on | a trap replaces an earlier trap on the same signal: the first never runs |
| [`signal-trap-without-exit`](signal-trap-without-exit.md) | on | an INT or TERM trap does not exit: the script goes on after Ctrl-C |
| [`exit-trap-status`](exit-trap-status.md) | on | an EXIT trap exits with a status of its own: the script's failure is lost |
| [`err-trap-without-errtrace`](err-trap-without-errtrace.md) | on | trap … ERR without set -E: it does not fire in functions |
| [`pipefail-sigpipe`](pipefail-sigpipe.md) | on | under pipefail, grep -q or head stops reading and fails the pipeline |
| [`polling-without-timeout`](polling-without-timeout.md) | on | a loop waits for a condition with no count and no deadline |
| [`getopts-optind`](getopts-optind.md) | on | getopts in a function without local OPTIND: the next call parses nothing |
| [`getopts-without-shift`](getopts-without-shift.md) | on | the operands are read after getopts without shift $((OPTIND - 1)) |
| [`option-not-restored`](option-not-restored.md) | on | a function changes set or shopt options for its callers |
| [`interactive-command`](interactive-command.md) | on | a command waits for an answer or a terminal: apt-get without -y, docker -it |
| [`undefined-function`](undefined-function.md) | on | a function is called that no file defines |
| [`source-not-found`](source-not-found.md) | on | a file sourced from the script's directory does not exist |
| [`dollar-zero-path`](dollar-zero-path.md) | on | the script's directory taken from $0, wrong when the file is sourced |
| **Security: network, secrets, host and packages** | | |
| [`tls-verification-disabled`](tls-verification-disabled.md) | on, error | TLS certificates are not checked: curl -k, wget --no-check-certificate |
| [`host-key-verification-disabled`](host-key-verification-disabled.md) | on, error | SSH host keys are not checked: StrictHostKeyChecking=no |
| [`clear-text-protocol`](clear-text-protocol.md) | on | a download or clone over http, ftp or telnet |
| [`remote-dynamic-code`](remote-dynamic-code.md) | on | a string built at run time runs on another host or user: ssh host "$cmd" |
| [`permissive-permissions`](permissive-permissions.md) | on | a file or directory any user can write: chmod 777, umask 000 |
| [`secret-on-command-line`](secret-on-command-line.md) | on, error | a secret passed as an argument, visible in ps |
| [`secret-echoed`](secret-echoed.md) | on | a secret is printed or logged |
| [`secret-read-visible`](secret-read-visible.md) | on | a password is read without read -s |
| [`xtrace-with-secrets`](xtrace-with-secrets.md) | on | set -x prints the secrets the script handles |
| [`weak-hash`](weak-hash.md) | on | md5 or sha1 checks the integrity of a file |
| [`weak-cipher`](weak-cipher.md) | on, error | openssl encrypts with a broken cipher |
| [`insecure-random`](insecure-random.md) | on | $RANDOM makes a password, token or file name |
| [`unsafe-mktemp`](unsafe-mktemp.md) | on | mktemp -u gives a name, not a file |
| [`relative-path-entry`](relative-path-entry.md) | on | PATH has a relative or empty entry |
| [`source-from-untrusted`](source-from-untrusted.md) | on | a file in /tmp or the current directory is sourced |
| [`archive-extraction`](archive-extraction.md) | on | an archive is extracted with absolute paths or unchecked |
| [`unauthenticated-packages`](unauthenticated-packages.md) | on, error | packages installed without checking their signature |
| [`unpinned-dependency`](unpinned-dependency.md) | on | a package installed without a version |
| [`npm-install-scripts`](npm-install-scripts.md) | on | npm install runs the install scripts of every dependency |
| [`docker-privileged`](docker-privileged.md) | on | a container with root access to the host |
| [`hardcoded-ip`](hardcoded-ip.md) | on | an IP address written in the code |
| [`hardcoded-uri`](hardcoded-uri.md) | on, note | the same URL written twice in a file: make it a constant |
| [`sudo-in-script`](sudo-in-script.md) | on | sudo in the middle of a script |
| [`arithmetic-injection`](arithmetic-injection.md) | on | an argument evaluated as arithmetic unchecked: a[$(cmd)] runs cmd |
| [`download-without-checksum`](download-without-checksum.md) | on | a downloaded file is run or installed without a checksum or signature check |
| **Style and conventions** | | |
| [`variable-naming`](variable-naming.md) | on, pattern | a local variable name does not follow the naming convention |
| [`constant-naming`](constant-naming.md) | on, pattern | a readonly or exported name does not follow the naming convention |
| [`missing-readonly`](missing-readonly.md) | on, note | a global assigned once and never changed is not readonly |
| [`main-function`](main-function.md) | on, max 50 | a long script runs its code without a main function |
| [`functions-first`](functions-first.md) | on, note | a function is defined after code that runs |
| [`function-keyword`](function-keyword.md) | on, note | function declarations mix function f, f() and function f() |
| [`file-comment`](file-comment.md) | on | a file has no comment at the top saying what it is |
| [`function-comment-sections`](function-comment-sections.md) | on, note | a function comment does not describe the arguments the function reads |
| [`todo-format`](todo-format.md) | on, pattern, note | a TODO without an owner: TODO(name) |
| [`formatting`](formatting.md) | on, indent 2, note | the code is not formatted like shfmt formats it |
| [`indentation`](indentation.md) | on, indent 2, note | a line is not indented with the configured width |
| [`trailing-whitespace`](trailing-whitespace.md) | on, note | a line ends with blanks |
| [`final-newline`](final-newline.md) | on, note | a file does not end with a line feed |
| [`then-do-same-line`](then-do-same-line.md) | on, note | then or do alone on its line |
| [`one-statement-per-line`](one-statement-per-line.md) | on, note | several commands on one line, separated by ; |
| [`braced-variables`](braced-variables.md) | off, note | an expansion without braces: $var instead of ${var} |
| [`test-brackets`](test-brackets.md) | on, note | [ … ] or test in a bash script instead of [[ … ]] |
| [`alias-in-script`](alias-in-script.md) | on | an alias in a script: use a function |
| [`string-as-array`](string-as-array.md) | on | a list of words in a string, split unquoted: use an array |
| [`duplicated-string`](duplicated-string.md) | on, max 2, note | the same string written several times: make it a constant |
| [`magic-number`](magic-number.md) | on, note | a number with no name |
| [`file-extension`](file-extension.md) | on, note | an executable script ends in .sh or .bash |
| [`shebang-style`](shebang-style.md) | on, note | the scripts of a project mix shebangs |
| [`setuid`](setuid.md) | on, error | a script with the setuid or setgid bit |
| **Copies, ShellCheck, and the checks of the check itself** | | |
| [`duplication`](duplication.md) | on | a block of code is a copy of another one |
| [`shellcheck`](shellcheck.md) | on when installed | ShellCheck findings, one rule per SC code |
| [`parse-error`](parse-error.md) | always | a file is not valid bash |
| [`baseline-stale`](baseline-stale.md) | always, with a baseline | a baseline row tolerates more than the code needs: lower it |
| [`disable-directive`](disable-directive.md) | always | a bashq-disable comment with no reason, an unknown rule, or nothing to turn off |

A rule with a max reports a value **over** it: a function at exactly 15
passes `cognitive-complexity`, a line of exactly 100 characters passes
`line-length`.

## A rule's page

Each page explains, as SonarQube's rule pages do:

- **Why is this an issue?** What goes wrong, with a noncompliant code
  example.
- **How to fix it**, with a compliant solution.
- **What bashq reports**, and **what is not reported**: the exact scope of
  the rule.
- **Resources**: the manuals and references behind it.

The examples are the proof that the rule is right: each page writes its
scripts, then runs the commands of its console blocks and shows what they
print. The output on the page is the output of the run, checked by
`go test ./cmd/bashq` on every change (`TestRulePages`):

````markdown
```bash file=build.sh
#!/usr/bin/env bash
…
```

```console
$ bashq check --rule exit-status-lost build.sh
…
$ bash build.sh; echo "exit status: $?"
error: the build failed
exit status: 0
```
````

| In a page | Means |
| --- | --- |
| ```` ```bash file=NAME ```` | writes the file `NAME`, relative to the page's directory whatever the commands `cd` to (`mode=755` makes it executable); a later block may rewrite it |
| ```` ```console ```` | runs each `$ ` line with bash (the `> ` lines right after it continue it: show output that starts with `> `, as `diff` prints, through `sed`) and compares its output, standard error included, with the lines below it |
| `…` | alone on a line: any lines; inside a line: any text |
| ```` ```bash run ```` | runs the block, output not shown |
| `requires=curl,openssl` | skips the block where a command is missing |
| a block between `<!--` and `-->` | runs, but GitHub does not show it: servers, fixtures; send a server's output to `/dev/null`, or it mixes with the output of the commands |

The commands of a page run in one bash session, in a temporary directory,
in the order of the page, with `bashq` first on the `PATH`. After a change
to a message, `go test ./cmd/bashq -update` rewrites the outputs: review the
diff, it is the behaviour you changed.

The pages not yet in this format have their proof in
[`proofs/`](../../proofs/README.md).
