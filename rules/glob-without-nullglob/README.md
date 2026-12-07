[Documentation](../../docs/README.md) › [Rules](../README.md) › `glob-without-nullglob`

# glob-without-nullglob

| Reports | Default |
| --- | --- |
| a loop over a glob runs once on the pattern when nothing matches | on |

## Why is this an issue?

When a glob matches no file, bash leaves the pattern as it is. A `for` loop
over `*.log` in a directory with no log then runs its body once, on a file
named `*.log` that does not exist: the body copies, rotates or removes a
file that is not there, and fails or does worse.

### Noncompliant code example

`rotate.sh`:

```bash
#!/usr/bin/env bash
for f in *.log; do
  echo "rotating ${f}"
done
```

```text
rotate.sh:2:1 warning with no match, the loop runs once on the pattern itself: shopt -s nullglob, or start the body with [[ -e $f ]] || continue [glob-without-nullglob]
```

In a directory with no log, the script prints `rotating *.log`. With logs
to rotate (`a.log`, `b.log`), the loop does what it should, which is why
the mistake goes unseen.

## How to fix it

`shopt -s nullglob` before the loop: a glob with no match then expands to
nothing, and the loop runs zero times. Or start the body with
`[[ -e $f ]] || continue`.

### Compliant solution

```bash
#!/usr/bin/env bash
shopt -s nullglob
for f in *.log; do
  echo "rotating ${f}"
done
```

With no log, the loop runs zero times, and the script succeeds without
printing anything.

The check in the body skips the pattern too, with the same result:

```bash
#!/usr/bin/env bash
for f in *.log; do
  [[ -e $f ]] || continue
  echo "rotating ${f}"
done
```

## What bashq reports

A `for` loop over an unquoted glob (`*.log`, `"$dir"/*/`) in a file that
never sets `nullglob` or `failglob`, when the first statement of its body
does not test a path built from the loop variable.

## What is not reported

- a body whose first statement tests the path: `[[ -e $f ]] || continue`,
  `[ -f "$f" ] || break`, `if [[ -d $d ]]; then`;
- a file that sets `shopt -s nullglob` or `failglob` anywhere: the rule is
  off for it.

```bash
#!/usr/bin/env bash
for f in *.log; do
  [ -f "$f" ] || break
done
for d in */; do
  if [[ -d $d ]]; then echo "$d"; fi
done
```

`failglob` makes a glob with no match an error: the loop does not run,
bash says which pattern matched nothing (`no match: *.log`), and the
script fails with status 1:

```bash
#!/usr/bin/env bash
shopt -s failglob
for f in *.log; do
  echo "rotating ${f}"
done
```

## Resources

- [Bash manual: Filename Expansion](https://www.gnu.org/software/bash/manual/bash.html#Filename-Expansion):
  "If no matching filenames are found, and the shell option `nullglob` is
  disabled, the word is left unchanged."
- [Bash manual: The Shopt Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Shopt-Builtin):
  `nullglob`, `failglob`.
