[Documentation](README.md) › Getting started

# Getting started

From a first look at a project to a quality gate in CI, in five steps. The
examples use [`examples/deploy`](../examples/deploy), two scripts that
deploy an app and roll it back. Run them from a clone of bashq, or follow
along on your own scripts.

## 1. Measure

```console
$ bashq metrics examples/deploy
  cognitive  cyclomatic  lines  nesting
         19           9     35        4  deploy::main examples/deploy/deploy.sh:15
          1           2     21        1  deploy::switch examples/deploy/deploy.sh:52
          1           2     21        1  rollback::switch examples/deploy/rollback.sh:9
          1           2     41        1  (top level) examples/deploy/rollback.sh:1
          0           1      3        0  deploy::usage examples/deploy/deploy.sh:10
          0           1      3        0  journalctl_tail examples/deploy/deploy.sh:75
          0           1      3        0  journalctl_tail examples/deploy/rollback.sh:32

2 files, 120 lines (98 of code), 6 functions, cognitive complexity 22, 50 duplicated lines (41.7 %)
```

The functions come sorted by cognitive complexity, highest first. On a big
project, `--top 20` shows where to look first.

## 2. Check

```console
$ bashq check examples/deploy
examples/deploy/deploy.sh:15 warning deploy::main has a cognitive complexity of 19 (max 15) [cognitive-complexity]
examples/deploy/rollback.sh:9 warning 25 lines duplicate examples/deploy/deploy.sh:52-76 [duplication]
examples/deploy/rollback.sh:9:1 warning rollback::switch has the same body as deploy::switch at examples/deploy/deploy.sh:52: keep one, in a library both source [identical-functions]

✗ 3 issues: cognitive-complexity 1, duplication 1, identical-functions 1 (2 files, 6 functions)
$ echo $?
1
```

Three issues, so the check fails with exit code 1. With ShellCheck installed,
its findings show up here too, as `SC…` rules.

## 3. Understand and fix

```console
$ bashq explain examples/deploy/deploy.sh:deploy::main
…
  36 +3  │       for ((attempt = 1; attempt <= TRIES; attempt++)); do  # +3 for (nesting 2)
  37 +4  │         if scp "${SSH_OPTS[@]}" "app-${version}.tar.gz" "${host}:${RELEASES}/"; then  # +4 if (nesting 3)
  38     │           break
  39     │         fi
  40 +4  │         if ((attempt == TRIES)); then  # +4 if (nesting 3)
…
```

The upload retry loop costs 11 of the 19 because it sits three levels deep.
Move it into a function:

```bash
# Uploads the release archive to <host>, TRIES attempts.
deploy::upload() {
  local host="$1" version="$2" attempt
  for ((attempt = 1; attempt <= TRIES; attempt++)); do
    if scp "${SSH_OPTS[@]}" "app-${version}.tar.gz" "${host}:${RELEASES}/"; then
      return 0
    fi
    sleep $((attempt * 2))
  done
  echo "upload to ${host} failed" >&2
  return 1
}
```

`deploy::main` then calls `deploy::upload "${host}" "${version}" || return 1`
and drops to 8, while `deploy::upload` is 3. The duplication goes the same
way: `rollback.sh` sources a library holding `switch` instead of carrying a
copy of it, which clears both `duplication` (the copied lines) and
`identical-functions` (the copied function).

## 4. Configure and baseline

A real project has more debt than one afternoon can pay. Write a
configuration, then accept the current issues:

```console
$ bashq init
wrote .bashq.yaml
$ bashq baseline
wrote .bashq-baseline.tsv: 3 rows for 3 issues
add it to .bashq.yaml so that check uses it:
  baseline: .bashq-baseline.tsv
```

Uncomment `baseline: .bashq-baseline.tsv` in `.bashq.yaml`, then:

```console
$ bashq check
✓ No issues (2 files, 6 functions; 3 baselined)
```

From now on the check fails on a new issue, on a function that gets worse,
and on a baseline row that tolerates more than the code needs, so the
baseline only shrinks. [Baseline and ratchet](baseline.md) has the details.

Commit both files.

## 5. Gate in CI

```yaml
# .github/workflows/quality.yml
name: Quality
on: [push, pull_request]
permissions:
  contents: read
jobs:
  bashq:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version: stable
      - run: go install github.com/XavierChevalier/bashq/cmd/bashq@v0.1.0 # x-release-please-version
      - run: bashq check --shellcheck always --format github
```

Issues show up as annotations on the pull request.
[CI and dashboards](ci.md) covers SARIF, other CIs, SonarQube and Grafana.
