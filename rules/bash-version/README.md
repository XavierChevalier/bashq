[Documentation](../../docs/README.md) › [Rules](../README.md) › `bash-version`

# bash-version

| Reports | Default |
| --- | --- |
| a feature newer than the bash version targeted | on, target 3.2 |

## Why is this an issue?

The code uses a feature newer than the bash version the project targets.
The default target is 3.2, the bash that macOS still ships as `/bin/bash`:
a script that must run there cannot use bash 4. On a bash too old for it,
the feature is a syntax error or an unknown option, and the script fails
where it was not tested.

### Noncompliant code example

```bash file=sync.sh
#!/usr/bin/env bash
# Counts the hosts of each region.
hosts="eu-1 us-1 eu-2"
count=0
declare -A per_region
for host in ${hosts}; do
  per_region[${host%-*}]=$(( ${per_region[${host%-*}]:-0} + 1 ))
  count=$((count + 1))
done
echo "eu: ${per_region[eu]}"
```

```console
$ bashq check --rule bash-version sync.sh
sync.sh:5:1 warning declare -A (associative array) needs bash 4.0, newer than the 3.2 targeted: macOS still ships bash 3.2; raise rules.bash-version.options.target if you do not support it [bash-version]

✗ 1 issue: bash-version 1 (1 file, 0 functions)
$ bash sync.sh
eu: 2
```

It runs with the bash of this machine. The bash 3.2 of macOS stops at
`declare -A` with `declare: -A: invalid option`.

## How to fix it

Use the older form, or raise the target to the oldest bash you support.

| Newer | Older form |
| --- | --- |
| `declare -A` | a `case`, or one variable per key |
| `${v,,}` | `tr '[:upper:]' '[:lower:]'` |
| `mapfile -t a` | a `while IFS= read -r line` loop |
| `${a[-1]}` | `${a[${#a[@]}-1]}` |

### Compliant solution

```bash file=sync.sh
#!/usr/bin/env bash
# Counts the hosts of each region.
hosts="eu-1 us-1 eu-2"
eu=0
for host in ${hosts}; do
  case ${host%-*} in eu) eu=$((eu + 1)) ;; esac
done
echo "eu: ${eu}"
```

```console
$ bashq check --rule bash-version sync.sh
✓ No issues (1 file, 0 functions)
$ bash sync.sh
eu: 2
```

The older forms of the table give what the newer features give:

```console
$ v="MiXed Case"; echo "${v,,}"; printf '%s\n' "$v" | tr '[:upper:]' '[:lower:]'
mixed case
mixed case
$ mapfile -t a < <(printf 'one\ntwo words\nthree\n')
> b=(); while IFS= read -r line; do b+=("$line"); done < <(printf 'one\ntwo words\nthree\n')
> echo "${#a[@]} ${#b[@]}"; [[ "${a[*]}" == "${b[*]}" ]] && echo "same lines"
3 3
same lines
$ a=(x y z); echo "${a[-1]} ${a[${#a[@]}-1]}"
z z
```

## What bashq reports

| Version | Features |
| --- | --- |
| 4.0 | `declare -A` / `local -A` / `typeset -A`, `${v,,}` `${v^^}` `${v,}` `${v^}`, `mapfile` / `readarray`, `\|&`, `&>>`, `;&` and `;;&` in a `case`, `coproc`, `{1..9..2}`, `shopt -s globstar` |
| 4.2 | `[[ -v var ]]`, `declare -g`, a negative length `${v:1:-1}` |
| 4.3 | a negative index `${a[-1]}`, `declare -n` / `local -n`, `wait -n` |
| 4.4 | `${v@Q}` and the other `@` transformations |
| 5.0 | `$EPOCHSECONDS`, `$EPOCHREALTIME`, `$BASH_ARGV0` |
| 5.1 | `$SRANDOM` |

Set the oldest bash you support as `major.minor`, in `.bashq.yaml`:

```bash file=.bashq.yaml
rules:
  bash-version:
    options: {target: "4.0"}
```

```bash file=newer.sh
#!/usr/bin/env bash
echo "${EPOCHSECONDS}"
```

```bash file=sync.sh
#!/usr/bin/env bash
declare -A per_region
per_region[eu]=2
echo "eu: ${per_region[eu]}"
```

```console
$ bashq check --rule bash-version sync.sh newer.sh
newer.sh:2:7 warning $EPOCHSECONDS needs bash 5.0, newer than the 4.0 targeted: raise rules.bash-version.options.target if you no longer support bash 4.0 [bash-version]

✗ 1 issue: bash-version 1 (2 files, 0 functions)
```

## What is not reported

The features are read on the syntax tree: the same text in a string or a
comment is not reported.

```bash file=text.sh
#!/usr/bin/env bash
# declare -A per_region, mapfile -t lines, ${v,,}
echo 'declare -A per_region; mapfile -t lines; ${v,,} ${a[-1]}'
```

```console
$ bashq check --rule bash-version text.sh
✓ No issues (1 file, 0 functions)
```

A target bashq cannot read, such as `latest`, does not turn the rule off:
bashq stops on it, before checking anything.

```bash file=.bashq.yaml
rules:
  bash-version:
    options: {target: latest}
```

```console
$ bashq check --rule bash-version sync.sh newer.sh; echo "exit status: $?"
bashq check: rule bash-version: option target is "latest": want a bash version: major.minor, such as 4.4
exit status: 2
```

## Resources

- [Bash NEWS](https://git.savannah.gnu.org/cgit/bash.git/tree/NEWS): the
  version each feature came with.
