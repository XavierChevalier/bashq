#!/usr/bin/env bash
# Proof of missing-arg-check: a function called with one argument too few
# goes on with an empty $1, and rm -rf "$1/" becomes rm -rf /. ${1:?…}, or
# set -u, stops it with an error that names the argument.
#
# No rm is run: the cases replace rm with a function that prints the
# command it would have run.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write lib/fs.sh <<'SH'
# Removes a directory and what it holds.
fs::clean() {
  rm -rf "$1/"
}
SH
)"
  FIXED="$(proof::write fixed/lib/fs.sh <<'SH'
# Removes a directory and what it holds.
fs::clean() {
  local dir="${1:?usage: fs::clean <dir>}"
  rm -rf "${dir}/"
}
SH
)"
  # Sources a library, then calls fs::clean with no argument; rm only
  # prints what it would remove.
  CALLER='rm() { echo "rm $*"; }; source "$1"; fs::clean; echo "went on"'
}

test_bashq_reports_the_unchecked_argument() {
  proof::check missing-arg-check "${BAD}"
  assert "${STDOUT}" contains "fs::clean reads \$1 without checking that it was given"
  proof::silent missing-arg-check "${FIXED}"
}

test_with_no_argument_rm_rf_dollar1_slash_becomes_rm_rf_slash() {
  capture bash -c "${CALLER}" _ "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "rm -rf /
went on"
  assert "${STDERR}" empty
}

test_the_usage_expansion_stops_before_rm() {
  capture bash -c "${CALLER}" _ "${FIXED}"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "1: usage: fs::clean <dir>"
  assert "${STDOUT}" empty
}

test_nounset_stops_with_an_error_that_names_the_argument() {
  capture bash -c "set -u; ${CALLER}" _ "${BAD}"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "\$1: unbound variable"
  assert "${STDOUT}" empty
  LIB="$(proof::write nounset/fs.sh <<'SH'
#!/usr/bin/env bash
set -u
fs::clean() {
  rm -rf "$1/"
}
SH
)"
  proof::silent missing-arg-check "${LIB}"
}

test_one_finding_per_function_on_the_first_parameter_read() {
  LIB="$(proof::write lib/copy.sh <<'SH'
# Copies a file.
fs::copy() {
  cp "$1" "$2"
}
SH
)"
  proof::check missing-arg-check "${LIB}"
  assert "${STDOUT}" contains "copy.sh:3:7 warning fs::copy reads \$1 without checking"
  assert "${STDOUT}" !contains "reads \$2"
}

test_a_script_with_set_u_stops_on_the_missing_argument() {
  SCRIPT="$(proof::write nounset.sh <<'SH'
#!/usr/bin/env bash
set -u
fs::clean() {
  rm -rf "$1/"
}
rm() { echo "rm $*"; }
fs::clean
echo "went on"
SH
)"
  proof::silent missing-arg-check "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "\$1: unbound variable"
  assert "${STDOUT}" empty
}

# Each check of the "Not reported" list, in a function called with no
# argument, then with one: bashq takes it as a check, and it does tell the
# missing argument.
test_the_check_tells_a_missing_argument() {
  LIB="$(proof::write check.sh <<SH
# Says whether it was given an argument.
f() {
  echo "[$1]"
}
SH
)"
  proof::silent missing-arg-check "${LIB}"
  capture bash -c 'source "$1"; f given; f' _ "${LIB}"
  assert "${STDOUT}" contains "[$2]"
  assert "${STDOUT}${STDERR}" contains "$3"
}
test::cases test_the_check_tells_a_missing_argument <<'EOF'
'${1:?missing}'                           given  "line 3: 1: missing"
'${1:-missing}'                           given  "[missing]"
'${1-missing}'                            given  "[missing]"
'${1:+$1}'                                given  "[]"
'$([[ -z $1 ]] && echo missing)'          ""     "[missing]"
'$([[ -n $1 ]] || echo missing)'          ""     "[missing]"
'$([[ $1 ]] || echo missing)'             ""     "[missing]"
'$([ -n "$1" ] || echo missing)'          ""     "[missing]"
'$([ "$1" = "" ] && echo missing)'        ""     "[missing]"
'$([ "x$1" = "x" ] && echo missing)'      ""     "[missing]"
'$([[ $1 == "" ]] && echo missing)'       ""     "[missing]"
'$( (($#)) && echo "$1" || echo missing)' given  "[missing]"
EOF

