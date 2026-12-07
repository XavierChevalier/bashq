#!/usr/bin/env bash
# Proof of xtrace-with-secrets: with set -x on, bash prints each command on
# standard error, expansions done, before it runs it: a secret in a command
# or an assignment is printed. set +x stops it.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write publish.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
set -x
npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
npm publish
SH
)"
  FIXED="$(proof::write fixed/publish.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
set -x
set +x
npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
set -x
npm publish
SH
)"
  cd "$(test::tmp_dir)"
  export NPM_TOKEN="npm_example4b1e9f"
  mock npm
}

test_bashq_reports_set_x_before_the_token() {
  proof::reports xtrace-with-secrets "${BAD}"
  assert "${STDOUT}" contains "publish.sh:3:1 warning set -x prints the commands it runs, NPM_TOKEN included: turn it off (set +x) around the secrets"
  proof::silent xtrace-with-secrets "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%b\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports xtrace-with-secrets "${file}"
  done <<'EOF'
set -o xtrace\nnpm publish --token "${NPM_TOKEN}"
set -eux\nNPM_TOKEN="$(cat token)"
#!/bin/bash -x\nnpm publish --token "${NPM_TOKEN}"
set -x\nset +x\nset -x\nnpm publish --token "${NPM_TOKEN}"
EOF
}

test_bashq_reports_the_set_x_that_is_on_once() {
  local again shebang
  again="$(printf '%s\n' 'set -x' 'set +x' 'set -x' 'npm publish --token "${NPM_TOKEN}"' \
    'npm whoami --token "${NPM_TOKEN}"' | proof::write again.sh)"
  shebang="$(printf '%s\n' '#!/bin/bash -x' 'npm publish --token "${NPM_TOKEN}"' | proof::write shebang.sh)"
  proof::check xtrace-with-secrets "${again}" "${shebang}"
  assert "$(grep -c '\[xtrace-with-secrets\]' <<<"${STDOUT}")" -eq 2
  assert "${STDOUT}" contains "again.sh:3:1 warning set -x prints the commands it runs, NPM_TOKEN included"
  assert "${STDOUT}" contains "shebang.sh:1 warning the -x of the shebang prints the commands it runs, NPM_TOKEN included"
}

test_bashq_does_not_report_a_secret_after_set_plus_o_xtrace() {
  local file
  file="$(printf '%s\n' 'set -x' 'set +o xtrace' 'npm publish --token "${NPM_TOKEN}"' | proof::write silent.sh)"
  proof::silent xtrace-with-secrets "${file}"
}

test_set_x_prints_the_command_with_the_token_on_standard_error() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
  assert "${STDERR}" contains "+ npm config set //registry.npmjs.org/:_authToken npm_example4b1e9f"
}

test_set_x_prints_an_assignment_with_the_token() {
  echo "npm_example4b1e9f" >token
  capture bash -c 'set -x; NPM_TOKEN="$(cat token)"'
  assert "${STDERR}" contains "+ NPM_TOKEN=npm_example4b1e9f"
}

test_set_o_xtrace_and_set_eux_turn_tracing_on() {
  capture bash -c 'set -o xtrace; : "${NPM_TOKEN}"'
  assert "${STDERR}" contains "+ : npm_example4b1e9f"
  capture bash -c 'set -eux; : "${NPM_TOKEN}"'
  assert "${STDERR}" contains "+ : npm_example4b1e9f"
}

test_set_plus_x_and_set_plus_o_xtrace_turn_it_off() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDERR}" !contains "npm_example4b1e9f"
  assert "${STDERR}" == $'+ set +x\n+ npm publish'
  capture bash -c 'set -x; set +o xtrace; : "${NPM_TOKEN}"'
  assert "${STDERR}" !contains "npm_example4b1e9f"
}

test_x_in_the_shebang_traces_a_script_run_as_a_program() {
  printf '%s\n' '#!/bin/bash -x' ': "${NPM_TOKEN}"' >shebang.sh
  chmod +x shebang.sh
  capture ./shebang.sh
  assert "${STDERR}" contains "+ : npm_example4b1e9f"
}

test_x_in_the_shebang_does_nothing_when_bash_runs_the_script() {
  printf '%s\n' '#!/bin/bash -x' ': "${NPM_TOKEN}"' >shebang.sh
  capture bash shebang.sh
  assert "${STDERR}" empty
}

test_a_function_defined_before_set_x_is_traced_when_called_after_it() {
  local file
  file="$(proof::write late.sh <<'SH'
#!/usr/bin/env bash
login() {
  npm config set //registry.npmjs.org/:_authToken "${NPM_TOKEN}"
}
set -x
login
SH
)"
  capture bash "${file}"
  assert "${STDERR}" contains "+ npm config set //registry.npmjs.org/:_authToken npm_example4b1e9f"
  # Source order: bashq does not see it.
  proof::silent xtrace-with-secrets "${file}"
}
