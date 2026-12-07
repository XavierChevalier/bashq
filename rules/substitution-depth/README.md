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

```bash
#!/usr/bin/env bash
root=$(dirname $(cd $(dirname "$1") && pwd))
echo "${root}"
```

Given `project/bin/tool`, it prints the full path of `project`. bashq
reports the outermost substitution:

```text
setup.sh:2:6 warning command substitutions nested 3 deep: give the inner results a name (max 2) [substitution-depth]
```

## How to fix it

Give the inner results a name, one per line.

### Compliant solution

```bash
#!/usr/bin/env bash
dir="$(dirname "$1")"
dir="$(cd "${dir}" && pwd -P)"
root="$(dirname "${dir}")"
echo "${root}"
```

The named results give the same directory.

## What bashq reports

Command and process substitutions nested deeper than the max (default 2).
Backticks count like `$( … )`, and `<( … )` too. The finding is on the
outermost substitution, with the depth of its deepest branch.

```bash
#!/usr/bin/env bash
a=$(dirname `cd \`dirname "$1"\` && pwd`)
diff <(sort <(cut -d: -f1 <(cat /etc/passwd))) /dev/null
echo "${a}"
```

Both lines are reported, 3 deep: line 2 on its `$(`, line 3 on its first
`<(`.

## What is not reported

Substitutions side by side do not add up: each of these is 2 deep.

```bash
#!/usr/bin/env bash
echo "$(basename "$(pwd)") $(dirname "$(pwd)") $(date "+$(echo %Y)")"
```

## Resources

- [Bash manual: Command Substitution](https://www.gnu.org/software/bash/manual/bash.html#Command-Substitution)
  and [Process Substitution](https://www.gnu.org/software/bash/manual/bash.html#Process-Substitution).
