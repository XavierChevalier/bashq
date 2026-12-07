#!/usr/bin/env bash
# Proof of collapsible-if: an if that only holds another if does what one
# if with both conditions joined by && does, in every case, and the second
# condition runs only when the first is true in both. The joined if has
# one point of cognitive complexity less (bashq metrics).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Uploads the archive of $1 when it exists and is not empty.

# Uploads an archive that exists and is not empty.
upload() {
  if [[ -f $1 ]]; then
    if [[ -s $1 ]]; then
      echo "uploading $1"
    fi
  fi
}

upload "$1"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Uploads the archive of $1 when it exists and is not empty.

# Uploads an archive that exists and is not empty.
upload() {
  if [[ -f $1 ]] && [[ -s $1 ]]; then
    echo "uploading $1"
  fi
}

upload "$1"
SH
)"
  cd "$(test::tmp_dir)"
  touch empty.tar
  echo data >full.tar
}

test_bashq_reports_the_nested_if() {
  proof::reports collapsible-if "${BAD}"
  assert "${STDOUT}" contains "backup.sh:6:3 note this if only holds another if: join their conditions with && [collapsible-if]"
  proof::silent collapsible-if "${FIXED}"
}

test_the_joined_if_does_the_same() {
  local archive bad_out bad_status
  for archive in full.tar empty.tar missing.tar; do
    capture bash "${BAD}" "${archive}"
    bad_out="${STDOUT}"
    bad_status="${STATUS}"
    capture bash "${FIXED}" "${archive}"
    assert "${STDOUT}" == "${bad_out}"
    assert "${STATUS}" == "${bad_status}"
  done
  capture bash "${FIXED}" full.tar
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "uploading full.tar"
  for archive in empty.tar missing.tar; do
    capture bash "${FIXED}" "${archive}"
    assert "${STATUS}" == 0
    assert "${STDOUT}" empty
  done
}

test_the_second_condition_runs_only_after_the_first() {
  local a b nested joined
  for a in true false; do
    for b in true false; do
      nested="$(bash -c 'a() { echo a; $1; }; b() { echo b; $2; }; if a "$@"; then if b "$@"; then echo run; fi; fi' _ "${a}" "${b}")"
      joined="$(bash -c 'a() { echo a; $1; }; b() { echo b; $2; }; if a "$@" && b "$@"; then echo run; fi' _ "${a}" "${b}")"
      assert "${joined}" == "${nested}"
    done
  done
  assert "${joined}" == "a"
}

test_the_joined_if_has_one_point_of_cognitive_complexity_less() {
  capture "${BASHQ}" metrics --format tsv "${BAD}"
  assert "$(cut -f4 <<<"${STDOUT}" | tail -1)" == 3
  capture "${BASHQ}" metrics --format tsv "${FIXED}"
  assert "$(cut -f4 <<<"${STDOUT}" | tail -1)" == 2
}

test_the_joined_if_has_one_level_of_nesting_less() {
  capture "${BASHQ}" metrics --format tsv "${BAD}"
  assert "$(cut -f7 <<<"${STDOUT}" | tail -1)" == 2
  capture "${BASHQ}" metrics --format tsv "${FIXED}"
  assert "$(cut -f7 <<<"${STDOUT}" | tail -1)" == 1
}

test_an_else_cannot_be_kept_once_the_conditions_are_joined() {
  local kept
  kept="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
if [[ -f $1 ]]; then
  if [[ -s $1 ]]; then
    echo "uploading $1"
  fi
else
  echo "no archive $1"
fi
SH
)"
  proof::silent collapsible-if "${kept}"
  capture bash "${kept}" missing.tar
  assert "${STDOUT}" == "no archive missing.tar"
  capture bash "${kept}" empty.tar
  assert "${STDOUT}" empty
  # Joined, the else would also run for an empty archive.
  capture bash -c 'if [[ -f $1 ]] && [[ -s $1 ]]; then echo "uploading $1"; else echo "no archive $1"; fi' _ empty.tar
  assert "${STDOUT}" == "no archive empty.tar"
}
