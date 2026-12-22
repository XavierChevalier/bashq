#!/usr/bin/env bash
# Proof of missing-double-dash: a file name that starts with - and is passed
# to rm or grep with no -- before it is read as an option: rm "$f" with
# f=-rf is rm -rf, and leaves the file named -rf. -- or ./ removes it. The
# commands bashq trusts print a path that starts with /, while a plain
# readlink and dirname of a relative name can print -rf.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write cleanup.sh <<'SH'
#!/usr/bin/env bash
f=$1
rm "$f"
SH
)"
  FIXED="$(proof::write fixed/cleanup.sh <<'SH'
#!/usr/bin/env bash
f=$1
rm -- "$f"
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
f=$1
rm ./"$f"
rm "/srv/$f"
tmp=$(mktemp)
here=$(pwd)
abs=$(realpath -- "$f")
target=$(readlink -f -- "$f")
dir=$(dirname "${BASH_SOURCE[0]}")
rm "$tmp" "$here/x" "$abs" "$target" "$dir/x"
chmod "$mode" -- "$f"
grep -e "$pattern" -- "$f"
search() { grep -E "$@"; }
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_file_from_an_expansion() {
  proof::reports missing-double-dash "${BAD}"
  assert "${STDOUT}" contains "cleanup.sh:3:4 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]"
  proof::silent missing-double-dash "${FIXED}"
}

test_bashq_leaves_literal_starts_absolute_paths_and_wrappers() {
  proof::silent missing-double-dash "${NOT_REPORTED}"
}

test_bashq_reports_grep_s_pattern_a_plain_readlink_and_dirname_of_a_name() {
  local script
  script="$(proof::write more.sh <<'SH'
#!/usr/bin/env bash
grep "$1" notes.txt
target=$(readlink "$2")
rm "$target"
dir=$(dirname -- "$3")
rm -r "$dir"
SH
)"
  proof::reports missing-double-dash "${script}"
  assert "${STDOUT}" contains "more.sh:2:6 warning grep takes the pattern from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]"
  assert "${STDOUT}" contains "more.sh:4:4 warning rm takes a file"
  assert "${STDOUT}" contains "more.sh:6:7 warning rm takes a file"
}

test_rm_reads_the_name_minus_rf_as_rm_rf_and_leaves_the_file() {
  touch -- -rf
  capture bash "${BAD}" -rf
  assert "${STATUS}" == 0
  assert "${STDERR}" empty
  assert ./-rf exists
}

test_a_name_minus_rf_with_a_directory_after_it_removes_the_directory() {
  mkdir -p keep/data
  capture bash -c 'f=$1; rm "$f" keep' _ -rf
  assert "${STATUS}" == 0
  assert keep !exists
  mkdir -p keep/data
  capture bash -c 'f=$1; rm -- "$f" keep' _ -rf
  assert "${STATUS}" == 1
  assert keep/data exists
}

test_double_dash_or_a_dot_slash_removes_the_file_named_minus_rf() {
  touch -- -rf
  capture bash "${FIXED}" -rf
  assert "${STATUS}" == 0
  assert ./-rf !exists
  touch -- -rf
  capture bash -c 'rm ./"$1"' _ -rf
  assert "${STATUS}" == 0
  assert ./-rf !exists
}

test_grep_reads_a_pattern_starting_with_minus_as_an_option() {
  printf '%s\n' -x y >notes.txt
  capture grep "-x" notes.txt
  assert "${STATUS}" == 1 # -x taken as an option; "notes.txt" became the pattern, read from closed stdin
  assert "${STDOUT}" empty
  capture grep -e "-x" notes.txt
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "-x"
}

test_mktemp_pwd_realpath_and_readlink_f_print_absolute_paths() {
  local link
  ln -s -- -rf link
  capture mktemp
  assert "${STDOUT}" starts_with /
  rm -f -- "${STDOUT}"
  assert "$(pwd)" starts_with /
  assert "$(realpath -- -rf 2>/dev/null || realpath -m -- -rf)" starts_with /
  link="$(readlink -f -- link 2>/dev/null || true)"
  assert "${link}" starts_with /
}

test_a_plain_readlink_and_dirname_of_a_name_can_print_minus_rf() {
  ln -s -- -rf link
  assert "$(readlink link)" == "-rf"
  assert "$(dirname -- -rf/x)" == "-rf"
}

test_a_wrapper_passes_its_options_with_dollar_at() {
  printf '%s\n' Error >log.txt
  capture bash -c 'search() { grep "$@"; }; search -i error log.txt'
  assert "${STDOUT}" == "Error"
}

test_the_value_of_an_option_is_read_as_it_is() {
  local script
  script="$(proof::write value.sh <<'SH'
#!/usr/bin/env bash
touch -d "$1" -- "$2"
mkdir -pm "$3" -- "$4"
SH
)"
  proof::silent missing-double-dash "${script}"
  # A value starting with - after -d is a date, not an option.
  capture bash "${script}" "-1 day" -rf 700 -d
  assert "${STATUS}" == 0
  assert "$(find . -maxdepth 1 -name '-*' | sort | tr '\n' ' ')" == "./-d ./-rf "
}
