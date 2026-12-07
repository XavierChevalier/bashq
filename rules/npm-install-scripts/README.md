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

The app depends on `a`, whose `postinstall` writes a line to a log, and
`a` on `b`, whose `preinstall` does:

```bash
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

Both scripts run, `b`'s too, a dependency of a dependency, and with the
user id of the script. `npm ci` runs them too, and so does yarn 1.

## How to fix it

`npm ci --ignore-scripts`, then run the scripts you need by name
(`npm rebuild esbuild`), or set `ignore-scripts=true` in `.npmrc`.

### Compliant solution

```bash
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

Both packages are installed, and only the script of `a`, named, runs.

## What bashq reports

`npm install` (`npm i`, `npm add`), `npm ci`, and `yarn` bare, `install` or
`add`:

```bash
npm ci
npm i -g serve
yarn
yarn install
yarn add left-pad
```

```text
install.sh:1:1 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]
install.sh:3:1 warning yarn install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]
```

## What is not reported

- installs with `--ignore-scripts`, and other subcommands (`npm run`,
  `npm test`);
- `pnpm`, which since version 10 runs only the scripts of the dependencies
  listed in `onlyBuiltDependencies`;
- a file that turns the scripts off for good, with
  `npm_config_ignore_scripts=true` (exported or not) or
  `npm config set ignore-scripts true`.

```bash
npm ci --ignore-scripts
npm run build
npm test
pnpm install
pnpm exec tsc
```

pnpm 10 installs both packages and runs neither script (an older pnpm
runs them).

The variable turns the scripts off for the commands that follow, whatever
they install:

```bash
#!/usr/bin/env bash
set -euo pipefail
export npm_config_ignore_scripts=true
cd "$1"
npm install
```

`npm config set ignore-scripts true` writes `ignore-scripts=true` to the
user's `.npmrc`, for every later install:

```bash
#!/usr/bin/env bash
set -euo pipefail
npm config set ignore-scripts true
cd "$1"
npm install
```

## Resources

- [npm: `scripts`, life cycle scripts](https://docs.npmjs.com/cli/using-npm/scripts)
- [npm: `ignore-scripts`](https://docs.npmjs.com/cli/using-npm/config#ignore-scripts)
- [pnpm: `onlyBuiltDependencies`](https://pnpm.io/package_json#pnpmonlybuiltdependencies)
