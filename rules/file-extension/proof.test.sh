#!/usr/bin/env bash
# Proof of file-extension: an executable is run by its name and the kernel
# picks its interpreter from the shebang, not from the extension, so the
# language can change without renaming the command; a library is sourced,
# which needs no executable bit.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _put <path>: writes standard input to <path>, under the current directory.
_put() {
  mkdir -p "$(dirname "$1")"
  cat >"$1"
  printf '%s\n' "${PWD}/$1"
}

before_each() {
  cd "$(test::tmp_dir)"
  BAD="$(_put tools/release.sh <<'SH'
#!/usr/bin/env bash
echo "released"
SH
)"
  chmod +x "${BAD}"
  FIXED="$(_put fixed/tools/release <<'SH'
#!/usr/bin/env bash
echo "released"
SH
)"
  chmod +x "${FIXED}"
  LIBRARY="$(_put fixed/lib/release.sh <<'SH'
# Release helpers: source this file.
release::name() { echo "release-$1"; }
SH
)"
  chmod 0644 "${LIBRARY}"
  CALLER="$(_put fixed/ship <<'SH'
#!/usr/bin/env bash
"${0%/*}/tools/release"
SH
)"
  chmod +x "${CALLER}"
}

test_bashq_reports_the_executable_with_an_extension() {
  proof::reports file-extension "${BAD}"
  assert "${STDOUT}" contains "release.sh:1 note release.sh is an executable with an extension: name it release, and keep .sh for libraries [file-extension]"
  proof::silent file-extension "${FIXED}" "${LIBRARY}" "${CALLER}"
}

test_the_extension_says_nothing_to_the_kernel() {
  # release.sh, rewritten in awk, still runs as release.sh: its name lies.
  printf '#!/usr/bin/awk -f\nBEGIN { print "released" }\n' >"${BAD}"
  capture "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "released"
}

test_bashq_reports_an_executable_ending_in_bash_too() {
  local script
  script="$(_put tools/gc.bash <<<'#!/usr/bin/env bash')"
  chmod +x "${script}"
  proof::reports file-extension "${script}"
  assert "${STDOUT}" contains "gc.bash:1 note gc.bash is an executable with an extension: name it gc, and keep .bash for libraries"
}

test_bashq_reads_the_file_mode() {
  chmod -x "${BAD}"
  proof::silent file-extension "${BAD}"
  chmod +x "${BAD}"
  proof::reports file-extension "${BAD}"
}

test_the_command_keeps_its_name_when_its_language_changes() {
  capture "${CALLER}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "released"
  # The same command, rewritten in awk: the kernel reads the shebang.
  printf '#!/usr/bin/awk -f\nBEGIN { print "released" }\n' >"${FIXED}"
  capture "${CALLER}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "released"
}

test_a_library_is_sourced_without_the_executable_bit() {
  capture bash -c 'source "$1" && release::name 1.2' _ "${LIBRARY}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "release-1.2"
}

test_a_library_without_the_executable_bit_cannot_be_run() {
  capture "${LIBRARY}"
  assert "${STATUS}" == 126
  assert "${STDERR}" contains "Permission denied"
}
