#!/usr/bin/env bash
# Proof of shellcheck: bashq reports what ShellCheck itself prints, one rule
# per SC code, with ShellCheck's levels mapped to bashq's severities, at
# --severity=warning unless the configuration says otherwise; and the code
# ShellCheck reports goes wrong when bash runs it. Every case that runs
# ShellCheck needs it and is skipped without it.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  cd "$(test::tmp_dir)"
  cat >deploy.sh <<'SH'
#!/usr/bin/env bash
deploy() {
  local dir=$1
  shift
  cd "$dir"
  rm -f -- *.log
  echo deploying in $dir
  retries=2
  echo "$(( $retries + 1 )) tries"
  for host in $@; do
    printf 'host: %s\n' "${host}"
  done
}
deploy "$@"
SH
  mkdir fixed
  cat >fixed/deploy.sh <<'SH'
#!/usr/bin/env bash
deploy() {
  local dir=$1
  shift
  cd "$dir" || return
  rm -f -- *.log
  echo "deploying in $dir"
  retries=2
  echo "$(( retries + 1 )) tries"
  for host in "$@"; do
    printf 'host: %s\n' "${host}"
  done
}
deploy "$@"
SH
}

# _bashq [<option>...]: runs bashq check with ShellCheck on deploy.sh.
_bashq() {
  proof::requires shellcheck
  capture "${BASHQ}" check --no-baseline --shellcheck always --rule shellcheck "$@" -- deploy.sh
}

test_bashq_reports_shellcheck_comments_as_rules_named_after_their_code() {
  _bashq
  assert "${STDOUT}" contains "deploy.sh:5:3 warning Use 'cd ... || exit' or 'cd ... || return' in case cd fails. [SC2164]"
  assert "${STDOUT}" contains "deploy.sh:10:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]"
  assert "$(grep -c '\[SC' <<<"${STDOUT}")" == 2
  capture "${BASHQ}" check --no-baseline --shellcheck always --rule shellcheck -- fixed/deploy.sh
  assert "${STDOUT}" !contains "[SC"
}

test_the_failed_cd_deletes_the_callers_logs_and_splits_the_host() {
  touch keep.log
  capture bash deploy.sh missing "web 1"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "$(printf 'deploying in missing\n3 tries\nhost: web\nhost: 1')"
  assert keep.log !exists
}

test_the_fixed_script_stops_when_cd_fails() {
  touch keep.log
  capture bash fixed/deploy.sh missing "web 1"
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
  assert keep.log exists
}

test_the_fixed_script_keeps_the_host_whole() {
  mkdir release
  touch release/old.log
  capture bash fixed/deploy.sh release "web 1"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "$(printf 'deploying in release\n3 tries\nhost: web 1')"
  assert release/old.log !exists
}

test_bashq_reports_what_shellcheck_prints_at_severity_warning() {
  proof::requires shellcheck
  capture shellcheck --format=gcc --severity=warning deploy.sh
  assert "${STATUS}" == 1
  local expected
  expected="$(sed -E 's/^([^:]+:[0-9]+:[0-9]+): [a-z]+: .*\[(SC[0-9]+)\]$/\1 \2/' <<<"${STDOUT}" | sort)"
  _bashq
  assert "$(grep -E '\[SC' <<<"${STDOUT}" | sed -E 's/^([^ ]+) .*\[(SC[0-9]+)\]$/\1 \2/' | sort)" == "${expected}"
}

test_shellcheck_levels_map_to_bashq_severities() {
  proof::requires shellcheck
  capture shellcheck --format=json1 deploy.sh
  assert "${STDOUT}" contains '"line":5,"endLine":5,"column":3,"endColumn":12,"level":"warning","code":2164'
  assert "${STDOUT}" contains '"level":"error","code":2068'
  assert "${STDOUT}" contains '"level":"info","code":2086'
  assert "${STDOUT}" contains '"level":"style","code":2004'
  printf 'shellcheck:\n  args: ["--severity=style"]\n' >.bashq.yaml
  _bashq --config .bashq.yaml
  assert "${STDOUT}" contains "deploy.sh:5:3 warning Use 'cd ... || exit'"
  assert "${STDOUT}" contains "deploy.sh:10:15 error Double quote array expansions"
  assert "${STDOUT}" contains "deploy.sh:7:21 note Double quote to prevent globbing"
  assert "$(grep -F '[SC2004]' <<<"${STDOUT}")" starts_with "deploy.sh:9:13 note "
  assert "$(grep -c '\[SC' <<<"${STDOUT}")" == 4
}

test_info_and_style_are_left_out_by_default() {
  _bashq
  assert "${STDOUT}" !contains "[SC2086]"
  assert "${STDOUT}" !contains "[SC2004]"
}

test_shellcheck_args_exclude_a_code() {
  printf 'shellcheck:\n  args: ["-e", "SC2164"]\n' >.bashq.yaml
  _bashq --config .bashq.yaml
  assert "${STDOUT}" !contains "[SC2164]"
  assert "${STDOUT}" contains "deploy.sh:10:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]"
}

test_a_shellcheck_disable_directive_works() {
  sed -i.orig 's/^  cd "\$dir"$/  # shellcheck disable=SC2164 # the caller checks the directory\n&/' deploy.sh
  assert deploy.sh has "# shellcheck disable=SC2164"
  _bashq
  assert "${STDOUT}" !contains "[SC2164]"
  assert "${STDOUT}" contains "deploy.sh:11:15 error Double quote array expansions to avoid re-splitting elements. [SC2068]"
}

test_shellcheck_never_turns_it_off() {
  _bashq --shellcheck never
  assert "${STDOUT}" !contains "[SC"
}

test_each_finding_is_attributed_to_its_function() {
  _bashq --format json
  assert "$(grep -A4 '"rule": "SC2164"' <<<"${STDOUT}")" contains '"function": "deploy"'
  capture "${BASHQ}" baseline --shellcheck always --rule shellcheck --baseline baseline.tsv -- deploy.sh
  assert baseline.tsv has "$(printf 'SC2164\tdeploy.sh\tdeploy\t1')"
}
