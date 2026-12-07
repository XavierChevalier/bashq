#!/usr/bin/env bash
# Proof of disable-directive. No claim about how bash behaves: to bash a
# bashq-disable comment is a comment. The cases check each wrong comment the
# section lists, that a wrong comment turns nothing off, that the rule
# cannot be turned off by a comment, and that --no-ratchet skips the "turns
# off nothing" check.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  cd "$(test::tmp_dir)"
  cat >deploy.sh <<'SH'
#!/usr/bin/env bash
# bashq-disable-next-line magic-number
(( timeout = retries * 86400 ))
SH
  mkdir fixed
  cat >fixed/deploy.sh <<'SH'
#!/usr/bin/env bash
# bashq-disable-next-line magic-number -- 86400 is the API's own unit
(( timeout = retries * 86400 ))
SH
}

# _check <path> [<option>...]: runs bashq with magic-number on, as
# proof::check does with disable-directive alone.
_check() {
  local path="$1"
  shift
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule magic-number "$@" -- "${path}"
}

test_bashq_reports_the_comment_without_a_reason() {
  proof::reports disable-directive deploy.sh
  assert "${STDOUT}" contains "deploy.sh:2 error bashq-disable-next-line has no reason: say why after \" -- \", e.g. # bashq-disable-next-line magic-number -- <why> [disable-directive]"
  _check fixed/deploy.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "1 disabled"
}

test_a_comment_without_a_reason_turns_nothing_off() {
  _check deploy.sh
  assert "${STDOUT}" contains "deploy.sh:3:24 note 86400 is a magic number"
}

test_bashq_reports_an_unknown_rule() {
  sed -i.orig 's/magic-number$/magic-numbers -- the unit/' deploy.sh
  _check deploy.sh
  assert "${STDOUT}" contains "deploy.sh:2 error bashq-disable-next-line turns off \"magic-numbers\", which is not a rule (bashq rules lists them) [disable-directive]"
  assert "${STDOUT}" contains "[magic-number]"
}

test_bashq_reports_a_comment_with_no_rule() {
  sed -i.orig 's/magic-number$/-- the unit/' deploy.sh
  _check deploy.sh
  assert "${STDOUT}" contains "deploy.sh:2 error bashq-disable-next-line names no rule: name the rules it turns off (bashq rules lists them) [disable-directive]"
  assert "${STDOUT}" contains "[magic-number]"
}

test_bashq_reports_a_comment_that_turns_off_nothing() {
  sed -i.orig 's/86400/retries/' fixed/deploy.sh
  _check fixed/deploy.sh
  assert "${STDOUT}" contains "fixed/deploy.sh:2 error bashq-disable-next-line turns off magic-number, but nothing here breaks it: remove it [disable-directive]"
  _check fixed/deploy.sh --no-ratchet
  assert "${STATUS}" == 0
  assert "${STDOUT}" !contains "[disable-directive]"
}

test_a_comment_left_there_turns_off_the_next_finding_unseen() {
  sed -i.orig 's/86400/day/' fixed/deploy.sh
  _check fixed/deploy.sh
  assert "${STDOUT}" contains "[disable-directive]"
  sed -i.orig 's/\* day/* 3600/' fixed/deploy.sh
  _check fixed/deploy.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" !contains "[magic-number]"
  assert "${STDOUT}" contains "1 disabled"
}

test_no_ratchet_still_reports_the_comment_without_a_reason() {
  _check deploy.sh --no-ratchet
  assert "${STDOUT}" contains "bashq-disable-next-line has no reason"
  # Without a reason, and turning nothing off: one finding, the reason.
  sed -i.orig 's/86400/day/' deploy.sh
  _check deploy.sh --no-ratchet
  assert "${STATUS}" == 1
  assert "$(grep -c '\[disable-directive\]' <<<"${STDOUT}")" == 1
  assert "${STDOUT}" contains "deploy.sh:2 error bashq-disable-next-line has no reason"
}

test_the_rule_cannot_be_turned_off_by_a_comment() {
  sed -i.orig '2i\
# bashq-disable-next-line disable-directive -- the next comment is fine
' deploy.sh
  _check deploy.sh
  assert "${STDOUT}" contains "deploy.sh:2 error bashq-disable-next-line turns off disable-directive, which no comment can turn off: remove it [disable-directive]"
  assert "${STDOUT}" contains "deploy.sh:3 error bashq-disable-next-line has no reason"
  assert "${STDOUT}" contains "deploy.sh:4:24 note 86400 is a magic number: name it with a readonly constant [magic-number]"
}

test_the_rule_runs_when_another_rule_is_chosen() {
  _check deploy.sh
  assert "${STDOUT}" contains "[disable-directive]"
}

test_a_rule_that_did_not_run_does_not_make_its_comments_unused() {
  sed -i.orig 's/86400/day/' fixed/deploy.sh
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule line-length -- fixed/deploy.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" !contains "[disable-directive]"
}
