#!/usr/bin/env bash
# Proof of bash-version: the features of the section's table are newer than
# bash 3.2, the bash macOS ships, and the older forms of "Fix it" give the
# same result.
#
# Not run here: that bash 3.2 rejects these features. That needs a bash
# 3.2, which is not installed on Linux; the last case runs the example with
# /bin/bash when it is a 3.2 (macOS), and is skipped otherwise. Locally the
# proof checks what bashq reports, and that each older form of the fix
# gives what the newer feature gives, with the bash that runs it.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write sync.sh <<'SH'
#!/usr/bin/env bash
# Counts the hosts of each region.
hosts="eu-1 us-1 eu-2"
count=0
declare -A per_region
for host in ${hosts}; do
  per_region[${host%-*}]=$(( ${per_region[${host%-*}]:-0} + 1 ))
  count=$((count + 1))
done
echo "eu: ${per_region[eu]}"
SH
)"
  FIXED="$(proof::write fixed/sync.sh <<'SH'
#!/usr/bin/env bash
# Counts the hosts of each region.
hosts="eu-1 us-1 eu-2"
eu=0
for host in ${hosts}; do
  case ${host%-*} in eu) eu=$((eu + 1)) ;; esac
done
echo "eu: ${eu}"
SH
)"
  cd "${BAD%/*}"
}

test_bashq_reports_the_associative_array() {
  proof::check bash-version "${BAD}"
  assert "${STDOUT}" contains "sync.sh:5:1 warning declare -A (associative array) needs bash 4.0, newer than the 3.2 targeted: macOS still ships bash 3.2"
  proof::silent bash-version "${FIXED}"
}

test_the_same_text_in_a_string_or_a_comment_is_not_reported() {
  SCRIPT="$(proof::write text.sh <<'SH'
#!/usr/bin/env bash
# declare -A per_region, mapfile -t lines, ${v,,}
echo 'declare -A per_region; mapfile -t lines; ${v,,} ${a[-1]}'
SH
)"
  proof::silent bash-version "${SCRIPT}"
}

test_a_target_of_4_0_allows_the_associative_array_not_epochseconds() {
  printf 'rules:\n  bash-version:\n    options: {target: "4.0"}\n' >.bashq.yaml
  proof::silent bash-version "${BAD}"
  SCRIPT="$(proof::write newer.sh <<'SH'
#!/usr/bin/env bash
echo "${EPOCHSECONDS}"
SH
)"
  cp "${SCRIPT}" .
  proof::check bash-version "${BAD}" newer.sh
  assert "${STDOUT}" contains "newer.sh:2:7 warning \$EPOCHSECONDS needs bash 5.0, newer than the 4.0 targeted"
  assert "${STDOUT}" !contains "sync.sh"
}

test_a_target_bashq_cannot_read_stops_it_before_checking() {
  printf 'rules:\n  bash-version:\n    options: {target: latest}\n' >.bashq.yaml
  proof::check bash-version "${BAD}"
  assert "${STATUS}" == 2
  assert "${STDOUT}" !contains "[bash-version]"
  assert "${STDERR}" contains 'option target is "latest": want a bash version'
}

test_the_associative_array_and_the_case_fix_count_the_same() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "eu: 2"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "eu: 2"
}

test_tr_lowers_as_the_case_conversion_does() {
  capture bash -c 'v="MiXed Case"; echo "${v,,}"; printf "%s\n" "${v}" | tr "[:upper:]" "[:lower:]"'
  assert "${STDOUT}" == "mixed case
mixed case"
}

test_a_while_read_loop_reads_the_lines_mapfile_reads() {
  capture bash -c '
    mapfile -t a < <(printf "one\ntwo words\nthree\n")
    b=(); while IFS= read -r line; do b+=("${line}"); done < <(printf "one\ntwo words\nthree\n")
    echo "${#a[@]} ${#b[@]}"; [[ "${a[*]}" == "${b[*]}" ]] && echo same'
  assert "${STDOUT}" == "3 3
same"
}

test_the_count_minus_one_index_is_the_last_element() {
  capture bash -c 'a=(x y z); echo "${a[-1]} ${a[${#a[@]}-1]}"'
  assert "${STDOUT}" == "z z"
}

test_bash_3_2_rejects_the_associative_array() {
  [[ -x /bin/bash ]] || test::skip "no /bin/bash"
  [[ "$(/bin/bash -c 'echo "${BASH_VERSINFO[0]}.${BASH_VERSINFO[1]}"')" == 3.2 ]] \
    || test::skip "bash 3.2 not installed (/bin/bash is not a 3.2)"
  capture /bin/bash "${BAD}"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "declare: -A: invalid option"
}
