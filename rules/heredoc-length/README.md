[Documentation](../../docs/README.md) › [Rules](../README.md) › `heredoc-length`

# heredoc-length

| Reports | Default |
| --- | --- |
| a heredoc is too long: make it a template file | on, max 50 |

## Why is this an issue?

A long heredoc is a document inside the code: the script's logic is lost
between screens of text, the text gets no syntax highlighting nor checks of
its own language, and a change to the text shows up as a change to the
script. The rule makes no claim about what bash does; it bounds a length.

### Noncompliant code example

The page is long, so a helper writes it: `body N` prints N lines of HTML
that use `${name}`.

```bash file=gen.sh
body() {
  local i
  for ((i = 1; i <= $1; i++)); do echo "<p>line ${i} for \${name}</p>"; done
}
```

A script that renders a page of 80 lines from a heredoc:

```console
$ source gen.sh
$ { echo '#!/usr/bin/env bash'; echo 'name=$1'; echo 'page=$(cat <<EOF'; body 80; echo 'EOF'; echo ')'; echo 'printf "%s\n" "${page}"'; } >render.sh
$ head -n 5 render.sh
#!/usr/bin/env bash
name=$1
page=$(cat <<EOF
<p>line 1 for ${name}</p>
<p>line 2 for ${name}</p>
$ bashq check --rule heredoc-length render.sh
render.sh:3:12 warning heredoc is 80 lines long: move it to a template file (max 50) [heredoc-length]

✗ 1 issue: heredoc-length 1 (1 file, 0 functions)
$ bash render.sh world >before.txt; tail -n 1 before.txt
<p>line 80 for world</p>
```

## How to fix it

Move the text to a template file next to the script, and fill it with
`envsubst` or `sed`.

### Compliant solution

```bash file=render.sh
#!/usr/bin/env bash
name=$1
sed "s/\${name}/${name}/g" "$(dirname "${BASH_SOURCE[0]}")/page.html.tmpl"
```

The template prints what the heredoc printed:

```console
$ body 80 >page.html.tmpl
$ bashq check --rule heredoc-length render.sh
✓ No issues (1 file, 0 functions)
$ bash render.sh world | cmp - before.txt && echo "same output"
same output
```

## What bashq reports

A heredoc whose body is longer than the max: 50 lines pass, 51 are
reported, with `<<` or `<<-`. The finding is on the `<<`.

```console
$ { echo 'cat <<EOF'; body 50; echo 'EOF'; } >at.sh
$ bashq check --rule heredoc-length at.sh
✓ No issues (1 file, 0 functions)
$ { echo 'cat <<-EOF'; body 51; printf '\tEOF\n'; } >over.sh
$ bashq check --rule heredoc-length over.sh
over.sh:1:5 warning heredoc is 51 lines long: move it to a template file (max 50) [heredoc-length]

✗ 1 issue: heredoc-length 1 (1 file, 0 functions)
```

## What is not reported

- a heredoc an interpreter reads as its program, such as `python3 <<'PY'`:
  it is [`embedded-program-length`](../embedded-program-length/README.md)'s, not this
  rule's;
- a here-string (`<<<`), which is not a heredoc.

```console
$ { echo "python3 <<'PY'"; for i in $(seq 60); do echo "print($i)"; done; echo 'PY'; } >program.sh
$ { printf 'cat <<<"'; body 60; echo '"'; } >string.sh
$ bashq check --rule heredoc-length program.sh string.sh
✓ No issues (2 files, 0 functions)
```

## Resources

- [Bash manual: Here Documents](https://www.gnu.org/software/bash/manual/bash.html#Here-Documents)
