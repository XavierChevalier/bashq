[Documentation](../../docs/README.md) › [Rules](../README.md) › `substitution-depth`

# substitution-depth

| Reports | Default |
| --- | --- |
| command substitutions nested too deep | on, max 2 |

## Why is this an issue?

`$(dirname $(cd $(dirname "$1") && pwd))` is read from the inside out,
and each level brings its own quoting: a `"` inside a `$( … )` starts a new
string, so the quotes of three levels pile up on one line. No inner result
has a name, and none can be printed when the line goes wrong. The depth is
a convention (at most 2 by default): bash computes the same result either
way.

### Noncompliant code example

<!--
```bash run
mkdir -p project/bin && touch project/bin/tool
```
-->

```bash file=setup.sh
#!/usr/bin/env bash
root=$(dirname $(cd $(dirname "$1") && pwd))
echo "${root}"
```

```console
$ bashq check --rule substitution-depth setup.sh
setup.sh:2:6 warning command substitutions nested 3 deep: give the inner results a name (max 2) [substitution-depth]

✗ 1 issue: substitution-depth 1 (1 file, 0 functions)
$ bash setup.sh project/bin/tool
…/project
```

## How to fix it

Give the inner results a name, one per line.

### Compliant solution

```bash file=setup.sh
#!/usr/bin/env bash
dir="$(dirname "$1")"
dir="$(cd "${dir}" && pwd -P)"
root="$(dirname "${dir}")"
echo "${root}"
```

The named results give the same directory:

```console
$ bashq check --rule substitution-depth setup.sh
✓ No issues (1 file, 0 functions)
$ bash setup.sh project/bin/tool
…/project
```

## What bashq reports

Command and process substitutions nested deeper than the max (default 2).
Backticks count like `$( … )`, and `<( … )` too. The finding is on the
outermost substitution, with the depth of its deepest branch.

```bash file=other.sh
#!/usr/bin/env bash
a=$(dirname `cd \`dirname "$1"\` && pwd`)
diff <(sort <(cut -d: -f1 <(cat /etc/passwd))) /dev/null
echo "${a}"
```

```console
$ bashq check --rule substitution-depth other.sh
other.sh:2:3 warning command substitutions nested 3 deep: give the inner results a name (max 2) [substitution-depth]
other.sh:3:6 warning command substitutions nested 3 deep: give the inner results a name (max 2) [substitution-depth]

✗ 2 issues: substitution-depth 2 (1 file, 0 functions)
```

## What is not reported

Substitutions side by side do not add up: each of these is 2 deep.

```bash file=side.sh
#!/usr/bin/env bash
echo "$(basename "$(pwd)") $(dirname "$(pwd)") $(date "+$(echo %Y)")"
```

```console
$ bashq check --rule substitution-depth side.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: Command Substitution](https://www.gnu.org/software/bash/manual/bash.html#Command-Substitution)
  and [Process Substitution](https://www.gnu.org/software/bash/manual/bash.html#Process-Substitution).
