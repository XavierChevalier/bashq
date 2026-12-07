[Documentation](../../docs/README.md) › [Rules](../README.md) › `npm-install-scripts`

# npm-install-scripts

| Reports | Default |
| --- | --- |
| npm install runs the install scripts of every dependency | on |

## Why is this an issue?

`npm install`, `npm ci` or `yarn` run the install scripts (`preinstall`,
`install`, `postinstall`) of every dependency and of their dependencies,
with the rights of the script. A compromised package anywhere in the tree
runs code on the machine, the CI runner included, with its secrets.

### Noncompliant code example

<!--
npm, yarn and pnpm read and write in the session's directory only, and
offline. The dependencies are local tarballs: app depends on a, whose
postinstall logs a line to scripts.log, and a on b, whose preinstall does.

```bash run requires=npm
unset npm_config_ignore_scripts NPM_CONFIG_IGNORE_SCRIPTS
export NPM_CONFIG_USERCONFIG="$PWD/.npmrc" npm_config_userconfig="$PWD/.npmrc" \
  npm_config_cache="$PWD/npm-cache" npm_config_offline=true npm_config_audit=false \
  npm_config_fund=false npm_config_update_notifier=false YARN_CACHE_FOLDER="$PWD/yarn-cache" \
  XDG_CONFIG_HOME="$PWD/.config" XDG_CACHE_HOME="$PWD/.cache" XDG_DATA_HOME="$PWD/.local/share" \
  XDG_STATE_HOME="$PWD/.local/state" DOC_LOG="$PWD/scripts.log"
mkdir -p packages/a packages/b app
cat >packages/b/package.json <<'JSON'
{"name": "b", "version": "1.0.0",
 "scripts": {"preinstall": "echo \"b preinstall, run by uid $(id -u)\" >>\"$DOC_LOG\""}}
JSON
cat >packages/a/package.json <<JSON
{"name": "a", "version": "1.0.0",
 "dependencies": {"b": "file:$PWD/packages/b/b-1.0.0.tgz"},
 "scripts": {"postinstall": "echo \"a postinstall, run by uid \$(id -u)\" >>\"\$DOC_LOG\""}}
JSON
(cd packages/b && npm pack --silent >/dev/null)
(cd packages/a && npm pack --silent >/dev/null)
printf '{"name": "app", "version": "1.0.0", "dependencies": {"a": "file:%s/packages/a/a-1.0.0.tgz"}}\n' \
  "$PWD" >app/package.json
# fresh: an app with no node_modules, and an empty log.
fresh() { rm -rf app/node_modules; : >scripts.log; }
fresh
```
-->

The app depends on `a`, whose `postinstall` writes a line to
`scripts.log`, and `a` on `b`, whose `preinstall` does:

```bash file=ci.sh
#!/usr/bin/env bash
set -euo pipefail
# Installs the dependencies of the app given as $1.

main() {
  cd "$1"
  echo "installing"
  # The versions come from package.json.
  npm install
}
main "$@"
```

```console requires=npm
$ bashq check --rule npm-install-scripts ci.sh
ci.sh:9:3 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]

✗ 1 issue: npm-install-scripts 1 (1 file, 1 function)
$ bash ci.sh app >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
$ sort scripts.log
a postinstall, run by uid …
b preinstall, run by uid …
$ grep -c "uid $(id -u)\$" scripts.log
2
```

Both scripts ran, `b`'s too, a dependency of a dependency, and with the
user id of the script. `npm ci` runs them too:

```console requires=npm
$ fresh
$ (cd app && npm ci >/dev/null 2>&1); sort scripts.log
a postinstall, run by uid …
b preinstall, run by uid …
```

And yarn 1:

```console requires=npm,yarn
$ fresh
$ (cd app && yarn --offline --no-lockfile >/dev/null 2>&1); sort scripts.log
a postinstall, run by uid …
b preinstall, run by uid …
```

## How to fix it

`npm ci --ignore-scripts`, then run the scripts you need by name
(`npm rebuild esbuild`), or set `ignore-scripts=true` in `.npmrc`.

### Compliant solution

```bash file=ci.sh
#!/usr/bin/env bash
set -euo pipefail
# Installs the dependencies of the app given as $1.

main() {
  cd "$1"
  echo "installing"
  # The versions come from package.json.
  npm install --ignore-scripts
  npm rebuild a
}
main "$@"
```

Both packages are installed, and only the script of `a`, named, runs:

```console requires=npm
$ bashq check --rule npm-install-scripts ci.sh
✓ No issues (1 file, 1 function)
$ fresh
$ bash ci.sh app >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
$ ls app/node_modules
a
b
$ cat scripts.log
a postinstall, run by uid …
```

## What bashq reports

`npm install` (`npm i`, `npm add`), `npm ci`, and `yarn` bare, `install` or
`add`:

```bash file=install.sh
npm ci
npm i -g serve
yarn
yarn install
yarn add left-pad
```

```console
$ bashq check --rule npm-install-scripts install.sh
install.sh:1:1 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]
install.sh:2:1 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]
install.sh:3:1 warning yarn install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]
install.sh:4:1 warning yarn install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]
install.sh:5:1 warning yarn install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]

✗ 5 issues: npm-install-scripts 5 (1 file, 0 functions)
```

## What is not reported

- installs with `--ignore-scripts`, and other subcommands (`npm run`,
  `npm test`);
- `pnpm`, which since version 10 runs only the scripts of the dependencies
  listed in `onlyBuiltDependencies`;
- a file that turns the scripts off for good, with
  `npm_config_ignore_scripts=true` (exported or not) or
  `npm config set ignore-scripts true`.

```bash file=install.sh
npm ci --ignore-scripts
npm run build
npm test
pnpm install
pnpm exec tsc
```

```console
$ bashq check --rule npm-install-scripts install.sh
✓ No issues (1 file, 0 functions)
```

pnpm 10 installs both packages and runs neither script (an older pnpm
runs them):

```console requires=npm,pnpm
$ fresh
$ (cd app && pnpm install --offline --store-dir "$PWD/../pnpm-store" >/dev/null 2>&1); ls app/node_modules
a
$ ls app/node_modules/.pnpm | grep -c '^[ab]@'
2
$ wc -l <scripts.log
0
```

The variable turns the scripts off for the commands that follow, whatever
they install:

```bash file=ci-env.sh
#!/usr/bin/env bash
set -euo pipefail
export npm_config_ignore_scripts=true
cd "$1"
npm install
```

```console requires=npm
$ bashq check --rule npm-install-scripts ci-env.sh
✓ No issues (1 file, 0 functions)
$ fresh
$ bash ci-env.sh app >/dev/null 2>&1; ls app/node_modules; wc -l <scripts.log
a
b
0
```

`npm config set` writes the setting to the user's `.npmrc`, for every
later install:

```bash file=ci-config.sh
#!/usr/bin/env bash
set -euo pipefail
npm config set ignore-scripts true
cd "$1"
npm install
```

```console requires=npm
$ bashq check --rule npm-install-scripts ci-config.sh
✓ No issues (1 file, 0 functions)
$ fresh
$ bash ci-config.sh app >/dev/null 2>&1; ls app/node_modules; wc -l <scripts.log
a
b
0
$ cat .npmrc
ignore-scripts=true
```

## Resources

- [npm: `scripts`, life cycle scripts](https://docs.npmjs.com/cli/using-npm/scripts)
- [npm: `ignore-scripts`](https://docs.npmjs.com/cli/using-npm/config#ignore-scripts)
- [pnpm: `onlyBuiltDependencies`](https://pnpm.io/package_json#pnpmonlybuiltdependencies)
