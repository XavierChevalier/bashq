# bashq: rules for agents

How to build and test: [CONTRIBUTING.md](CONTRIBUTING.md).

## A change is done when jeeves.tech runs it

bashq has one known user besides itself:
[XavierChevalier/jeeves.tech](https://github.com/XavierChevalier/jeeves.tech)
gates its bash with it (`just lint-bash`, `.bashq.yaml`,
`.bashq-baseline.tsv`; CI and the claude-code and gitea-runner images, all
pinned to one `BASHQ_VERSION` + `BASHQ_SHA256`). Its sibling
[XavierChevalier/bashx](https://github.com/XavierChevalier/bashx) is the test
framework of the same repositories: bashq reads test files written with its
API.

Whatever you are asked to change here, also think about the two other
repositories and say in your answer which pull requests follow:

1. **bashq**: the pull request with the change. When it breaks something
   (`feat!`, `BREAKING CHANGE:`: a renamed rule or option, a stricter
   default), its body says what jeeves.tech must change.
2. **bashx**, when the change judges its test files or its own bash: a rule
   that would flag `test_*` functions, `test::cases` tables or `mock`
   bodies. Run the new bashq on bashx's `lib/` and on a bashx test file;
   when the rule is right, a bashx pull request; when it is wrong, fix it
   here.
3. **jeeves.tech**, once the release exists (merging the bashq pull request
   updates the release-please pull request `chore: release X.Y.Z`; merging
   that one publishes vX.Y.Z and its binaries): a pull request from
   `origin/main` that runs `just bump-tool bashq X.Y.Z` (version and SHA256
   in every pin) and adapts jeeves.tech in the same pull request: renamed
   rules or options in `.bashq.yaml`, new findings fixed (or, only with the
   reason in the pull request body, added to `.bashq-baseline.tsv`).
   `just lint-bash` and `just test` pass.

Until the release is published, open no jeeves.tech pull request (the SHA256
does not exist yet): say it is the next step, with the version it will be.
For a breaking change, run the new bashq on jeeves.tech while the bashq pull
request is open and write the adaptation then, so the bump only has to add
the pin.
