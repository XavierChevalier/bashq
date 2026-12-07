# Proofs

Each rule of bashq says that some bash code goes wrong: `echo "failed" >&2;
exit` exits with 0, `(( $1 > 0 ))` runs a command hidden in `$1`. A proof
shows it, with bash. For a rule, `<rule>.test.sh` is a
[bashx](https://github.com/XavierChevalier/bashx) test file that:

1. writes the code the rule reports, and its fix (the rule's **Fix it** in
   [docs/rules/](../docs/rules/README.md)), and checks that bashq reports the
   first and not the second;
2. runs them, and checks each thing the rule's section says about bash, a
   command or the system: a status, an output, a file created, a command
   run or not.

A rule that measures or enforces a convention (a length, a name, a layout)
makes no claim about what bash does: its proof checks the count or the
example its section gives.

The proofs run offline, without root. A case that needs a command that is
not installed (docker, shellcheck…) is skipped, and says so.

## Run them

```bash
go install github.com/XavierChevalier/bashx/cmd/bashx@v0.7.0
go build -o bashq ./cmd/bashq
BASHQ="$PWD/bashq" bashx test proofs
```

`BASHQ` is the bashq to check (default: `bashq` on the `PATH`). CI runs
them in the `proofs` job.

## Write one

A new rule is proved in its page instead
([A rule's page](../docs/rules/README.md#a-rules-page)). In a proof, the
helpers are in [lib.sh](lib.sh): `proof::write` writes a file in the case's
temporary directory, `proof::reports` and `proof::silent` run bashq with
only the rule on, `proof::requires` skips a case without a command. Name
each case after the claim it checks:
`test_the_bare_exit_reports_success_after_the_failure`.
