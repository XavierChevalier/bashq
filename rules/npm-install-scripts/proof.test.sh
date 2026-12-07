#!/usr/bin/env bash
# Proof of npm-install-scripts: npm install, npm ci and yarn run the
# install scripts of every dependency and of their dependencies, as the
# user who runs them; --ignore-scripts, npm_config_ignore_scripts=true and
# npm config set ignore-scripts true run none, and npm rebuild runs the
# ones of a package by name. pnpm 10 runs none unless allowed.
#
# The dependencies are local tarballs, installed offline: app depends on
# a, whose postinstall logs a line, and a on b, whose preinstall does. npm
# and yarn keep their configuration and caches in the case's directory.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_all() {
  command -v npm >/dev/null || return 0
  PACKAGES="$(test::suite_tmp_dir)"
  export npm_config_cache="${PACKAGES}/cache"
  mkdir -p "${PACKAGES}/a" "${PACKAGES}/b"
  cat >"${PACKAGES}/b/package.json" <<'JSON'
{"name": "b", "version": "1.0.0",
 "scripts": {"preinstall": "echo \"b preinstall as $(id -u)\" >>\"$PROOF_LOG\""}}
JSON
  cat >"${PACKAGES}/a/package.json" <<JSON
{"name": "a", "version": "1.0.0",
 "dependencies": {"b": "file:${PACKAGES}/b/b-1.0.0.tgz"},
 "scripts": {"postinstall": "echo \"a postinstall as \$(id -u)\" >>\"\$PROOF_LOG\""}}
JSON
  (cd "${PACKAGES}/b" && npm pack --silent >/dev/null)
  (cd "${PACKAGES}/a" && npm pack --silent >/dev/null)
}

before_each() {
  BAD="$(proof::write ci.sh <<'SH'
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
SH
)"
  FIXED="$(proof::write fixed/ci.sh <<'SH'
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
SH
)"
  WORK="$(test::tmp_dir)"
  APP="${WORK}/app"
  mkdir -p "${APP}" "${WORK}/home"
  printf '{"name": "app", "version": "1.0.0", "dependencies": {"a": "file:%s/a/a-1.0.0.tgz"}}\n' \
    "${PACKAGES:-}" >"${APP}/package.json"
  export PROOF_LOG="${WORK}/scripts.log"
  : >"${PROOF_LOG}"
  # npm, yarn and pnpm read and write in the case's directory only.
  unset npm_config_userconfig npm_config_ignore_scripts NPM_CONFIG_IGNORE_SCRIPTS
  export HOME="${WORK}/home" NPM_CONFIG_USERCONFIG="${WORK}/home/.npmrc" \
    XDG_CONFIG_HOME="${WORK}/home/.config" XDG_CACHE_HOME="${WORK}/home/.cache" \
    XDG_DATA_HOME="${WORK}/home/.local/share" XDG_STATE_HOME="${WORK}/home/.local/state" \
    npm_config_cache="${WORK}/npm-cache" npm_config_offline=true npm_config_audit=false \
    npm_config_fund=false npm_config_update_notifier=false YARN_CACHE_FOLDER="${WORK}/yarn-cache"
}

test_bashq_reports_the_install() {
  proof::reports npm-install-scripts "${BAD}"
  assert "${STDOUT}" contains "ci.sh:9:3 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself"
  proof::silent npm-install-scripts "${FIXED}"
  local code file
  for code in 'npm ci' 'npm i -g serve' 'yarn' 'yarn install' 'yarn add left-pad'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::reports npm-install-scripts "${file}"
  done
  for code in 'npm ci --ignore-scripts' 'npm run build' 'npm test' $'npm_config_ignore_scripts=true\nnpm ci' \
    $'export npm_config_ignore_scripts=true\nnpm ci' $'npm config set ignore-scripts true\nnpm install' \
    'pnpm install' 'pnpm exec tsc'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::silent npm-install-scripts "${file}"
  done
}

test_bashq_names_npm_or_yarn_in_what_it_reports() {
  local file
  file="$(proof::write install.sh <<'SH'
npm ci
npm i -g serve
yarn
yarn install
yarn add left-pad
SH
)"
  proof::reports npm-install-scripts "${file}"
  assert "${STDOUT}" contains "install.sh:1:1 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself"
  assert "${STDOUT}" contains "install.sh:2:1 warning npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself"
  assert "${STDOUT}" contains "install.sh:3:1 warning yarn install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself"
  assert "${STDOUT}" contains "install.sh:4:1 warning yarn install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself"
  assert "${STDOUT}" contains "install.sh:5:1 warning yarn install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself"
}

test_npm_install_runs_the_scripts_of_every_dependency_and_of_theirs() {
  proof::requires npm
  capture bash "${BAD}" "${APP}"
  assert "${STATUS}" == 0
  assert "${PROOF_LOG}" has "a postinstall"
  assert "${PROOF_LOG}" has "b preinstall"
}

test_the_scripts_run_with_the_rights_of_the_script() {
  proof::requires npm
  capture bash "${BAD}" "${APP}"
  assert "${PROOF_LOG}" has "a postinstall as $(id -u)"
  assert "${PROOF_LOG}" has "b preinstall as $(id -u)"
}

test_npm_ci_runs_them_too() {
  proof::requires npm
  (cd "${APP}" && npm install --ignore-scripts >/dev/null)
  rm -rf "${APP}/node_modules"
  assert "${PROOF_LOG}" !has "install"
  capture bash -c 'cd "$1" && npm ci' _ "${APP}"
  assert "${STATUS}" == 0
  assert "${PROOF_LOG}" has "a postinstall"
  assert "${PROOF_LOG}" has "b preinstall"
}

test_yarn_runs_them_too() {
  proof::requires yarn
  [[ "$(yarn --version)" == 1.* ]] || test::skip "yarn 1 not installed"
  capture bash -c 'cd "$1" && yarn --offline --no-lockfile' _ "${APP}"
  assert "${STATUS}" == 0
  assert "${PROOF_LOG}" has "a postinstall"
  assert "${PROOF_LOG}" has "b preinstall"
}

test_ignore_scripts_runs_none_and_rebuild_runs_the_one_named() {
  proof::requires npm
  capture bash "${FIXED}" "${APP}"
  assert "${STATUS}" == 0
  assert "${APP}/node_modules/b/package.json" is_file
  assert "${PROOF_LOG}" has "a postinstall"
  assert "${PROOF_LOG}" !has "b preinstall"
}

test_npm_config_ignore_scripts_runs_none() {
  proof::requires npm
  capture env npm_config_ignore_scripts=true bash "${BAD}" "${APP}"
  assert "${STATUS}" == 0
  assert "${APP}/node_modules/a/package.json" is_file
  assert "${PROOF_LOG}" !has "install"
}

test_the_variable_exported_by_the_script_runs_none_of_what_follows() {
  local script
  script="$(proof::write ci-env.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
export npm_config_ignore_scripts=true
cd "$1"
npm install
SH
)"
  proof::silent npm-install-scripts "${script}"
  proof::requires npm
  capture bash "${script}" "${APP}"
  assert "${STATUS}" == 0
  assert "${APP}/node_modules/a/package.json" is_file
  assert "${APP}/node_modules/b/package.json" is_file
  assert "${PROOF_LOG}" !has "install"
}

test_npm_config_set_ignore_scripts_runs_none_from_then_on() {
  proof::requires npm
  npm config set ignore-scripts true
  assert "${NPM_CONFIG_USERCONFIG}" has "ignore-scripts=true"
  capture bash "${BAD}" "${APP}"
  assert "${STATUS}" == 0
  assert "${APP}/node_modules/a/package.json" is_file
  assert "${PROOF_LOG}" !has "install"
}

test_pnpm_10_runs_no_script_of_a_dependency_unless_allowed() {
  proof::requires pnpm
  local version
  version="$(pnpm --version)"
  ((${version%%.*} >= 10)) || test::skip "pnpm ${version}: older than 10"
  capture bash -c 'cd "$1" && pnpm install --offline --store-dir "$2"' _ "${APP}" "${WORK}/pnpm-store"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "Ignored build scripts"
  assert "${APP}/node_modules/a/package.json" is_file
  assert "${PROOF_LOG}" !has "install"
}
