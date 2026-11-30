# Example: deploy and rollback

Two scripts that deploy a release of an app to a list of hosts and roll one
host back. They are written the way real scripts grow: a retry loop nested
inside the main loop, and a function copied from one script to the other.
Everything else passes every rule.

```console
$ bashq check examples/deploy
examples/deploy/deploy.sh:15 warning deploy::main has a cognitive complexity of 19 (max 15) [cognitive-complexity]
examples/deploy/rollback.sh:9 warning 25 lines duplicate examples/deploy/deploy.sh:52-76 [duplication]
examples/deploy/rollback.sh:9:1 warning rollback::switch has the same body as deploy::switch at examples/deploy/deploy.sh:52: keep one, in a library both source [identical-functions]

✗ 3 issues: cognitive-complexity 1, duplication 1, identical-functions 1 (2 files, 6 functions)
```

[Getting started](../../docs/getting-started.md) walks through both issues
and their fixes. The scripts are left as they are on purpose: the CLI tests
(`cmd/bashq/main_test.go`) check bashq's output on them.
