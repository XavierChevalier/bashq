#!/usr/bin/env bash
# Proof of unauthenticated-packages: with --allow-insecure-repositories and
# --allow-unauthenticated, or a [trusted=yes] sources line, apt takes a
# repository nobody signed, so a mirror can serve any package. Without
# them, apt refuses it; with signed-by, apt takes only the repository its
# key signed; a key in the host's keyring, where apt-key add puts it, signs
# for every repository.
#
# apt runs on local file: repositories, as the current user, with its
# configuration, state and cache in the case's directory (APT_CONFIG) and
# downloads only: nothing is installed. yum, dnf, zypper, rpm and apk are
# not run: bashq's report of them is checked, not their behaviour. apt-key
# itself is not run (it may need root): the key is put in the keyring
# directory of the sandbox, as apt-key add would put it in the host's.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write provision.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Installs the agent from the vendor's repository.
apt-get update --allow-insecure-repositories
apt-get install -y --allow-unauthenticated agent
SH
)"
  FIXED="$(proof::write fixed/provision.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Installs the agent from the vendor's repository, signed-by its key.
apt-get update
apt-get install -y agent
SH
)"
  WORK="$(test::tmp_dir)"
}

after_each() {
  [[ ! -d ${WORK}/gnupg ]] || GNUPGHOME="${WORK}/gnupg" gpgconf --kill gpg-agent 2>/dev/null || true
}

# _sandbox: an apt that reads its sources from ${WORK}/etc and downloads
# only, with no dpkg to call.
_sandbox() {
  proof::requires apt-get dpkg-deb gpg sha256sum
  mkdir -p "${WORK}"/etc/{sources.list.d,trusted.gpg.d,apt.conf.d,preferences.d} \
    "${WORK}"/state/lists/partial "${WORK}"/cache/archives/partial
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
  export GNUPGHOME="${WORK}/gnupg"
  mkdir -m 700 "${GNUPGHOME}"
}

# _repo <dir>: a flat repository holding the package agent 1.0.
_repo() {
  local pkg="${WORK}/build/agent" deb="$1/agent_1.0_all.deb"
  mkdir -p "${pkg}/DEBIAN" "$1"
  printf 'Package: agent\nVersion: 1.0\nArchitecture: all\nMaintainer: proof <proof@example.com>\nDescription: proof\n' \
    >"${pkg}/DEBIAN/control"
  dpkg-deb --root-owner-group -b "${pkg}" "${deb}" >/dev/null
  {
    printf 'Package: agent\nVersion: 1.0\nArchitecture: all\nMaintainer: proof <proof@example.com>\n'
    printf 'Filename: ./%s\nSize: %s\nSHA256: %s\nDescription: proof\n' \
      "${deb##*/}" "$(stat -c %s "${deb}")" "$(sha256sum <"${deb}" | cut -d' ' -f1)"
  } >"$1/Packages"
}

# _key <name>: makes a signing key, exports it to ${WORK}/<name>.gpg.
_key() {
  gpg --batch --passphrase '' --quick-gen-key "$1 <$1@example.com>" ed25519 sign never 2>/dev/null
  gpg --export "$1@example.com" >"${WORK}/$1.gpg"
}

# _sign <dir> <key name>: writes the repository's Release, signed.
_sign() {
  {
    echo "Date: $(date -Ru)"
    echo "SHA256:"
    printf ' %s %s Packages\n' "$(sha256sum <"$1/Packages" | cut -d' ' -f1)" "$(stat -c %s "$1/Packages")"
  } >"$1/Release"
  gpg --batch --yes -u "$2@example.com" --clearsign -o "$1/InRelease" "$1/Release"
}

# _sources <line>: the one sources line of the sandbox.
_sources() {
  printf '%s\n' "$1" >"${WORK}/etc/sources.list"
}

test_bashq_reports_the_unchecked_install() {
  local file code
  file="$(proof::write provision.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Provisions the build host.
readonly REPO_URL="https://rpm.example.com"
curl -fsSLo /etc/yum.repos.d/app.repo "${REPO_URL}/app.repo"
# yum --nogpgcheck is not used: the key is in the repo file.
yum --nogpgcheck install -y app
SH
)"
  proof::reports unauthenticated-packages "${file}"
  assert "${STDOUT}" contains "provision.sh:7:1 error yum --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" !contains ":6:"
  proof::reports unauthenticated-packages "${BAD}"
  proof::silent unauthenticated-packages "${FIXED}"
  for code in "echo 'deb [trusted=yes] https://x.io stable main' >/etc/apt/sources.list.d/x.list" \
    'apt-key add key.gpg' 'apt-get -o APT::Get::AllowUnauthenticated=true install x' \
    'rpm -i --nosignature x.rpm' 'apk add --allow-untrusted x' 'zypper --no-gpg-checks install x' \
    'aptitude install --allow-untrusted x' 'apt-get install --force-yes x'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::reports unauthenticated-packages "${file}"
  done
  file="$(printf '%s\n' 'echo "deb [signed-by=/etc/apt/keyrings/app.gpg] https://x.io stable main" >/etc/apt/sources.list.d/x.list' | proof::write s.sh)"
  proof::silent unauthenticated-packages "${file}"
}

test_bashq_names_each_flag_that_turns_the_check_off() {
  proof::reports unauthenticated-packages "${BAD}"
  assert "${STDOUT}" contains "provision.sh:4:1 error apt-get --allow-insecure-repositories installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "provision.sh:5:1 error apt-get --allow-unauthenticated installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
}

test_bashq_reports_every_tool_of_its_table() {
  local file
  file="$(proof::write install.sh <<'SH'
echo 'deb [trusted=yes] https://x.io stable main' >/etc/apt/sources.list.d/x.list
apt-key add key.gpg
apt-get -o APT::Get::AllowUnauthenticated=true install x
apt-get -o Acquire::AllowInsecureRepositories=true update
apt install --force-yes x
aptitude install --allow-untrusted x
dnf install --nogpgcheck x
microdnf install --nogpgcheck x
zypper --no-gpg-checks install x
zypper --gpg-auto-import-keys install x
rpm -i --nodigest x.rpm
apk add --allow-untrusted x
apt-key adv --recv-keys 0123456789ABCDEF
SH
)"
  proof::reports unauthenticated-packages "${file}"
  assert "${STDOUT}" contains "install.sh:1:6 error a [trusted=yes] repository installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:2:1 error apt-key add trusts the key for every repository of the host: put it in /etc/apt/keyrings and name it with signed-by"
  assert "${STDOUT}" contains "install.sh:3:1 error apt-get -o APT::Get::AllowUnauthenticated=true installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:4:1 error apt-get -o Acquire::AllowInsecureRepositories=true installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:5:1 error apt --force-yes installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:6:1 error aptitude --allow-untrusted installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:7:1 error dnf --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:8:1 error microdnf --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:9:1 error zypper --no-gpg-checks installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:10:1 error zypper --gpg-auto-import-keys installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:11:1 error rpm --nodigest installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:12:1 error apk --allow-untrusted installs packages without checking their signature: keep the check, and add the repository's key with signed-by"
  assert "${STDOUT}" contains "install.sh:13:1 error apt-key adv trusts the key for every repository of the host"
}

test_bashq_does_not_report_comments_or_a_signed_by_sources_line() {
  local file
  file="$(proof::write provision.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# yum --nogpgcheck is not used: the key is in the repo file.
echo "deb [signed-by=/etc/apt/keyrings/app.gpg] https://x.io stable main" >/etc/apt/sources.list.d/x.list
yum install -y app
SH
)"
  proof::silent unauthenticated-packages "${file}"
}

test_apt_refuses_an_unsigned_repository() {
  _sandbox
  _key vendor
  _repo "${WORK}/mirror"
  _sources "deb [signed-by=${WORK}/vendor.gpg] file:${WORK}/mirror ./"
  capture bash "${FIXED}"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "does not have a Release file"
  assert "${STDOUT}${STDERR}" !contains "Download complete"
}

test_with_the_flags_apt_takes_the_unsigned_package() {
  _sandbox
  _key vendor
  _repo "${WORK}/mirror"
  _sources "deb [signed-by=${WORK}/vendor.gpg] file:${WORK}/mirror ./"
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "WARNING: The following packages cannot be authenticated!"
  assert "${STDOUT}" contains "Authentication warning overridden."
  assert "${STDOUT}" contains "Download complete and in download only mode"
}

test_without_allow_unauthenticated_apt_refuses_the_package_of_an_insecure_repository() {
  _sandbox
  _repo "${WORK}/mirror"
  _sources "deb file:${WORK}/mirror ./"
  capture bash -c 'apt-get update --allow-insecure-repositories && apt-get install -y agent'
  assert "${STATUS}" == 100
  assert "${STDERR}" contains "There were unauthenticated packages and -y was used without --allow-unauthenticated"
}

test_the_apt_options_turn_the_check_off_too() {
  _sandbox
  _repo "${WORK}/mirror"
  _sources "deb file:${WORK}/mirror ./"
  capture apt-get -o Acquire::AllowInsecureRepositories=true update
  assert "${STATUS}" == 0
  capture apt-get -o APT::Get::AllowUnauthenticated=true install -y agent
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "Download complete"
}

test_a_trusted_yes_sources_line_takes_the_unsigned_package_with_no_flag() {
  _sandbox
  _repo "${WORK}/mirror"
  _sources "deb [trusted=yes] file:${WORK}/mirror ./"
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "Download complete"
}

test_signed_by_takes_the_repository_its_key_signed() {
  _sandbox
  _key vendor
  _repo "${WORK}/vendor"
  _sign "${WORK}/vendor" vendor
  _sources "deb [signed-by=${WORK}/vendor.gpg] file:${WORK}/vendor ./"
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "Download complete"
}

test_signed_by_refuses_a_repository_signed_by_another_key() {
  _sandbox
  _key vendor
  _key attacker
  _repo "${WORK}/mirror"
  _sign "${WORK}/mirror" attacker
  _sources "deb [signed-by=${WORK}/vendor.gpg] file:${WORK}/mirror ./"
  capture bash "${FIXED}"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "NO_PUBKEY"
  assert "${STDERR}" contains "is not signed"
}

test_signed_by_refuses_a_tampered_package() {
  _sandbox
  _key vendor
  _repo "${WORK}/vendor"
  _sign "${WORK}/vendor" vendor
  echo "tampered" >>"${WORK}/vendor/agent_1.0_all.deb"
  _sources "deb [signed-by=${WORK}/vendor.gpg] file:${WORK}/vendor ./"
  capture bash "${FIXED}"
  assert "${STATUS}" == 100
  assert "${STDOUT}${STDERR}" contains "Some files failed to download"
}

test_a_key_of_the_host_keyring_signs_for_every_repository() {
  _sandbox
  _key vendor
  _key other
  # The key of one vendor, trusted host-wide, as apt-key add does.
  cp "${WORK}/vendor.gpg" "${WORK}/etc/trusted.gpg.d/vendor.gpg"
  # Another vendor's repository, signed by the first vendor's key.
  _repo "${WORK}/other"
  _sign "${WORK}/other" vendor
  _sources "deb file:${WORK}/other ./"
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "Download complete"
  # Named with its own key, the repository no longer takes the first one.
  rm -rf "${WORK}/state/lists"
  mkdir -p "${WORK}/state/lists/partial"
  _sources "deb [signed-by=${WORK}/other.gpg] file:${WORK}/other ./"
  capture bash "${FIXED}"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "is not signed"
}
