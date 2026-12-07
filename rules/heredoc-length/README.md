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

`render.sh` renders a page of 80 lines of HTML, which use `${name}`, from a
heredoc:

```bash
#!/usr/bin/env bash
name=$1
page=$(cat <<EOF
<p>line 1 for ${name}</p>
<p>line 2 for ${name}</p>
...
<p>line 80 for ${name}</p>
EOF
)
printf "%s\n" "${page}"
```

```text
render.sh:3:12 warning heredoc is 80 lines long: move it to a template file (max 50) [heredoc-length]
```

## How to fix it

Move the text to a template file next to the script, and fill it with
`envsubst` or `sed`.

### Compliant solution

The 80 lines move, as they were, to `page.html.tmpl`, next to the script,
and `sed` puts the name in. bashq reports nothing, and `bash render.sh
world` prints what the heredoc printed, `<p>line 1 for world</p>` to
`<p>line 80 for world</p>`.

```bash
#!/usr/bin/env bash
name=$1
sed "s/\${name}/${name}/g" "$(dirname "${BASH_SOURCE[0]}")/page.html.tmpl"
```

## What bashq reports

A heredoc whose body is longer than the max: 50 lines pass, 51 are
reported, with `<<` or `<<-`. The finding is on the `<<`: here, a `<<-`
heredoc of 51 lines, its delimiter indented by a tab.

```text
over.sh:1:5 warning heredoc is 51 lines long: move it to a template file (max 50) [heredoc-length]
```

## What is not reported

- a heredoc an interpreter reads as its program, such as `python3 <<'PY'`:
  it is [`embedded-program-length`](../embedded-program-length/README.md)'s, not this
  rule's;
- a here-string (`<<<`), which is not a heredoc.

Neither of these is reported by this rule, though each holds 60 lines:

```bash
python3 <<'PY'
print(1)
# ... print(2) to print(60)
PY
cat <<<"<p>line 1 for ${name}</p>
...
<p>line 60 for ${name}</p>"
```

## Resources

- [Bash manual: Here Documents](https://www.gnu.org/software/bash/manual/bash.html#Here-Documents)
