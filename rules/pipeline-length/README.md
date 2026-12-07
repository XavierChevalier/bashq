[Documentation](../../docs/README.md) › [Rules](../README.md) › `pipeline-length`

# pipeline-length

| Reports | Default |
| --- | --- |
| a pipeline has too many stages | on, max 5 |

## Why is this an issue?

A long pipeline is hard to debug: no step has a name, and an error in the
middle is lost. The status of a pipeline is the status of its last stage,
so when a stage in the middle fails, the script goes on with what the
stages after it made of an empty input, and reports success. Only
`pipefail` keeps the failure. The length itself is a convention (at most 5
stages by default); the lost error is a behaviour.

### Noncompliant code example

<!--
```bash run
printf '%s\n' "see https://example.org/a" "and https://EXAMPLE.org/b" "and https://test.net/c" >links.log
printf '%s\n' "no link here" >plain.log
```
-->

`links.log` holds three links, `plain.log` none. (`uniq -c` pads its
counts: `…` stands for the spaces.)

```bash file=report.sh
#!/usr/bin/env bash
# Prints the hosts the log links to, most linked first.
cat "$1" | grep -o 'https://[^/" ]*' | cut -d/ -f3 | tr 'A-Z' 'a-z' | sort | uniq -c | sort -rn
```

```console
$ bashq check --rule pipeline-length report.sh
report.sh:3:1 warning pipeline has 7 stages: name the steps with functions, or do the work in one awk (max 5) [pipeline-length]

✗ 1 issue: pipeline-length 1 (1 file, 0 functions)
$ bash report.sh links.log
…2 example.org
…1 test.net
```

On `plain.log`, `grep` finds no link and fails, stage 2 of 7. The script
prints nothing and reports success; only `pipefail` keeps the failure:

```console
$ bash report.sh plain.log; echo "exit status: $?"
exit status: 0
$ bash -o pipefail report.sh plain.log; echo "exit status: $?"
exit status: 1
```

## How to fix it

Give the steps names, each a function (`extract_hosts | count_by_host |
most_first`), or do the filtering, counting and sorting in one `awk`. A
named step can be run and tested on its own, and a short pipeline shows
where its input comes from.

### Compliant solution

```bash file=report.sh
#!/usr/bin/env bash
# Prints the hosts the log links to, most linked first.
extract_hosts() {
  grep -o 'https://[^/" ]*' "$1" | cut -d/ -f3
}
count_by_host() {
  tr 'A-Z' 'a-z' | sort | uniq -c
}
most_first() {
  sort -rn
}
extract_hosts "$1" | count_by_host | most_first
```

The named steps print what the pipeline printed:

```console
$ bashq check --rule pipeline-length report.sh
✓ No issues (1 file, 3 functions)
$ bash report.sh links.log
…2 example.org
…1 test.net
```

## What bashq reports

A pipeline with more stages than the max (default 5). `|&` counts like
`|`:

```bash file=both.sh
#!/usr/bin/env bash
make 2>&1 |& grep -v '^make' |& sed 's/^/  /' | tee build.log | grep -c error | cat
```

```console
$ bashq check --rule pipeline-length both.sh
both.sh:2:1 warning pipeline has 6 stages: name the steps with functions, or do the work in one awk (max 5) [pipeline-length]

✗ 1 issue: pipeline-length 1 (1 file, 0 functions)
```

## What is not reported

A pipeline in a `$( … )` is measured on its own: its stages do not add to
those of the pipeline around it. Here, 4 and 4 stages:

```bash file=subst.sh
#!/usr/bin/env bash
echo "$(ls | sort | uniq | head -n 3)" | tr a-z A-Z | sed 's/^/- /' | cat
```

```console
$ bashq check --rule pipeline-length subst.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: Pipelines](https://www.gnu.org/software/bash/manual/bash.html#Pipelines):
  the status of a pipeline is that of its last command, unless `pipefail`
  is on; `|&` is short for `2>&1 |`.
