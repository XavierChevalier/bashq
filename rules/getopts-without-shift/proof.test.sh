#!/usr/bin/env bash
# Proof of getopts-without-shift: getopts reads the options but leaves them
# in the positional parameters; until shift $((OPTIND - 1)), $1 is the first
# option and $# counts the options.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
while getopts 'nt:' opt; do
  case $opt in
    n) dry_run=1 ;;
    t) tag=$OPTARG ;;
    *) exit 2 ;;
  esac
done
dir=${1:?usage: release.sh [-n] [-t tag] <dir>}
echo "releasing ${dir} ($# arguments)"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
while getopts 'nt:' opt; do
  case $opt in
    n) dry_run=1 ;;
    t) tag=$OPTARG ;;
    *) exit 2 ;;
  esac
done
shift $((OPTIND - 1))
dir=${1:?usage: release.sh [-n] [-t tag] <dir>}
echo "releasing ${dir} ($# arguments)"
SH
)"
}

test_bashq_reports_the_read_after_getopts_without_shift() {
  proof::reports getopts-without-shift "${BAD}"
  assert "${STDOUT}" contains "\$1 is read after getopts without shift \$((OPTIND - 1))"
  proof::silent getopts-without-shift "${FIXED}"
}

test_dollar_1_is_still_the_first_option() {
  capture bash "${BAD}" -n build
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "releasing -n (2 arguments)"
}

test_dollar_hash_still_counts_the_options() {
  capture bash "${BAD}" -n -t v1 build
  assert "${STDOUT}" == "releasing -n (4 arguments)"
}

test_shift_optind_minus_1_leaves_the_operands() {
  capture bash "${FIXED}" -n -t v1 build
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "releasing build (1 arguments)"
}

test_a_bare_shift_drops_an_option_rather_than_an_operand() {
  capture bash -c 'while getopts "nt:" opt; do :; done; shift; echo "$*"' _ -n -t v1 build
  assert "${STDOUT}" == "-t v1 build"
}

test_for_without_a_list_loops_over_the_options_too() {
  capture bash -c 'while getopts "n" opt; do :; done; for f; do printf "%s\n" "$f"; done' _ -n build
  assert "${STDOUT}" == $'-n\nbuild'
}

test_the_last_argument_is_the_same_with_or_without_shift() {
  capture bash -c 'while getopts "n" opt; do :; done; echo "${!#}"' _ -n build
  assert "${STDOUT}" == "build"
  capture bash -c 'while getopts "n" opt; do :; done; shift $((OPTIND - 1)); echo "${!#}"' _ -n build
  assert "${STDOUT}" == "build"
}

test_a_loop_in_a_pipeline_loses_optind() {
  capture bash -c 'true | while getopts "n" opt; do :; done; echo "OPTIND=$OPTIND"' _ -n build
  assert "${STDOUT}" == "OPTIND=1"
}

test_when_every_option_exits_only_a_double_dash_is_left() {
  local file
  file="$(proof::write strict.sh <<'SH'
#!/usr/bin/env bash
while getopts 'h' opt; do
  case $opt in
    h) echo "usage: strict.sh <dir>"; exit 0 ;;
    *) exit 2 ;;
  esac
done
echo "dir=$1"
SH
)"
  proof::silent getopts-without-shift "${file}"
  capture bash "${file}" build
  assert "${STDOUT}" == "dir=build"
  capture bash "${file}" -- build
  assert "${STDOUT}" == "dir=--"
}
