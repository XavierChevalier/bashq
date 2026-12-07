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

```bash
#!/usr/bin/env bash
# Prints the hosts the log links to, most linked first.
cat "$1" | grep -o 'https://[^/" ]*' | cut -d/ -f3 | tr 'A-Z' 'a-z' | sort | uniq -c | sort -rn
```

On a log with two links to `example.org` and one to `test.net`, it prints
`2 example.org` then `1 test.net`. On a log with no link, `grep` finds
nothing and fails, stage 2 of 7: the script prints nothing and exits with
status 0. Run with `bash -o pipefail`, it exits with status 1. bashq
reports the pipeline:

```text
report.sh:3:1 warning pipeline has 7 stages: name the steps with functions, or do the work in one awk (max 5) [pipeline-length]
```

## How to fix it

Give the steps names, each a function (`extract_hosts | count_by_host |
most_first`), or do the filtering, counting and sorting in one `awk`. A
named step can be run and tested on its own, and a short pipeline shows
where its input comes from.

### Compliant solution

```bash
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

The named steps print what the pipeline printed.

## What bashq reports

A pipeline with more stages than the max (default 5). `|&` counts like
`|`:

```bash
#!/usr/bin/env bash
make 2>&1 |& grep -v '^make' |& sed 's/^/  /' | tee build.log | grep -c error | cat
```

```text
both.sh:2:1 warning pipeline has 6 stages: name the steps with functions, or do the work in one awk (max 5) [pipeline-length]
```

## What is not reported

A pipeline in a `$( … )` is measured on its own: its stages do not add to
those of the pipeline around it. Here, 4 and 4 stages:

```bash
#!/usr/bin/env bash
echo "$(ls | sort | uniq | head -n 3)" | tr a-z A-Z | sed 's/^/- /' | cat
```

## Resources

- [Bash manual: Pipelines](https://www.gnu.org/software/bash/manual/bash.html#Pipelines):
  the status of a pipeline is that of its last command, unless `pipefail`
  is on; `|&` is short for `2>&1 |`.
