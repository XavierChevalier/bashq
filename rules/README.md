[Documentation](../docs/README.md) › Rules

# Rules

`bashq check` applies these rules. `bashq rules` lists them with the
settings in force (defaults, then [`.bashq.yaml`](../docs/configuration.md)).

| Rule | Default | Reports | SonarQube |
| --- | --- | --- | --- |
| **Measures of a function, and of the code outside functions** | | | |
| [`cognitive-complexity`](cognitive-complexity/README.md) | on, max 15 | a function is hard to understand: too many branches, nested too deep | ❌ |
| [`cyclomatic-complexity`](cyclomatic-complexity/README.md) | off, max 20 | a function has too many paths to test | ❌ |
| [`function-length`](function-length/README.md) | on, max 70 | a function is too long to fit on a screen | ❌ |
| [`nesting-depth`](nesting-depth/README.md) | on, max 4 | control structures are nested too deep | ❌ |
| [`condition-complexity`](condition-complexity/README.md) | on, max 3 | a condition chains too many && and \|\| | ❌ |
| [`function-parameters`](function-parameters/README.md) | on, max 5 | a function takes too many positional parameters | ❌ |
| **Measures of a file** | | | |
| [`file-length`](file-length/README.md) | on, max 1000 | a file is too long | ❌ |
| [`functions-per-file`](functions-per-file/README.md) | on, max 30 | a file defines too many functions | ❌ |
| [`line-length`](line-length/README.md) | on, max 100 | a line is too wide to read without scrolling | ❌ |
| **Practices** | | | |
| [`unbounded-loop`](unbounded-loop/README.md) | on | a loop has no upper bound: while true, while : | ❌ |
| [`missing-local`](missing-local/README.md) | on | a function assigns a variable without local: it leaks out | ❌ |
| [`strict-mode`](strict-mode/README.md) | on | a script does not set -euo pipefail | ❌ |
| [`function-naming`](function-naming/README.md) | on, pattern | a function name does not follow the naming convention | ❌ |
| [`function-comment`](function-comment/README.md) | on, max 20 | a long function has no comment above it | ❌ |
| [`commented-code`](commented-code/README.md) | on | a comment holds code: delete it, version control keeps it | ❌ |
| [`todo-comment`](todo-comment/README.md) | off, note | a TODO, FIXME, XXX or HACK comment | ✅ `shelldre:S1135` |
| **Security** | | | |
| [`dynamic-code`](dynamic-code/README.md) | on | eval or sh -c runs a string built at run time | ❌ |
| [`remote-code`](remote-code/README.md) | on, error | code downloaded and run at once: curl \| bash | ❌ |
| [`hardcoded-tmp`](hardcoded-tmp/README.md) | on | a fixed path in /tmp, which any user can create first | ❌ |
| [`hardcoded-secret`](hardcoded-secret/README.md) | on, error | a password, token or key written in the code | ✅ `secrets` |
| **Complexity and size** | | | |
| [`too-many-returns`](too-many-returns/README.md) | on, max 5 | a function has too many return and exit | ❌ |
| [`case-too-many-branches`](case-too-many-branches/README.md) | on, max 30 | a case has too many branches | ❌ |
| [`case-branch-length`](case-branch-length/README.md) | on, max 10 | a branch of a case is too long | ❌ |
| [`nested-case`](nested-case/README.md) | on | a case inside a case | ❌ |
| [`nested-ternary`](nested-ternary/README.md) | on | a ?: inside a ?: | ❌ |
| [`pipeline-length`](pipeline-length/README.md) | on, max 5 | a pipeline has too many stages | ❌ |
| [`substitution-depth`](substitution-depth/README.md) | on, max 2 | command substitutions nested too deep | ❌ |
| [`embedded-program-length`](embedded-program-length/README.md) | on, max 20 | an awk, sed, jq or python program inside the script is too long | ❌ |
| [`global-variables`](global-variables/README.md) | on, max 20 | a file has too many global variables | ❌ |
| [`file-complexity`](file-complexity/README.md) | on, max 200 | the cognitive complexity of a whole file is too high | ❌ |
| [`heredoc-length`](heredoc-length/README.md) | on, max 50 | a heredoc is too long: make it a template file | ❌ |
| **Dead and useless code** | | | |
| [`unused-function`](unused-function/README.md) | on | a function is never called, in any file | ❌ |
| [`argument-count-mismatch`](argument-count-mismatch/README.md) | on | a call passes more or fewer arguments than the function reads | ❌ |
| [`dead-store`](dead-store/README.md) | on | a value is assigned, then overwritten before it is read | ❌ |
| [`empty-function`](empty-function/README.md) | on | a function does nothing | ❌ |
| [`empty-block`](empty-block/README.md) | on | a then, else, loop body or case branch does nothing | ❌ |
| [`redundant-jump`](redundant-jump/README.md) | on, note | a return or continue that changes nothing | ❌ |
| [`else-after-return`](else-after-return/README.md) | on, note | an else after a branch that returns or exits | ❌ |
| [`duplicate-function`](duplicate-function/README.md) | on | a function is defined twice: the last one wins | ❌ |
| [`identical-functions`](identical-functions/README.md) | on | two functions have the same body | ❌ |
| [`loop-runs-once`](loop-runs-once/README.md) | on | a loop always stops in its first iteration | ❌ |
| **Logic** | | | |
| [`identical-branches`](identical-branches/README.md) | on | two branches of an if or a case do the same thing | ❌ |
| [`duplicate-condition`](duplicate-condition/README.md) | on | an if and elif chain tests the same condition twice | ❌ |
| [`identical-operands`](identical-operands/README.md) | on | both sides of an operator are the same | ✅ `shelldre:S1764` |
| [`collapsible-if`](collapsible-if/README.md) | on, note | an if holds only another if: join their conditions | ✅ `shelldre:S1066` |
| [`case-without-default`](case-without-default/README.md) | on | a case on an argument has no *) branch | ✅ `shelldre:S131` |
| [`self-assignment`](self-assignment/README.md) | on | a variable is assigned its own value | ❌ |
| [`boolean-literal`](boolean-literal/README.md) | on | a condition tests the words true or false | ❌ |
| [`inverted-condition`](inverted-condition/README.md) | on, note | a negated comparison that has an opposite operator | ❌ |
| [`constant-condition`](constant-condition/README.md) | on | a condition is always true or always false | ❌ |
| [`infinite-recursion`](infinite-recursion/README.md) | on, error | a function calls itself with no condition | ❌ |
| [`shadowed-variable`](shadowed-variable/README.md) | on | a local hides a global from the functions it calls | ❌ |
| [`loop-variable-modified`](loop-variable-modified/README.md) | on | a for loop variable is assigned in the loop | ❌ |
| [`arithmetic-errexit`](arithmetic-errexit/README.md) | on, error | (( … )) stops a set -e script when its value is 0 | ❌ |
| [`missing-double-dash`](missing-double-dash/README.md) | on | a variable passed as a file to rm, cp, mv… without -- | ❌ |
| [`glob-without-nullglob`](glob-without-nullglob/README.md) | on | a loop over a glob runs once on the pattern when nothing matches | ❌ |
| [`read-without-ifs`](read-without-ifs/README.md) | on | while read without IFS= trims the lines | ❌ |
| [`error-to-stdout`](error-to-stdout/README.md) | on | an error message is written to standard output | ✅ `shelldre:S7677` |
| [`ifs-not-restored`](ifs-not-restored/README.md) | on | IFS is changed for the whole script | ❌ |
| [`curl-without-fail`](curl-without-fail/README.md) | on | curl without --fail: an HTTP error passes | ❌ |
| [`exit-status-lost`](exit-status-lost/README.md) | on, error | an exit or return after a failure reports success: exit with no status, exit 0 | ❌ |
| [`short-circuit-at-end`](short-circuit-at-end/README.md) | on | a function or a script ends with test && command: it fails when the test is false | ❌ |
| [`exit-in-subshell`](exit-in-subshell/README.md) | on | exit or return in a pipeline, ( … ) or $( … ) only leaves the subshell | ❌ |
| [`readonly-in-function`](readonly-in-function/README.md) | on | readonly in a function makes a global constant: the second call fails | ❌ |
| [`function-shadows-builtin`](function-shadows-builtin/README.md) | on | a function is named like a builtin or a keyword: test, cd, echo | ❌ |
| **Reliability** | | | |
| [`network-timeout`](network-timeout/README.md) | on | a network command has no timeout | ❌ |
| [`tmp-without-cleanup`](tmp-without-cleanup/README.md) | on | a temporary file with no trap to remove it | ❌ |
| [`background-not-waited`](background-not-waited/README.md) | on | a command runs in the background and is never waited for | ❌ |
| [`wait-without-status`](wait-without-status/README.md) | on | the status of a background command is never checked | ❌ |
| [`library-side-effects`](library-side-effects/README.md) | on | a library runs code, sets options or changes directory when sourced | ❌ |
| [`exit-in-library`](exit-in-library/README.md) | on | a library function exits the script that sourced it | ❌ |
| [`pushd-without-popd`](pushd-without-popd/README.md) | on | a pushd without popd in the same function | ❌ |
| [`missing-arg-check`](missing-arg-check/README.md) | on | a function reads $1 without checking it was given | ❌ |
| [`bash-version`](bash-version/README.md) | on, target 3.2 | a feature newer than the bash version targeted | ❌ |
| [`missing-usage`](missing-usage/README.md) | on | a script takes arguments and has no usage | ❌ |
| [`retry-without-backoff`](retry-without-backoff/README.md) | on, note | a retry loop waits the same time between tries | ❌ |
| [`trap-overwritten`](trap-overwritten/README.md) | on | a trap replaces an earlier trap on the same signal: the first never runs | ❌ |
| [`signal-trap-without-exit`](signal-trap-without-exit/README.md) | on | an INT or TERM trap does not exit: the script goes on after Ctrl-C | ❌ |
| [`exit-trap-status`](exit-trap-status/README.md) | on | an EXIT trap exits with a status of its own: the script's failure is lost | ❌ |
| [`err-trap-without-errtrace`](err-trap-without-errtrace/README.md) | on | trap … ERR without set -E: it does not fire in functions | ❌ |
| [`pipefail-sigpipe`](pipefail-sigpipe/README.md) | on | under pipefail, grep -q or head stops reading and fails the pipeline | ❌ |
| [`polling-without-timeout`](polling-without-timeout/README.md) | on | a loop waits for a condition with no count and no deadline | ❌ |
| [`getopts-optind`](getopts-optind/README.md) | on | getopts in a function without local OPTIND: the next call parses nothing | ❌ |
| [`getopts-without-shift`](getopts-without-shift/README.md) | on | the operands are read after getopts without shift $((OPTIND - 1)) | ❌ |
| [`option-not-restored`](option-not-restored/README.md) | on | a function changes set or shopt options for its callers | ❌ |
| [`interactive-command`](interactive-command/README.md) | on | a command waits for an answer or a terminal: apt-get without -y, docker -it | ❌ |
| [`undefined-function`](undefined-function/README.md) | on | a function is called that no file defines | ❌ |
| [`source-not-found`](source-not-found/README.md) | on | a file sourced from the script's directory does not exist | ❌ |
| [`dollar-zero-path`](dollar-zero-path/README.md) | on | the script's directory taken from $0, wrong when the file is sourced | ❌ |
| **Security: network, secrets, host and packages** | | | |
| [`tls-verification-disabled`](tls-verification-disabled/README.md) | on, error | TLS certificates are not checked: curl -k, wget --no-check-certificate | ✅ `shell:S4830` |
| [`host-key-verification-disabled`](host-key-verification-disabled/README.md) | on, error | SSH host keys are not checked: StrictHostKeyChecking=no | ❌ |
| [`clear-text-protocol`](clear-text-protocol/README.md) | on | a download or clone over http, ftp or telnet | ✅ `shell:S5332` |
| [`remote-dynamic-code`](remote-dynamic-code/README.md) | on | a string built at run time runs on another host or user: ssh host "$cmd" | ❌ |
| [`permissive-permissions`](permissive-permissions/README.md) | on | a file or directory any user can write: chmod 777, umask 000 | ✅ `shell:S2612` |
| [`secret-on-command-line`](secret-on-command-line/README.md) | on, error | a secret passed as an argument, visible in ps | ❌ |
| [`secret-echoed`](secret-echoed/README.md) | on | a secret is printed or logged | ❌ |
| [`secret-read-visible`](secret-read-visible/README.md) | on | a password is read without read -s | ❌ |
| [`xtrace-with-secrets`](xtrace-with-secrets/README.md) | on | set -x prints the secrets the script handles | ❌ |
| [`weak-hash`](weak-hash/README.md) | on | md5 or sha1 checks the integrity of a file | ✅ `shell:S4790` |
| [`weak-cipher`](weak-cipher/README.md) | on, error | openssl encrypts with a broken cipher | ❌ |
| [`insecure-random`](insecure-random/README.md) | on | $RANDOM makes a password, token or file name | ❌ |
| [`unsafe-mktemp`](unsafe-mktemp/README.md) | on | mktemp -u gives a name, not a file | ❌ |
| [`relative-path-entry`](relative-path-entry/README.md) | on | PATH has a relative or empty entry | ❌ |
| [`source-from-untrusted`](source-from-untrusted/README.md) | on | a file in /tmp or the current directory is sourced | ❌ |
| [`archive-extraction`](archive-extraction/README.md) | on | an archive is extracted with absolute paths or unchecked | ❌ |
| [`unauthenticated-packages`](unauthenticated-packages/README.md) | on, error | packages installed without checking their signature | ❌ |
| [`unpinned-dependency`](unpinned-dependency/README.md) | on | a package installed without a version | ❌ |
| [`npm-install-scripts`](npm-install-scripts/README.md) | on | npm install runs the install scripts of every dependency | ✅ `shell:S6505` |
| [`docker-privileged`](docker-privileged/README.md) | on | a container with root access to the host | ❌ |
| [`hardcoded-ip`](hardcoded-ip/README.md) | on | an IP address written in the code | ❌ |
| [`hardcoded-uri`](hardcoded-uri/README.md) | on, note | the same URL written twice in a file: make it a constant | ❌ |
| [`sudo-in-script`](sudo-in-script/README.md) | on | sudo in the middle of a script | ❌ |
| [`arithmetic-injection`](arithmetic-injection/README.md) | on | an argument evaluated as arithmetic unchecked: a[$(cmd)] runs cmd | ❌ |
| [`download-without-checksum`](download-without-checksum/README.md) | on | a downloaded file is run or installed without a checksum or signature check | ❌ |
| **Style and conventions** | | | |
| [`variable-naming`](variable-naming/README.md) | on, pattern | a local variable name does not follow the naming convention | ✅ `shelldre:S7684` |
| [`constant-naming`](constant-naming/README.md) | on, pattern | a readonly or exported name does not follow the naming convention | ❌ |
| [`missing-readonly`](missing-readonly/README.md) | on, note | a global assigned once and never changed is not readonly | ❌ |
| [`main-function`](main-function/README.md) | on, max 50 | a long script runs its code without a main function | ❌ |
| [`functions-first`](functions-first/README.md) | on, note | a function is defined after code that runs | ❌ |
| [`function-keyword`](function-keyword/README.md) | on, note | function declarations mix function f, f() and function f() | ❌ |
| [`file-comment`](file-comment/README.md) | on | a file has no comment at the top saying what it is | ❌ |
| [`function-comment-sections`](function-comment-sections/README.md) | on, note | a function comment does not describe the arguments the function reads | ❌ |
| [`todo-format`](todo-format/README.md) | on, pattern, note | a TODO without an owner: TODO(name) | ❌ |
| [`formatting`](formatting/README.md) | on, indent 2, note | the code is not formatted like shfmt formats it | ❌ |
| [`indentation`](indentation/README.md) | on, indent 2, note | a line is not indented with the configured width | ❌ |
| [`trailing-whitespace`](trailing-whitespace/README.md) | on, note | a line ends with blanks | ❌ |
| [`final-newline`](final-newline/README.md) | on, note | a file does not end with a line feed | ❌ |
| [`then-do-same-line`](then-do-same-line/README.md) | on, note | then or do alone on its line | ❌ |
| [`one-statement-per-line`](one-statement-per-line/README.md) | on, note | several commands on one line, separated by ; | ❌ |
| [`braced-variables`](braced-variables/README.md) | off, note | an expansion without braces: $var instead of ${var} | ✅ `shelldre:S7680` |
| [`test-brackets`](test-brackets/README.md) | on, note | [ … ] or test in a bash script instead of [[ … ]] | ✅ `shelldre:S7688` |
| [`alias-in-script`](alias-in-script/README.md) | on | an alias in a script: use a function | ❌ |
| [`string-as-array`](string-as-array/README.md) | on | a list of words in a string, split unquoted: use an array | ❌ |
| [`duplicated-string`](duplicated-string/README.md) | on, max 2, note | the same string written several times: make it a constant | ✅ `shelldre:S1192` |
| [`magic-number`](magic-number/README.md) | on, note | a number with no name | ❌ |
| [`file-extension`](file-extension/README.md) | on, note | an executable script ends in .sh or .bash | ❌ |
| [`shebang-style`](shebang-style/README.md) | on, note | the scripts of a project mix shebangs | ❌ |
| [`setuid`](setuid/README.md) | on, error | a script with the setuid or setgid bit | ❌ |
| **Copies, ShellCheck, and the checks of the check itself** | | | |
| [`duplication`](duplication/README.md) | on | a block of code is a copy of another one | ❌ |
| [`shellcheck`](shellcheck/README.md) | on when installed | ShellCheck findings, one rule per SC code | ❌ |
| [`parse-error`](parse-error/README.md) | always | a file is not valid bash | ❌ |
| [`baseline-stale`](baseline-stale/README.md) | always, with a baseline | a baseline row tolerates more than the code needs: lower it | ❌ |
| [`disable-directive`](disable-directive/README.md) | always | a bashq-disable comment with no reason, an unknown rule, or nothing to turn off | ❌ |

The **SonarQube** column says whether SonarQube Cloud and Server (paid
editions; Community Build does not analyse shell) have a rule for the same
problem: ✅ with its key, or ❌. Sonar's shell rules live in two
repositories, `shelldre` (code quality) and `shell` (security); `secrets`
is its secret detection, which runs on every file. Sonar no longer
publishes its rule list outside SonarQube, so the column is built from
the rule keys and titles found in Sonar's announcements and in public
reports, as of December 2026. See
[bashq, SonarQube and ShellCheck](../docs/comparison.md).

Sonar rules with no bashq equivalent: `shelldre:S7674` (quote
expansions: ShellCheck's SC2086, which bashq runs), `shelldre:S7679`
(copy positional parameters into named locals), `shelldre:S7682`
(explicit return at the end of a function), `shelldre:S1481` (unused
local: ShellCheck's SC2034), `shell:S4423` (weak SSL/TLS protocols),
`shell:S6506` (HTTPS downgrade on redirect: `curl` without
`--proto '=https'`).

A rule with a max reports a value **over** it: a function at exactly 15
passes `cognitive-complexity`, a line of exactly 100 characters passes
`line-length`.

## A rule's folder

Each rule has its folder, `rules/<rule>/`. Adding a rule is adding a folder, and a line to `rules.go`; the engine, `internal/check`, does not change.

| File | Holds |
| --- | --- |
| `rule.go` | the rule's code: a Go package whose `init` registers the rule (name, summary, severity, default threshold or options) and its check with `internal/check`, when [`rules.go`](rules.go) imports it |
| `rule_test.go` | its Go tests: scripts and the findings expected on them ([`checktest`](../internal/check/checktest/checktest.go)) |
| `README.md` | the rule's page, laid out as SonarQube's: **Why is this an issue?** with a noncompliant example, **How to fix it** with a compliant solution, **What bashq reports**, **What is not reported**, **Resources** |
| `proof.test.sh` | the proof that the problem is real: a [bashx](https://github.com/XavierChevalier/bashx) test file that runs the code the rule reports, with bash, and checks that it goes wrong as the page says |

A proof:

1. writes the code the rule reports and its fix, and checks that bashq
   reports the first and not the second;
2. runs them, and checks each thing the page says about bash, a command or
   the system: a status, an output, a file created, a command run or not.

A rule that measures or enforces a convention (a length, a name, a layout)
makes no claim about what bash does: its proof checks the counts and the
example of its page.

The proofs run offline, without root. A case that needs a command that is
not installed (docker, shellcheck…) is skipped, and says so.

### Run them

```bash
go install github.com/XavierChevalier/bashx/cmd/bashx@v0.7.0
go build -o bashq ./cmd/bashq
BASHQ="$PWD/bashq" bashx test rules
```

`BASHQ` is the bashq to check (default: `bashq` on the `PATH`). CI runs
them in the `proofs` job.

### Write one

The helpers are in [lib.sh](lib.sh): `proof::write` writes a file in the
case's temporary directory, `proof::reports` and `proof::silent` run bashq
with only the rule on, `proof::requires` skips a case without a command.
Name each case after the claim it checks:
`test_the_bare_exit_reports_success_after_the_failure`.

The checks of the check itself (`parse-error`, `shellcheck`, `duplication`,
`baseline-stale`, `disable-directive`) are part of the engine: their
folders hold the page and the proof, not code.
