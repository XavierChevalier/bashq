#!/usr/bin/env bash
# Proof of unpinned-dependency: apt-get install of a package without a
# version installs the newest the repository holds, so the same script
# installs other code once the repository publishes a release; pinned
# (curl=1.0), it installs the same version on every run.
#
# apt runs on a local file: repository, as the current user, with its
# configuration, state and cache in the case's directory (APT_CONFIG) and
# downloads only: nothing is installed. The repository is [trusted=yes]
# there, to keep the case on versions. The other package managers of the
# table are not run: bashq's report of them is checked.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build-image.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Builds the image.
apt-get update
apt-get install -y curl git
SH
)"
  FIXED="$(proof::write fixed/build-image.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Builds the image.
apt-get update
apt-get install -y curl=1.0 git=1.0
SH
)"
  WORK="$(test::tmp_dir)"
}

# _sandbox: an apt that reads ${WORK}/repo and downloads only, with no
# dpkg to call; the repository holds curl and git 1.0.
_sandbox() {
  proof::requires apt-get dpkg-deb sha256sum
  mkdir -p "${WORK}"/etc/{sources.list.d,trusted.gpg.d,apt.conf.d,preferences.d} \
    "${WORK}"/state/lists/partial "${WORK}"/cache/archives/partial "${WORK}/repo"
  : >"${WORK}/state/status"
  cat >"${WORK}/apt.conf" <<CONF
Dir::Etc "${WORK}/etc";
Dir::State "${WORK}/state";
Dir::State::status "${WORK}/state/status";
Dir::Cache "${WORK}/cache";
Dir::Bin::dpkg "/bin/false";
Debug::NoLocking "true";
APT::Sandbox::User "$(id -un)";
APT::Get::Download-Only "true";
CONF
  export APT_CONFIG="${WORK}/apt.conf"
  echo "deb [trusted=yes] file:${WORK}/repo ./" >"${WORK}/etc/sources.list"
  _publish curl 1.0
  _publish git 1.0
}

# _publish <package> <version>: adds the release to the repository.
_publish() {
  local pkg="${WORK}/build/$1-$2" deb="${WORK}/repo/$1_$2_all.deb"
  mkdir -p "${pkg}/DEBIAN"
  printf 'Package: %s\nVersion: %s\nArchitecture: all\nMaintainer: proof <proof@example.com>\nDescription: proof\n' \
    "$1" "$2" >"${pkg}/DEBIAN/control"
  dpkg-deb --root-owner-group -b "${pkg}" "${deb}" >/dev/null
  {
    printf 'Package: %s\nVersion: %s\nArchitecture: all\nMaintainer: proof <proof@example.com>\n' "$1" "$2"
    printf 'Filename: ./%s\nSize: %s\nSHA256: %s\nDescription: proof\n\n' \
      "${deb##*/}" "$(stat -c %s "${deb}")" "$(sha256sum <"${deb}" | cut -d' ' -f1)"
  } >>"${WORK}/repo/Packages"
}

test_bashq_reports_the_package_without_a_version() {
  proof::reports unpinned-dependency "${BAD}"
  assert "${STDOUT}" contains "build-image.sh:5:1 warning apt-get installs curl, git without a version: pin it (curl=<version>), so that every run installs the same code"
  proof::silent unpinned-dependency "${FIXED}"
}

test_bashq_reports_each_tool_of_the_table_and_not_the_pinned_or_local_installs() {
  local code file
  for code in 'apt install curl' 'dnf install -y nginx' 'apk add curl' 'pip install requests' \
    'python3 -m pip install requests' 'npm install -g typescript' 'yarn global add typescript' \
    'pnpm add typescript' 'gem install bundler' 'go install golang.org/x/tools/gopls@latest' \
    'cargo install ripgrep'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::reports unpinned-dependency "${file}"
  done
  for code in 'apt-get install -y curl=7.88.1-10' 'yum install nginx-1.20.1' 'apk add curl~8.5' \
    'pip install requests==2.31.0' 'npm install @scope/pkg@1.2.3' 'gem install bundler -v 2.5.6' \
    'go install golang.org/x/tools/gopls@v0.15.3' 'cargo install ripgrep --version 14.1.0' \
    'npm ci' 'npm install' 'yarn install' 'pip install -r requirements.txt' 'apt-get install ./tool.deb' \
    'pip install -e .' 'go install ./cmd/x' 'cargo install --path .' 'apt-get install "${pkgs[@]}"' \
    'apt-get update'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::silent unpinned-dependency "${file}"
  done
}

test_bashq_names_the_package_and_how_to_pin_it_for_each_tool() {
  local file
  file="$(proof::write install.sh <<'SH'
apt install curl
dnf install -y nginx
microdnf install nginx
yum install nginx
apk add curl
pip install requests
pip3 install requests
python3 -m pip install requests
npm install -g typescript
npm i typescript
yarn add typescript
yarn global add typescript
pnpm add typescript
gem install bundler
go install golang.org/x/tools/gopls@latest
cargo install ripgrep
SH
)"
  proof::reports unpinned-dependency "${file}"
  assert "${STDOUT}" contains "install.sh:1:1 warning apt installs curl without a version: pin it (curl=<version>)"
  assert "${STDOUT}" contains "install.sh:2:1 warning dnf installs nginx without a version: pin it (nginx-<version>)"
  assert "${STDOUT}" contains "install.sh:3:1 warning microdnf installs nginx without a version: pin it (nginx-<version>)"
  assert "${STDOUT}" contains "install.sh:4:1 warning yum installs nginx without a version: pin it (nginx-<version>)"
  assert "${STDOUT}" contains "install.sh:5:1 warning apk installs curl without a version: pin it (curl=<version>)"
  assert "${STDOUT}" contains "install.sh:6:1 warning pip installs requests without a version: pin it (requests==<version>)"
  assert "${STDOUT}" contains "install.sh:7:1 warning pip3 installs requests without a version: pin it (requests==<version>)"
  assert "${STDOUT}" contains "install.sh:8:1 warning pip installs requests without a version: pin it (requests==<version>)"
  assert "${STDOUT}" contains "install.sh:9:1 warning npm installs typescript without a version: pin it (typescript@<version>)"
  assert "${STDOUT}" contains "install.sh:10:1 warning npm installs typescript without a version: pin it (typescript@<version>)"
  assert "${STDOUT}" contains "install.sh:11:1 warning yarn installs typescript without a version: pin it (typescript@<version>)"
  assert "${STDOUT}" contains "install.sh:12:1 warning yarn installs typescript without a version: pin it (typescript@<version>)"
  assert "${STDOUT}" contains "install.sh:13:1 warning pnpm installs typescript without a version: pin it (typescript@<version>)"
  assert "${STDOUT}" contains "install.sh:14:1 warning gem installs bundler without a version: pin it (-v <version>)"
  assert "${STDOUT}" contains "install.sh:15:1 warning go installs golang.org/x/tools/gopls@latest without a version: pin it (golang.org/x/tools/gopls@<version>)"
  assert "${STDOUT}" contains "install.sh:16:1 warning cargo installs ripgrep without a version: pin it (--version <version>)"
}

test_bashq_does_not_report_any_pinned_locked_or_local_install() {
  local file
  # shellcheck disable=SC2016 # the ${pkgs[@]} is the script's
  file="$(proof::write install.sh <<'SH'
apt-get install -y curl=7.88.1-10
yum install nginx-1.20.1
apk add curl=8.5.0-r0 jq~1.7
pip install requests==2.31.0 flask~=3.0
pip install "app @ https://x.io/app.tgz" ./dist/app-1.0-py3-none-any.whl
npm install typescript@5.4.5 @scope/pkg@1.2.3
gem install bundler -v 2.5.6
gem install bundler:2.5.6
go install golang.org/x/tools/gopls@v0.15.3
cargo install ripgrep --version 14.1.0
cargo install ripgrep@14.1.0
npm ci
npm install
yarn install
pip install -r requirements.txt
apt-get install ./tool.deb
pip install .
pip install -e .
go install ./cmd/x
cargo install --path .
apt-get install "${pkgs[@]}"
apt-get update
SH
)"
  proof::silent unpinned-dependency "${file}"
}

test_the_same_script_installs_another_version_once_one_is_published() {
  _sandbox
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "curl 1.0"
  _publish curl 2.0
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "curl 2.0"
  assert "${STDOUT}" !contains "curl 1.0"
  assert "${STDOUT}" contains "git 1.0"
}

test_the_pinned_script_installs_the_same_version_on_every_run() {
  _sandbox
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "curl 1.0"
  _publish curl 2.0
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "curl 1.0"
  assert "${STDOUT}" !contains "curl 2.0"
}
