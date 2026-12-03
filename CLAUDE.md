# bashq: rules for agents

How to build and test: [CONTRIBUTING.md](CONTRIBUTING.md).

## bashq and bashx

bashq stands alone: it knows nothing of the projects that use it. Its one
sibling is [XavierChevalier/bashx](https://github.com/XavierChevalier/bashx),
the test framework of the same kind of bash: bashq reads test files written
with its API.

Whatever you are asked to change here, think about bashx too and say in your
answer whether a bashx pull request follows:

1. **bashq**: the pull request with the change. When it breaks something
   (`feat!`, `BREAKING CHANGE:`: a renamed rule or option, a stricter
   default), its body says what users must change.
2. **bashx**, when the change judges its test files or its own bash: a rule
   that would flag `test_*` functions, `test::cases` tables or `mock`
   bodies. Run the new bashq on bashx's `lib/` and on a bashx test file;
   when the rule is right, a bashx pull request; when it is wrong, fix it
   here.
