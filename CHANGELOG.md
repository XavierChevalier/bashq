# Changelog

## [0.6.0](https://github.com/XavierChevalier/bashq/compare/v0.5.0...v0.6.0) (2026-12-22)


### Features

* bashq fix edits the scripts for the issues that take no decision ([#24](https://github.com/XavierChevalier/bashq/issues/24)) ([8ee4af5](https://github.com/XavierChevalier/bashq/commit/8ee4af51dfed862b1efebcebc44a50fc38761946))

## [0.5.0](https://github.com/XavierChevalier/bashq/compare/v0.4.0...v0.5.0) (2026-12-22)


### Features

* a GitHub action installs bashq and runs the check ([#25](https://github.com/XavierChevalier/bashq/issues/25)) ([e42f4ae](https://github.com/XavierChevalier/bashq/commit/e42f4ae8ff90faaabb421eead31baff20a00ea75))


### Bug Fixes

* an option's value, a local set by a nested function and a result are not findings ([#23](https://github.com/XavierChevalier/bashq/issues/23)) ([98e47d8](https://github.com/XavierChevalier/bashq/commit/98e47d8169214de6baa675aeb9f0d32fff91b4f4))


### Performance

* ShellCheck only reads the scripts that changed ([#22](https://github.com/XavierChevalier/bashq/issues/22)) ([8a1b0cd](https://github.com/XavierChevalier/bashq/commit/8a1b0cdfe2ff32a4caa5fb226e4ad907c23ee077))

## [0.4.0](https://github.com/XavierChevalier/bashq/compare/v0.3.1...v0.4.0) (2026-12-22)


### ⚠ BREAKING CHANGES

* a finding that came from a source ShellCheck did not follow (SC2154, SC2034) goes away; the ratchet then asks to remove its baseline row or its disable comment.

### Bug Fixes

* ShellCheck findings no longer depend on the number of CPUs ([#20](https://github.com/XavierChevalier/bashq/issues/20)) ([757acae](https://github.com/XavierChevalier/bashq/commit/757acaeccaae5267e67cbec89201890d172997f3))

## [0.3.1](https://github.com/XavierChevalier/bashq/compare/v0.3.0...v0.3.1) (2026-12-14)


### Documentation

* compare each rule with SonarQube's shell rules ([#18](https://github.com/XavierChevalier/bashq/issues/18)) ([bddc922](https://github.com/XavierChevalier/bashq/commit/bddc922080faff1c08d8965c7163b1e60edbc38e))

## [0.3.0](https://github.com/XavierChevalier/bashq/compare/v0.2.1...v0.3.0) (2026-12-05)


### Features

* disable comments, with a required reason ([#15](https://github.com/XavierChevalier/bashq/issues/15)) ([09cf3d3](https://github.com/XavierChevalier/bashq/commit/09cf3d37424a19e04a30f00093f13c20eaa6dc44))

## [0.2.1](https://github.com/XavierChevalier/bashq/compare/v0.2.0...v0.2.1) (2026-12-03)


### Bug Fixes

* **ci:** merge a release pull request that release-please left unchanged ([#13](https://github.com/XavierChevalier/bashq/issues/13)) ([3331f9b](https://github.com/XavierChevalier/bashq/commit/3331f9baab369f0b5591fa0458ba69487aaae8e1))


### Documentation

* CLAUDE.md, a bashq change checks bashx too ([#9](https://github.com/XavierChevalier/bashq/issues/9)) ([792e9aa](https://github.com/XavierChevalier/bashq/commit/792e9aa6ea87807c48314c82cc5f747dabb7a210))

## [0.2.0](https://github.com/XavierChevalier/bashq/compare/v0.1.0...v0.2.0) (2026-11-30)


### Features

* 13 new rules, and complexity of the code outside functions ([f2b1fc3](https://github.com/XavierChevalier/bashq/commit/f2b1fc3b0b503149c7379a12ba3935b6b09eed72))
* 13 new rules, and complexity of the code outside functions ([9052978](https://github.com/XavierChevalier/bashq/commit/905297890c4eb4138fbe959ed5f0c2723add241c))
* 98 new rules and embedded shell analysis ([11549bf](https://github.com/XavierChevalier/bashq/commit/11549bfc838dd53b531fe776f1fb5c7e8f8b7f9f))
* analyse the shell code embedded in CI workflows, Dockerfiles and Makefiles ([29953f3](https://github.com/XavierChevalier/bashq/commit/29953f3a3b63661c35750175b852ca08293e37bd))
* complexity rules ([0692dd7](https://github.com/XavierChevalier/bashq/commit/0692dd7e4a4d1941dea4a4b92fe4557aa9dd3db4))
* conventions rules ([76d0b79](https://github.com/XavierChevalier/bashq/commit/76d0b79a956f6d4f6a2c57cd2a24c7e401d0cd7e))
* dead code rules ([dbdf5be](https://github.com/XavierChevalier/bashq/commit/dbdf5beada68351cb05412428986fd99c57be620))
* layout rules: formatting, indentation, trailing-whitespace, final-newline, then-do-same-line, one-statement-per-line, braced-variables, test-brackets ([4e190b8](https://github.com/XavierChevalier/bashq/commit/4e190b87433aaac1c2d14d84878758cb815ee417))
* line-length and unbounded-loop rules ([ae74daa](https://github.com/XavierChevalier/bashq/commit/ae74daaf2f90491a8a4bbe426fe1a72203b3ea42))
* line-length and unbounded-loop rules ([84134a8](https://github.com/XavierChevalier/bashq/commit/84134a8260819718f816a71e92c6d61f8343dc34))
* logic rules: identical branches and operands, constant and duplicate conditions, set -e traps, missing --, nullglob, IFS, curl --fail ([712c00b](https://github.com/XavierChevalier/bashq/commit/712c00b0a4f283202b4a2608373a9585705b582c))
* network, TLS, secret and crypto rules ([32a6cd6](https://github.com/XavierChevalier/bashq/commit/32a6cd6c5acf5357803c90f7d410fbbc501aafed))
* reliability rules ([0399251](https://github.com/XavierChevalier/bashq/commit/039925163be17033b95c6148767b960ad606dff7))
* security rules for the host, files, packages and containers ([04a5da2](https://github.com/XavierChevalier/bashq/commit/04a5da2b64f9dc7619bddb0cc4c3b13dea609efe))


### Bug Fixes

* braced-variables is off by default ([47cb53e](https://github.com/XavierChevalier/bashq/commit/47cb53e8f8bfa9460dabd55961946ec61f53e3f0))
* **examples:** the example passes every new rule but its three known issues ([9307313](https://github.com/XavierChevalier/bashq/commit/9307313e3c84187936d83344cc02b2b48b5024b7))
* identical-operands compared tests and arithmetic the printer cannot print ([88cadaa](https://github.com/XavierChevalier/bashq/commit/88cadaab4850b49e5a6e39b7eb35a802835a2401))
* identical-operands compared tests and arithmetic the printer cannot print ([a7a5381](https://github.com/XavierChevalier/bashq/commit/a7a53816342d46dba6afa764ce55c0b6524c3389))
* network-timeout reads the options kept in a variable or an array ([183c28f](https://github.com/XavierChevalier/bashq/commit/183c28f669418d7955556e9bafd295c86fd1b2d0))
* reject bad rule option values; scope shared tests to the rules they test ([b8623cf](https://github.com/XavierChevalier/bashq/commit/b8623cf5fd75429688d1af8066c4e85b8c61f3b2))
* remote-dynamic-code accepts values quoted with printf %q or @Q, its own fix ([a758542](https://github.com/XavierChevalier/bashq/commit/a758542d662cdbff618011fb8c5f317708493a3b))


### Documentation

* clearer summaries for hardcoded-uri and weak-hash ([59e2dc0](https://github.com/XavierChevalier/bashq/commit/59e2dc0155a6964b0ab4c7da6590b705ad953695))
* the example's new outputs, rule options, embedded shell ([b54c99c](https://github.com/XavierChevalier/bashq/commit/b54c99cbdab8b41429017fbe1fb675f044c84b9c))
* the sections of the new rules ([b3b44c0](https://github.com/XavierChevalier/bashq/commit/b3b44c0efe0707ec4db8c59200c27e69160b62c7))

## 0.1.0 (2026-11-26)


### Features

* bashq, code quality for bash ([802ec09](https://github.com/XavierChevalier/bashq/commit/802ec09bf8aa6f3725d25c18174bd299fc1aa657))
* exclude paths per rule ([70bed08](https://github.com/XavierChevalier/bashq/commit/70bed0866da0d2bc184f67055becac49580af625))
* exclude paths per rule ([4bf2e2f](https://github.com/XavierChevalier/bashq/commit/4bf2e2f63269d63d37c28c08c993fed3f4adbb09))

## Changelog
