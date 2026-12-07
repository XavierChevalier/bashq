[Documentation](../README.md) › [Rules](README.md) › `npm-install-scripts`

# npm-install-scripts

| Reports | Default |
| --- | --- |
| npm install runs the install scripts of every dependency | on |

`npm install`, `npm ci` or `yarn` (bare, `install` or `add`) run the
install scripts (`preinstall`, `postinstall`…) of every dependency and of
their dependencies, with the rights of the script. A compromised
package anywhere in the tree runs code on the machine, the CI runner
included.

```text
ci.sh:9:3 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself [npm-install-scripts]
```

Not reported: installs with `--ignore-scripts`, other subcommands (`npm run`,
`npm test`), a file that turns the scripts off for good, with
`npm_config_ignore_scripts=true` (exported or not) or
`npm config set ignore-scripts true`, and `pnpm`, which since version 10
runs only the scripts of the dependencies listed in `onlyBuiltDependencies`.

**Fix it.** `npm ci --ignore-scripts`, then run the scripts you need by
name (`npm rebuild esbuild`), or set `ignore-scripts=true` in `.npmrc`.
