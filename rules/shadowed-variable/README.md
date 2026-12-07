[Documentation](../../docs/README.md) › [Rules](../README.md) › `shadowed-variable`

# shadowed-variable

| Reports | Default |
| --- | --- |
| a local hides a global from the functions it calls | on |

## Why is this an issue?

Bash scopes are dynamic: a function sees the variables of the functions
that called it. While `run`, which declares `local count`, calls `bump`,
the `count` that `bump` reads and changes is `run`'s local, not the global
it means. The global keeps its old value, and the change is lost when `run`
returns.

### Noncompliant code example

`counter.sh`:

```bash
#!/usr/bin/env bash
count=0
bump() { count=$(( count + 1 )); echo "bump sees ${count}"; }
log_count() { echo "global count: ${count}"; }
run() {
  local count=10
  bump
  log_count
}
run
echo "after run: ${count}"
```

```text
counter.sh:6:9 warning local count in run hides the global count that bump uses: rename one of them [shadowed-variable]
```

The script prints `bump sees 11`, `global count: 11`, then
`after run: 0`: `bump` counted from `run`'s 10, not from the global 0, and
after `run` the global count is still 0.

## How to fix it

Rename the local, or pass the value as an argument.

### Compliant solution

```bash
#!/usr/bin/env bash
count=0
bump() { count=$(( count + 1 )); echo "bump sees ${count}"; }
log_count() { echo "global count: ${count}"; }
run() {
  local runs=10
  bump
  log_count
}
run
echo "after run: ${count}"
```

`bump` now counts the global: the script prints `bump sees 1`,
`global count: 1`, then `after run: 1`.

## What bashq reports

A global is a variable assigned outside functions. The `local` is reported
when a function called from its function, directly or through other calls
in the same file, uses the global (reads or assigns it) without declaring
it local itself.

## What is not reported

- a local named like a global on its own, in a function that calls no
  function using the global: that is what `local` is for;
- a local whose callees declare the name local themselves (`bump` below);
- `declare -g`, which names the global and is not a local.

```bash
#!/usr/bin/env bash
count=0
bump() { local count=1; echo "${count}"; }
alone() { local count=5; echo "${count}"; }
reset() { declare -g count=0; bump; }
run() { local count=10; bump; }
```

`declare -g` sets the global even under a caller's local: when `run`
declares `local count=1` and calls a function that runs
`declare -g count=5`, `run` still sees 1 and the global becomes 5.

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions):
  "Bash uses dynamic scoping to control a variable's visibility within
  functions."
- [Bash manual: Bash Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins):
  `declare -g` and `local`.
