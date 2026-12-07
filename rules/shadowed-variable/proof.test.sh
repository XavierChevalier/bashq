#!/usr/bin/env bash
# Proof of shadowed-variable: bash scopes are dynamic, so a function called
# from a function that declares local count reads and changes that local,
# not the global count. declare -g names the global.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write counter.sh <<'SH'
#!/usr/bin/env bash
count=0
bump() { count=$(( count + 1 )); echo "bump sees ${count}"; }
log_count() { echo "global count: ${count}"; }
run() {
  local count=10
  bump
  log_count
}
run
echo "after run: ${count}"
SH
)"
  FIXED="$(proof::write fixed/counter.sh <<'SH'
#!/usr/bin/env bash
count=0
bump() { count=$(( count + 1 )); echo "bump sees ${count}"; }
log_count() { echo "global count: ${count}"; }
run() {
  local runs=10
  bump
  log_count
}
run
echo "after run: ${count}"
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
count=0
bump() { local count=1; echo "${count}"; }
alone() { local count=5; echo "${count}"; }
reset() { declare -g count=0; bump; }
run() { local count=10; bump; }
SH
)"
}

test_bashq_reports_the_local_that_hides_the_global() {
  proof::reports shadowed-variable "${BAD}"
  assert "${STDOUT}" contains "counter.sh:6:9 warning local count in run hides the global count that bump uses: rename one of them [shadowed-variable]"
  proof::silent shadowed-variable "${FIXED}"
}

test_bashq_leaves_a_local_named_like_a_global_on_its_own_and_declare_g() {
  proof::silent shadowed-variable "${NOT_REPORTED}"
}

test_the_called_function_changes_the_callers_local_not_the_global() {
  capture bash "${BAD}"
  assert "${STDOUT}" == $'bump sees 11\nglobal count: 11\nafter run: 0'
}

test_with_the_local_renamed_the_called_function_changes_the_global() {
  capture bash "${FIXED}"
  assert "${STDOUT}" == $'bump sees 1\nglobal count: 1\nafter run: 1'
}

test_declare_g_names_the_global_even_under_a_local() {
  capture bash -c 'count=0; set_it() { declare -g count=5; }; run() { local count=1; set_it; echo "local: $count"; }; run; echo "global: $count"'
  assert "${STDOUT}" == $'local: 1\nglobal: 5'
}
