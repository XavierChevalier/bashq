#!/usr/bin/env bash
# Helpers of the proofs: every proofs/<rule>.test.sh sources this file after
# bashx.sh. A proof writes the code a rule reports to a file, runs bashq on
# it, then runs the code with bash to show that what the rule's section of
# docs/rules.md says happens does happen.
#
# BASHQ is the bashq binary to check (default: bashq on the PATH).

BASHQ="${BASHQ:-bashq}"

# proof::write <name>
#   Writes standard input to <name> in the case's temporary directory,
#   creating the directories of <name>, and prints the file's path.
proof::write() {
  local path
  path="$(test::tmp_dir)/$1"
  mkdir -p "${path%/*}"
  cat >"${path}"
  printf '%s\n' "${path}"
}

# proof::check <rule> <path>...
#   Runs bashq on the paths with only <rule> on, ShellCheck and baselines off,
#   and sets STATUS, STDOUT and STDERR (see capture).
proof::check() {
  local rule="$1"
  shift
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule "${rule}" -- "$@"
}

# proof::reports <rule> <path>...
#   Fails the case unless bashq reports <rule> on the paths.
proof::reports() {
  proof::check "$@"
  assert "${STDOUT}" contains "[$1]"
}

# proof::silent <rule> <path>...
#   Fails the case if bashq reports <rule> on the paths.
proof::silent() {
  proof::check "$@"
  assert "${STDOUT}" !contains "[$1]"
}

# proof::requires <command>...
#   Skips the case when one of the commands is not installed.
proof::requires() {
  local cmd
  for cmd in "$@"; do
    command -v "${cmd}" >/dev/null || test::skip "${cmd} not installed"
  done
}
