#!/usr/bin/env bash
# Proof of baseline-stale. No claim about how bash behaves: the rule judges
# bashq's own baseline file. The cases check that a row tolerating more than
# the code needs fails the check, that bashq baseline lowers it, that the
# debt paid off cannot come back unnoticed, and that --no-ratchet turns the
# rule off for one run.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  cd "$(test::tmp_dir)"
  cat >clean.sh <<'SH'
#!/usr/bin/env bash
clean() {
  rm -rf /tmp/build
  rm -rf /tmp/cache
}
clean
SH
  capture "${BASHQ}" baseline --rule hardcoded-tmp --shellcheck never --baseline baseline.tsv -- clean.sh
  assert baseline.tsv has "$(printf 'hardcoded-tmp\tclean.sh\tclean\t2')"
}

# _check [<option>...]: runs bashq check with the baseline.
_check() {
  capture "${BASHQ}" check --rule hardcoded-tmp --shellcheck never --baseline baseline.tsv "$@" -- clean.sh
}

test_bashq_reports_the_row_that_tolerates_more() {
  _check
  assert "${STATUS}" == 0
  sed -i.orig '/cache/d' clean.sh
  _check
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "clean.sh:3 error clean: baseline tolerates hardcoded-tmp at 2, the code is now at 1: lower the row (bashq baseline) [baseline-stale]"
}

test_bashq_reports_the_row_of_a_finding_that_is_gone() {
  printf '#!/usr/bin/env bash\nclean() {\n  :\n}\nclean\n' >clean.sh
  _check
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "clean.sh:1 error clean: baseline tolerates hardcoded-tmp, the code no longer needs it: remove the row (bashq baseline) [baseline-stale]"
}

test_bashq_reports_the_row_of_a_function_that_got_simpler() {
  cat >check.sh <<'SH'
#!/usr/bin/env bash
check() {
  if [[ -z "$1" ]]; then
    if [[ -z "$2" ]]; then
      return 1
    fi
  fi
}
check "$@"
SH
  local options=(--rule cognitive-complexity --max cognitive-complexity=1 --shellcheck never --baseline measures.tsv)
  capture "${BASHQ}" baseline "${options[@]}" -- check.sh
  assert measures.tsv has "$(printf 'cognitive-complexity\tcheck.sh\tcheck\t3')"
  printf '#!/usr/bin/env bash\ncheck() {\n  if [[ -z "$1" && -z "$2" ]]; then\n    return 1\n  fi\n}\ncheck "$@"\n' >check.sh
  capture "${BASHQ}" check "${options[@]}" -- check.sh
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "check.sh:2 error check: baseline tolerates cognitive-complexity at 3, the code is now at 2: lower the row (bashq baseline) [baseline-stale]"
}

test_bashq_baseline_lowers_the_row() {
  sed -i.orig '/cache/d' clean.sh
  capture "${BASHQ}" baseline --rule hardcoded-tmp --shellcheck never --baseline baseline.tsv -- clean.sh
  assert baseline.tsv has "$(printf 'hardcoded-tmp\tclean.sh\tclean\t1')"
  _check
  assert "${STATUS}" == 0
}

test_the_debt_paid_off_cannot_come_back_unnoticed() {
  sed -i.orig '/cache/d' clean.sh
  capture "${BASHQ}" baseline --rule hardcoded-tmp --shellcheck never --baseline baseline.tsv -- clean.sh
  mv clean.sh.orig clean.sh
  _check
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "clean.sh:3:10 warning /tmp/build is a fixed path in /tmp, where any user can create it first: make it with mktemp (baseline allows 1) [hardcoded-tmp]"
  assert "${STDOUT}" contains "clean.sh:4:10 warning /tmp/cache is a fixed path in /tmp, where any user can create it first: make it with mktemp (baseline allows 1) [hardcoded-tmp]"
}

test_no_ratchet_turns_it_off_for_one_run() {
  sed -i.orig '/cache/d' clean.sh
  _check --no-ratchet
  assert "${STATUS}" == 0
  assert "${STDOUT}" !contains "[baseline-stale]"
  printf '#!/usr/bin/env bash\nclean() {\n  :\n}\nclean\n' >clean.sh
  _check --no-ratchet
  assert "${STATUS}" == 0
  assert "${STDOUT}" !contains "[baseline-stale]"
}

test_no_baseline_turns_it_off() {
  printf '#!/usr/bin/env bash\nclean() {\n  :\n}\nclean\n' >clean.sh
  capture "${BASHQ}" check --rule hardcoded-tmp --shellcheck never --no-baseline -- clean.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" !contains "[baseline-stale]"
}

test_a_row_of_a_rule_that_did_not_run_is_not_reported() {
  printf '#!/usr/bin/env bash\nclean() {\n  :\n}\nclean\n' >clean.sh
  capture "${BASHQ}" check --rule magic-number --shellcheck never --baseline baseline.tsv -- clean.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" !contains "[baseline-stale]"
}

test_a_row_of_a_path_that_was_not_analysed_is_not_reported() {
  printf '#!/usr/bin/env bash\ncheck() {\n  :\n}\ncheck\n' >check.sh
  capture "${BASHQ}" check --rule hardcoded-tmp --shellcheck never --baseline baseline.tsv -- check.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" !contains "[baseline-stale]"
}

test_a_disable_comment_cannot_turn_it_off() {
  printf '#!/usr/bin/env bash\n# bashq-disable-next-line baseline-stale -- later\nclean() {\n  :\n}\nclean\n' >clean.sh
  _check
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "clean.sh:1 error clean: baseline tolerates hardcoded-tmp, the code no longer needs it: remove the row (bashq baseline) [baseline-stale]"
  assert "${STDOUT}" contains "clean.sh:2 error bashq-disable-next-line turns off baseline-stale, which no comment can turn off: remove it [disable-directive]"
}
