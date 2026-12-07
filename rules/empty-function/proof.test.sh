#!/usr/bin/env bash
# Proof of empty-function: a function whose body is only :, true, return or
# return 0 does nothing, and removing it and its calls changes nothing. A :
# with arguments and return 1 do something. The cases check these, and
# that bashq reports the function, not the fix, nor a function whose body
# says in a comment why it is empty.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write hooks.sh <<'SH'
#!/usr/bin/env bash
# Deploys, with hooks around.
pre_deploy() {
  :
}
deploy() {
  pre_deploy
  echo "deployed"
}
deploy
SH
)"
  FIXED="$(proof::write fixed/hooks.sh <<'SH'
#!/usr/bin/env bash
# Deploys.
deploy() {
  echo "deployed"
}
deploy
SH
)"
}

test_bashq_reports_the_function_that_does_nothing() {
  proof::reports empty-function "${BAD}"
  assert "${STDOUT}" contains "hooks.sh:3:1 warning pre_deploy does nothing: remove it, or say why in a comment [empty-function]"
  proof::silent empty-function "${FIXED}"
}

test_removing_it_and_its_calls_changes_nothing() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "deployed"
  assert "$(bash "${FIXED}")" == "${STDOUT}"
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
}

test_each_empty_body_prints_nothing_and_succeeds() {
  local body
  for body in ":" "true" "return" "return 0"; do
    echo "body: ${body}"
    capture bash -c "f() { ${body}; }; f"
    assert "${STATUS}" == 0
    assert "${STDOUT}${STDERR}" empty
  done
}

test_bashq_reports_each_empty_body() {
  local file
  file="$(proof::write bodies.sh <<'SH'
#!/usr/bin/env bash
a() { :; }
b() { true; }
c() {
  return
}
d() { return 0; }
SH
)"
  proof::reports empty-function "${file}"
  assert "$(grep -c '\[empty-function\]' <<<"${STDOUT}")" == 4
  assert "${STDOUT}" contains "bodies.sh:2:1 warning a does nothing"
  assert "${STDOUT}" contains "bodies.sh:3:1 warning b does nothing"
  assert "${STDOUT}" contains "bodies.sh:4:1 warning c does nothing"
  assert "${STDOUT}" contains "bodies.sh:7:1 warning d does nothing"
}

test_a_colon_with_arguments_sets_a_default() {
  local file
  file="$(proof::write defaults.sh <<'SH'
#!/usr/bin/env bash
set_defaults() {
  : "${PORT:=8080}"
}
set_defaults
echo "port: ${PORT}"
SH
)"
  proof::silent empty-function "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == "port: 8080"
}

test_return_1_is_a_behaviour() {
  local file
  file="$(proof::write refuse.sh <<'SH'
#!/usr/bin/env bash
supported() {
  return 1
}
supported || echo "not supported"
SH
)"
  proof::silent empty-function "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == "not supported"
}

test_a_comment_in_the_body_says_why() {
  local file
  file="$(proof::write override.sh <<'SH'
#!/usr/bin/env bash
pre_deploy() {
  : # deploy.local.sh, when there is one, defines the real hook
}
post_deploy() {
  # deploy.local.sh, when there is one, defines the real hook
  :
}
SH
)"
  proof::silent empty-function "${file}"
}
