#!/usr/bin/env bash
# Proof of function-naming. No claim about how bash behaves: the rule
# enforces a naming convention (Google's shell style guide), and bash runs
# fetchAll as well as fetch_all. The cases check that bashq reports the
# section's example with its message, not the fix, and follows a pattern
# set in the configuration.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write lib.sh <<'SH'
#!/usr/bin/env bash

fetchAll() {
  echo "fetched"
}
SH
)"
  FIXED="$(proof::write fixed/lib.sh <<'SH'
#!/usr/bin/env bash

fetch_all() {
  echo "fetched"
}
lib::fetch_all() {
  echo "fetched"
}
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_name_out_of_the_convention() {
  proof::reports function-naming "${BAD}"
  assert "${STDOUT}" contains "lib.sh:3 warning function name fetchAll does not match ^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*\$ [function-naming]"
  proof::silent function-naming "${FIXED}"
}

test_bash_runs_either_name() {
  capture bash -c "source '${BAD}'; fetchAll"
  assert "${STDOUT}" == fetched
}

test_a_pattern_in_the_configuration_replaces_the_convention() {
  local config file
  config="$(proof::write dotted/.bashq.yaml <<'YAML'
rules:
  function-naming:
    pattern: '^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$'   # lib.fetch_all
YAML
)"
  file="${config%/*}/lib.sh" # beside the configuration
  cat >"${file}" <<'SH'
#!/usr/bin/env bash
lib.fetch_all() {
  echo "fetched"
}
lib::fetch_all() {
  echo "fetched"
}
SH
  capture "${BASHQ}" check --config "${config}" --shellcheck never --no-baseline --rule function-naming -- "${file}"
  assert "${STDOUT}" contains "lib.sh:5 warning function name lib::fetch_all does not match"
  assert "${STDOUT}" !contains "lib.fetch_all does not match"
  # Found by bashq in the directory it runs in, without --config.
  cd "${config%/*}"
  proof::check function-naming lib.sh
  assert "${STDOUT}" contains "lib.sh:5 warning function name lib::fetch_all does not match"
  assert "${STDOUT}" !contains "lib.fetch_all does not match"
}
