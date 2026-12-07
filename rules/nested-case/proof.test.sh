#!/usr/bin/env bash
# Proof of nested-case. No claim about how bash behaves: the rule enforces
# a layout (no case in a branch of another case). The cases check that
# bashq reports the inner case with the section's message and not the fix
# (the inner case moved to a function), the section's claims about what is
# reported, and that the fix decides as the nested case did.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write cli.sh <<'SH'
#!/usr/bin/env bash
case "$1" in
  deploy)
    case "$2" in
      prod) echo "deploy to production" ;;
      *) echo "deploy to staging" ;;
    esac
    ;;
  *) echo "usage: cli.sh deploy [prod]" >&2; exit 2 ;;
esac
SH
)"
  FIXED="$(proof::write fixed/cli.sh <<'SH'
#!/usr/bin/env bash
deploy_target() {
  case "$1" in
    prod) echo "deploy to production" ;;
    *) echo "deploy to staging" ;;
  esac
}
case "$1" in
  deploy) deploy_target "$2" ;;
  *) echo "usage: cli.sh deploy [prod]" >&2; exit 2 ;;
esac
SH
)"
}

test_bashq_reports_the_inner_case() {
  proof::reports nested-case "${BAD}"
  assert "${STDOUT}" contains "cli.sh:4:5 warning case inside a case: move the inner one to a function [nested-case]"
  proof::silent nested-case "${FIXED}"
}

test_a_case_in_a_substitution_of_a_branch_is_reported() {
  local file
  file="$(proof::write subst.sh <<'SH'
#!/usr/bin/env bash
case "$1" in
  deploy) target="$(case "$2" in prod) echo production ;; *) echo staging ;; esac)" ;;
  *) exit 2 ;;
esac
echo "${target}"
SH
)"
  proof::reports nested-case "${file}"
  assert "${STDOUT}" contains "subst.sh:3:21 warning case inside a case"
}

test_each_inner_case_is_reported_once() {
  local file
  file="$(proof::write deep.sh <<'SH'
#!/usr/bin/env bash
case "$1" in
  a)
    case "$2" in
      b)
        case "$3" in
          c) echo abc ;;
        esac
        ;;
    esac
    ;;
esac
SH
)"
  proof::reports nested-case "${file}"
  assert "$(grep -c '\[nested-case\]' <<<"${STDOUT}")" == 2
  assert "${STDOUT}" contains "deep.sh:4:5 warning case inside a case"
  assert "${STDOUT}" contains "deep.sh:6:9 warning case inside a case"
}

test_a_case_in_a_function_declared_in_a_branch_is_not_reported() {
  local file
  file="$(proof::write define.sh <<'SH'
#!/usr/bin/env bash
case "$1" in
  deploy)
    target() {
      case "$1" in prod) echo production ;; *) echo staging ;; esac
    }
    target "$2"
    ;;
esac
SH
)"
  proof::silent nested-case "${file}"
}

test_the_function_decides_as_the_inner_case_did() {
  local args bad
  for args in "deploy prod" "deploy" "build"; do
    echo "args: ${args}"
    # shellcheck disable=SC2086 # one word per argument
    capture bash "${BAD}" ${args}
    bad="${STATUS}|${STDOUT}|${STDERR}"
    # shellcheck disable=SC2086
    capture bash "${FIXED}" ${args}
    assert "${STATUS}|${STDOUT}|${STDERR}" == "${bad}"
  done
}

test_the_nested_case_picks_the_target_and_rejects_another_command() {
  capture bash "${BAD}" deploy prod
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "deploy to production"
  capture bash "${BAD}" deploy
  assert "${STDOUT}" == "deploy to staging"
  capture bash "${BAD}" build
  assert "${STATUS}" == 2
  assert "${STDERR}" == "usage: cli.sh deploy [prod]"
}

test_the_fix_has_a_function_and_no_issue() {
  proof::check nested-case "${FIXED}"
  assert "${STDOUT}" contains "No issues (1 file, 1 function)"
}
