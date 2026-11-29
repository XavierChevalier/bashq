[Documentation](README.md) › Rules

# Rules

`bashq check` applies these rules. `bashq rules` lists them with the
settings in force (defaults, then [`.bashq.yaml`](configuration.md)).

| Rule | Default | Reports |
| --- | --- | --- |
| **Measures** | | |
| [`cognitive-complexity`](#cognitive-complexity) | on, max 15 | a function, or the code outside functions, too hard to understand |
| [`cyclomatic-complexity`](#cyclomatic-complexity) | off, max 20 | a function, or the code outside functions, with too many paths |
| [`function-length`](#function-length) | on, max 70 | a function longer than a screen |
| [`nesting-depth`](#nesting-depth) | on, max 4 | control structures nested too deep |
| [`condition-complexity`](#condition-complexity) | on, max 3 | a condition with too many `&&` and `\|\|` |
| [`function-parameters`](#function-parameters) | on, max 5 | a function that reads too many positional parameters |
| [`file-length`](#file-length) | on, max 1000 | a file too long |
| [`functions-per-file`](#functions-per-file) | on, max 30 | a file that defines too many functions |
| [`line-length`](#line-length) | on, max 100 | a line wider than the max, in characters |
| **Practices** | | |
| [`unbounded-loop`](#unbounded-loop) | on | a loop with no upper bound: `while true`, `while :` |
| [`missing-local`](#missing-local) | on | a variable a function assigns without `local` |
| [`strict-mode`](#strict-mode) | on | a script without `set -euo pipefail` |
| [`function-naming`](#function-naming) | on, `snake_case` | a function name off the naming convention |
| [`function-comment`](#function-comment) | on, max 20 | a function over 20 lines with no comment above it |
| [`commented-code`](#commented-code) | on | code left in a comment |
| [`todo-comment`](#todo-comment) | off | `TODO`, `FIXME`, `XXX`, `HACK` comments |
| **Security** | | |
| [`dynamic-code`](#dynamic-code) | on | `eval` or `sh -c` of a string built at run time |
| [`remote-code`](#remote-code) | on, error | code downloaded and run unread: `curl … \| bash` |
| [`hardcoded-tmp`](#hardcoded-tmp) | on | a fixed path in `/tmp`, `/var/tmp` or `/dev/shm` |
| [`hardcoded-secret`](#hardcoded-secret) | on, error | a password, token or key written in the code |
| **Copies and ShellCheck** | | |
| [`duplication`](#duplication) | on | a block of code that is a copy of another one |
| [`shellcheck`](#shellcheck) | on when installed | ShellCheck's findings, as `SC1234` rules |
| [`parse-error`](#parse-error) | always | a file that is not valid bash |
| [`baseline-stale`](#baseline-stale) | always, with a baseline | a baseline row to lower or remove |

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
deploy.sh:12 warning deploy::main has a cognitive complexity of 17 (max 15) [cognitive-complexity]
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
loop in a loop in an `if` in a `case`.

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
  command;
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
`#!/usr/bin/env -S bash -euo pipefail`) or when a `set` at the top level of
the file turns them on, in any spelling: `set -euo pipefail`,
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
echo "${expected_sha256}  install.sh" | sha256sum -c -
bash install.sh
```

## hardcoded-tmp

A path inside `/tmp`, `/var/tmp` or `/dev/shm` is written in the code:
`/tmp/app.log`, `"/tmp/build-$$"`. Every user can write there: another one
can create the file first, as a link to one of your files that the script
then overwrites, or as a file of theirs that it then reads. Two runs at
once also share it.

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

## duplication

A block of at least 15 commands and keywords, spanning at least 10 lines,
appears elsewhere ([how copies are found](metrics.md#duplicated-lines)). The
finding is on the later copy and names the earlier one. SARIF and Sonar
reports carry it as a related location.

```text
rollback.sh:8 warning 23 lines duplicate deploy.sh:46-68 [duplication]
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
The file is not measured, and the check fails until it is fixed: a baseline
cannot tolerate a parse error.

bashq parses every file as bash, including `#!/bin/sh` scripts: bash is a
superset of POSIX sh for parsing purposes. It does not parse zsh.

## baseline-stale

A [baseline](baseline.md) row tolerates more than the code needs. A function
got simpler, or a finding is gone. Run `bashq baseline` to rewrite the
baseline, and commit it with the improvement. This keeps the baseline
shrinking: debt paid off cannot come back unnoticed.

`--no-ratchet` turns this rule off for one run.
