[Documentation](README.md) › Disable comments

# Disable comments

A finding you accept on purpose is turned off where it is, with the reason
next to it, the way `eslint-disable` and `oxlint-disable` comments work:

```bash
# bashq-disable-next-line error-to-stdout -- verify prints the check's detail on stdout
echo "no backup since ${age_h} h"
```

The reader sees why at the line itself, the reviewer sees it in the diff,
and the reason goes away with the code. A [baseline](baseline.md) is still
there to adopt bashq on a large codebase in one step; comments are for the
findings that stay because they are right.

## The four comments

| Comment | Turns the rules off on |
| --- | --- |
| `# bashq-disable-next-line <rules> -- <reason>` | the next line |
| `cmd # bashq-disable-line <rules> -- <reason>` | its own line |
| `# bashq-disable <rules> -- <reason>` | every line until `# bashq-enable <rules>`, or the end of the file |
| `# bashq-enable [<rules>]` | ends the blocks of those rules (all open blocks without rules) |

- **Rules** are rule names (`bashq rules` lists them) or ShellCheck codes
  (`SC2086`), separated by commas or spaces. A comment always names its
  rules: there is no "turn everything off". `disable-directive`,
  `parse-error` and `baseline-stale` cannot be turned off.
- **The reason** comes after ` -- `. It is required: a comment without one
  turns nothing off and is itself a finding.
- **A whole file**: a `bashq-disable` in the header of the file (only
  comments and blank lines before it) covers the whole file, the findings
  about the file itself included (`file-comment`, `strict-mode`,
  `functions-per-file`…).
- **A function**: findings about a function (`function-length`,
  `cognitive-complexity`…) are on the line of its name; put
  `bashq-disable-next-line` right above it. The function's own comment can
  stay above the directive: `bashq-` and `shellcheck` directives are not
  prose, so `function-comment` still finds it.
- **Embedded shell** (workflows, Dockerfiles, Makefiles): the comments work
  in the host file too, on the host's lines, wherever its syntax allows a
  `#` comment.

```bash
#!/usr/bin/env bash
# Test data of the DR exercise: IPs and paths stay inline in each case.
# bashq-disable hardcoded-ip, duplicated-string -- test data, kept inline (AGENTS.md)

# Prints the plan: one section per stack.
# bashq-disable-next-line function-length -- one table per stack, splitting it hides the order
dr::print_plan() {
  …
}
```

## The comments are checked

Rule [`disable-directive`](../rules/disable-directive/README.md) always runs, like
[`baseline-stale`](../rules/baseline-stale/README.md):

```text
deploy.sh:12 error bashq-disable-next-line has no reason: say why after " -- ", e.g. # bashq-disable-next-line magic-number -- <why> [disable-directive]
deploy.sh:30 error bashq-disable-next-line turns off "magic-numbers", which is not a rule (bashq rules lists them) [disable-directive]
deploy.sh:41 error bashq-disable-next-line turns off magic-number, but nothing here breaks it: remove it [disable-directive]
```

The last one keeps the comments honest as the baseline's ratchet does:
once the code no longer breaks the rule, the comment must go. A rule that
did not run (turned off, excluded on that path, ShellCheck missing, or left
out by `--rule`) does not make its comments unused. `--no-ratchet` skips
this check for one run.

`bashq check` counts what the comments turned off in its summary
(`; 12 disabled`), and `--format json` has it as `disabled`. `bashq
baseline` never records a finding a comment turns off, nor a bad comment.

## From a baseline to comments

1. `bashq check --no-baseline` lists every finding the baseline tolerates.
2. Fix what can be fixed. For each finding that stays, write the comment
   with its reason.
3. Run `bashq baseline` until it writes an empty file, then remove the
   `baseline:` key and the file.
