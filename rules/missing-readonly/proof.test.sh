#!/usr/bin/env bash
# Proof of missing-readonly: a global assigned once and never changed can be
# changed by accident without a word; readonly turns that change into an
# error. Every way the section counts as changing a variable is one bash
# refuses on a readonly variable, so a variable changed so cannot be made
# readonly; a library declaring a readonly fails when sourced twice; a value
# with an expansion differs from one run to the next.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

OUT_DIR=/srv/build
OUT_DIR=/  # an accidental change
echo "cleaning ${OUT_DIR}"
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

readonly OUT_DIR=/srv/build
OUT_DIR=/  # an accidental change
echo "cleaning ${OUT_DIR}"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_constant_that_does_not_say_so() {
  local script
  script="$(proof::write once.sh <<'SH'
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

OUT_DIR=/srv/build
echo "building into ${OUT_DIR}"
SH
)"
  proof::reports missing-readonly "${script}"
  assert "${STDOUT}" contains "once.sh:6:1 note OUT_DIR is assigned once and never changed: declare it readonly [missing-readonly]"
  proof::silent missing-readonly "${FIXED}"
}

test_without_readonly_the_accidental_change_goes_through() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "cleaning /"
}

test_readonly_turns_the_accidental_change_into_an_error() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "OUT_DIR: readonly variable"
  assert "${STDOUT}" empty
}

# test_bashq_and_bash_agree_on_what_changes_a_variable <first> <change>
#   bashq does not report <first> when the file also runs <change>, and
#   bash refuses <change>, in a function, once <first> is readonly.
test_bashq_and_bash_agree_on_what_changes_a_variable() {
  local script
  script="$(printf '#!/usr/bin/env bash\n# Changes X.\n%s\nf() {\n  %s\n}\nf\n' "$1" "$2" | proof::write changed.sh)"
  proof::silent missing-readonly "${script}"
  capture bash -c "readonly $1; f() { $2; }; f"
  assert "${STDERR}" contains "readonly variable"
}
test::cases test_bashq_and_bash_agree_on_what_changes_a_variable <<'EOF'
X=1  X=2
X=1  X+=2
X=   ': "${X:=2}"'
X=1  'local X=2'
X=1  'declare X=2'
X=1  'export X=2'
X=1  'readonly X=2'
X=C  'X=fr env'
X=1  'read -r X <<<2'
X=1  'mapfile -t X <<<2'
X=1  "printf -v X '%s' 2"
X=1  'getopts a X -a'
X=1  'for X in 2; do :; done'
X=1  '(( X++ ))'
X=1  '(( X += 2 ))'
X=1  'unset X'
EOF

test_a_value_with_an_expansion_differs_from_one_run_to_the_next() {
  local script
  script="$(proof::write here.sh <<'SH'
#!/usr/bin/env bash
# Prints where it runs.
DIR=$(pwd)
if [[ -t 1 ]]; then
  COLOR=1
fi
PORTS=(80 443)
echo "${DIR##*/}"
SH
)"
  proof::silent missing-readonly "${script}"
  mkdir a b
  capture bash -c 'cd a && bash "$1"; cd ../b && bash "$1"' _ "${script}"
  assert "${STDOUT}" == "a
b"
}

test_bashq_leaves_an_assignment_in_an_if_and_an_array_alone() {
  local script
  script="$(proof::write branch.sh <<'SH'
#!/usr/bin/env bash
# Prints its ports.
if [[ -t 1 ]]; then
  COLOR=1
fi
PORTS=(80 443)
echo "${PORTS[*]}"
SH
)"
  proof::silent missing-readonly "${script}"
}

test_a_library_with_a_readonly_fails_when_sourced_twice() {
  local lib
  lib="$(printf '# Settings of the app.\nRELEASES=/srv/app\n' | proof::write lib.sh)"
  proof::silent missing-readonly "${lib}"
  printf '# Settings of the app.\nreadonly RELEASES=/srv/app\n' >readonly-lib.sh
  capture bash -c 'source ./readonly-lib.sh; source ./readonly-lib.sh'
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "RELEASES: readonly variable"
  capture bash -c 'source "$1"; source "$1"; echo "${RELEASES}"' _ "${lib}"
  assert "${STATUS}" == 0
}

test_a_library_with_a_readonly_fails_when_the_script_set_it_first() {
  printf '# Settings of the app.\nreadonly RELEASES=/srv/app\n' >readonly-lib.sh
  capture bash -c 'readonly RELEASES=/opt/app; source ./readonly-lib.sh'
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "RELEASES: readonly variable"
}
