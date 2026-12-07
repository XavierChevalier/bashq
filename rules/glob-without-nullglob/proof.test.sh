#!/usr/bin/env bash
# Proof of glob-without-nullglob: with no match, bash leaves a glob as it is,
# and a for loop over it runs once on a file named *.log. nullglob makes the
# loop run zero times, failglob stops the command, and [[ -e $f ]] ||
# continue skips the pattern.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write rotate.sh <<'SH'
#!/usr/bin/env bash
for f in *.log; do
  echo "rotating ${f}"
done
SH
)"
  FIXED="$(proof::write fixed/rotate.sh <<'SH'
#!/usr/bin/env bash
shopt -s nullglob
for f in *.log; do
  echo "rotating ${f}"
done
SH
)"
  CHECKED="$(proof::write checked/rotate.sh <<'SH'
#!/usr/bin/env bash
for f in *.log; do
  [[ -e $f ]] || continue
  echo "rotating ${f}"
done
SH
)"
  FAILGLOB="$(proof::write failglob/rotate.sh <<'SH'
#!/usr/bin/env bash
shopt -s failglob
for f in *.log; do
  echo "rotating ${f}"
done
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_loop_over_the_glob() {
  proof::reports glob-without-nullglob "${BAD}"
  assert "${STDOUT}" contains "rotate.sh:2:1 warning with no match, the loop runs once on the pattern itself: shopt -s nullglob, or start the body with [[ -e \$f ]] || continue [glob-without-nullglob]"
  proof::silent glob-without-nullglob "${FIXED}"
  proof::silent glob-without-nullglob "${CHECKED}"
  proof::silent glob-without-nullglob "${FAILGLOB}"
}

test_bashq_counts_an_if_or_a_bracket_test_as_the_check() {
  local script
  script="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
for f in *.log; do
  [ -f "$f" ] || break
done
for d in */; do
  if [[ -d $d ]]; then echo "$d"; fi
done
SH
)"
  proof::silent glob-without-nullglob "${script}"
}

test_with_no_match_the_body_runs_once_on_the_pattern() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "rotating *.log"
}

test_with_matches_the_body_runs_on_each_file() {
  touch a.log b.log
  capture bash "${BAD}"
  assert "${STDOUT}" == $'rotating a.log\nrotating b.log'
}

test_nullglob_runs_the_loop_zero_times() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
}

test_the_existence_check_skips_the_pattern() {
  capture bash "${CHECKED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
}

test_failglob_stops_the_loop_with_an_error() {
  capture bash "${FAILGLOB}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "no match: *.log"
  assert "${STDOUT}" empty
}
