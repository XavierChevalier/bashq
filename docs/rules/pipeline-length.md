[Documentation](../README.md) › [Rules](README.md) › `pipeline-length`

# pipeline-length

| Reports | Default |
| --- | --- |
| a pipeline has too many stages | on, max 5 |

A pipeline has more stages than the max (default 5). `|&` counts like `|`.
A pipeline in a `$( … )` is measured on its own.

```text
report.sh:14:3 warning pipeline has 7 stages: name the steps with functions, or do the work in one awk (max 5) [pipeline-length]
```

Long pipelines are hard to debug: an error in the middle is lost (unless
`pipefail` is set), and no step has a name.

**Fix it.** Give the steps names (`extract_urls | count_by_host | top 10`,
each a function), or do the filtering, counting and sorting in one `awk`.
