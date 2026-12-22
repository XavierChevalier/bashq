# bashq

[![CI](https://github.com/XavierChevalier/bashq/actions/workflows/ci.yml/badge.svg)](https://github.com/XavierChevalier/bashq/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/XavierChevalier/bashq)](https://github.com/XavierChevalier/bashq/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

Code quality for bash: complexity, duplication and a quality gate, like
SonarQube, for the language SonarQube's free edition does not analyse.

- **Measure** every function: cognitive complexity (SonarSource's metric,
  adapted to bash), cyclomatic complexity, length, nesting depth. Plus lines
  of code and comments for every file.
- **Explain** a score line by line with `bashq explain`, the way SonarQube
  annotates a function.
- **Find copies**: blocks of code duplicated within a script or across
  scripts, whatever their indentation, quoting style or comments.
- **Gate** with `bashq check`. It applies thresholds, merges in ShellCheck's
  findings, and fails on new issues only: a baseline keeps today's debt, and
  that baseline can only shrink. Beyond the measures, [142 rules](rules/README.md)
  check what ShellCheck does not: dead and duplicated functions across
  files, identical branches, variables that leak out of functions, `(( ))`
  that stops a `set -e` script, network calls with no timeout, scripts
  without `set -euo pipefail`, commented-out code, naming and layout
  (`shfmt`), bash features newer than the version you target, and
  security: `curl | bash`, `curl -k`, `ssh host "$cmd"`, secrets on the
  command line or in the code, `chmod 777`, unpinned packages.
- **Look inside** CI workflows (GitHub Actions, GitLab CI), Dockerfiles and
  Makefiles: their shell code gets the same rules, reported at its line in
  the host file ([Embedded shell](docs/embedded.md)).
- **Report** as text, JSON, SARIF (GitHub code scanning), GitHub
  annotations, SonarQube's generic issues, or Prometheus metrics for a
  Grafana dashboard.

Everything is computed on the syntax tree of [mvdan/sh](https://github.com/mvdan/sh),
the parser behind shfmt. Heredocs, quotes, comments and the awk or jq
programs inside a script cannot fool it. One static binary, no runtime. A
370-script repository takes 2 s on 4 CPUs. ShellCheck adds 15 s the first
time, then only what the scripts that changed need.

## Install

```bash
go install github.com/XavierChevalier/bashq/cmd/bashq@latest
bashq version
```

Or download a binary for Linux or macOS from the
[releases](https://github.com/XavierChevalier/bashq/releases/latest).
ShellCheck is optional: bashq runs it when it is on the `PATH`. All the
ways to install: [Installation](docs/installation.md).

## Quick start

[`examples/deploy`](examples/deploy) holds two scripts that deploy and roll
back an app. Check them:

```console
$ bashq check examples/deploy
examples/deploy/deploy.sh:15 warning deploy::main has a cognitive complexity of 19 (max 15) [cognitive-complexity]
examples/deploy/rollback.sh:9 warning 25 lines duplicate examples/deploy/deploy.sh:52-76 [duplication]
examples/deploy/rollback.sh:9:1 warning rollback::switch has the same body as deploy::switch at examples/deploy/deploy.sh:52: keep one, in a library both source [identical-functions]

✗ 3 issues: cognitive-complexity 1, duplication 1, identical-functions 1 (2 files, 6 functions)
```

Where does the 19 come from?

```console
$ bashq explain examples/deploy/deploy.sh:deploy::main
deploy::main examples/deploy/deploy.sh:15: cognitive complexity 19, cyclomatic 9, 35 lines, nesting 4

  15     │ deploy::main() {
  ...
  28 +1  │   for host in "$@"; do  # +1 for
  29 +2  │     if ! ssh "${SSH_OPTS[@]}" "${host}" true; then  # +2 if (nesting 1)
  ...
  33 +2  │     if [[ "${dry_run}" == true ]]; then  # +2 if (nesting 1)
  34     │       echo "would deploy ${version} to ${host}"
  35 +1  │     else  # +1 else
  36 +3  │       for ((attempt = 1; attempt <= TRIES; attempt++)); do  # +3 for (nesting 2)
  37 +4  │         if scp "${SSH_OPTS[@]}" "app-${version}.tar.gz" "${host}:${RELEASES}/"; then  # +4 if (nesting 3)
```

Each `if` and loop costs 1, plus 1 for every structure it sits in. The
upload retry loop alone costs 11, because it is nested three levels deep.
Extract it into a function of its own and both functions drop under 15.

All the measures, highest first:

```console
$ bashq metrics examples/deploy
  cognitive  cyclomatic  lines  nesting
         19           9     35        4  deploy::main examples/deploy/deploy.sh:15
          1           2     21        1  deploy::switch examples/deploy/deploy.sh:52
          1           2     21        1  rollback::switch examples/deploy/rollback.sh:9
  ...

2 files, 120 lines (98 of code), 6 functions, cognitive complexity 22, 50 duplicated lines (41.7 %)
```

On an existing project, accept today's debt once and fail only on what gets
worse:

```bash
bashq init       # writes .bashq.yaml
bashq baseline   # writes .bashq-baseline.tsv; add "baseline: .bashq-baseline.tsv" to .bashq.yaml
bashq check      # passes; fails on a new issue, a function that got worse, or a row to lower
```

`bashq fix` edits the scripts for the issues that take no decision: a missing
`--` before a file, a disable comment that turns off nothing, the layout
([which](docs/cli.md#bashq-fix)).

A finding you keep on purpose is turned off where it is, with its reason
([disable comments](docs/disable.md)):

```bash
# bashq-disable-next-line magic-number -- 86400: the API counts in seconds per day
(( ttl = days * 86400 ))
```

## Documentation

Start with **[Getting started](docs/getting-started.md)**: a project from its
first check to a quality gate in CI. Everything else is in the
**[documentation index](docs/README.md)**:

| Guides | Reference |
| --- | --- |
| [Installation](docs/installation.md) | [Command line](docs/cli.md): every command, option and exit code |
| [Getting started](docs/getting-started.md) | [Metrics](docs/metrics.md): how each measure is counted |
| [Baseline and ratchet](docs/baseline.md), [disable comments](docs/disable.md) | [Rules](rules/README.md): what each rule reports and how to fix it |
| [CI and dashboards](docs/ci.md) | [Configuration](docs/configuration.md): `.bashq.yaml` |
| [bashq, SonarQube and ShellCheck](docs/comparison.md) | [How it works](docs/how-it-works.md), and the Go API |
| [Troubleshooting](docs/troubleshooting.md) | [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) |

## Companion

[bashx](https://github.com/XavierChevalier/bashx) tests bash: unit tests,
coverage and mutation testing. bashq measures the code those tests cover.

## License

[MIT](LICENSE)
