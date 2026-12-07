#!/usr/bin/env bash
# Proof of pipeline-length: the length is a convention (max 5 stages), but
# the section gives a reason that is a behaviour: an error in the middle of
# a pipeline is lost, unless pipefail is set. The cases check that bashq
# reports the 7 stages and not the named steps, the section's claims about
# what counts, and that the error of a middle stage is lost.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write report.sh <<'SH'
#!/usr/bin/env bash
# Prints the hosts the log links to, most linked first.
cat "$1" | grep -o 'https://[^/" ]*' | cut -d/ -f3 | tr 'A-Z' 'a-z' | sort | uniq -c | sort -rn
SH
)"
  FIXED="$(proof::write fixed/report.sh <<'SH'
#!/usr/bin/env bash
# Prints the hosts the log links to, most linked first.
extract_hosts() {
  grep -o 'https://[^/" ]*' "$1" | cut -d/ -f3
}
count_by_host() {
  tr 'A-Z' 'a-z' | sort | uniq -c
}
most_first() {
  sort -rn
}
extract_hosts "$1" | count_by_host | most_first
SH
)"
  cd "$(test::tmp_dir)"
  printf '%s\n' "see https://example.org/a" "and https://EXAMPLE.org/b" "and https://test.net/c" >links.log
  printf '%s\n' "no link here" >plain.log
}

test_bashq_reports_the_seven_stages() {
  proof::reports pipeline-length "${BAD}"
  assert "${STDOUT}" contains "report.sh:3:1 warning pipeline has 7 stages: name the steps with functions, or do the work in one awk (max 5) [pipeline-length]"
  proof::silent pipeline-length "${FIXED}"
}

test_the_named_steps_print_what_the_pipeline_printed() {
  capture bash "${BAD}" links.log
  assert "${STDOUT}" matches '^ *2 example\.org'$'\n'' *1 test\.net$'
  assert "$(bash "${FIXED}" links.log)" == "${STDOUT}"
}

test_an_error_in_the_middle_is_lost() {
  capture bash "${BAD}" plain.log # grep finds no link: it fails, stage 2 of 7
  assert "${STDOUT}" empty
  assert "${STATUS}" == 0
}

test_pipefail_keeps_the_error_of_the_middle_stage() {
  capture bash -o pipefail "${BAD}" plain.log
  assert "${STATUS}" == 1
}

test_a_pipe_with_stderr_counts_like_a_pipe() {
  local file
  file="$(proof::write both.sh <<'SH'
#!/usr/bin/env bash
make 2>&1 |& grep -v '^make' |& sed 's/^/  /' | tee build.log | grep -c error | cat
SH
)"
  proof::reports pipeline-length "${file}"
  assert "${STDOUT}" contains "pipeline has 6 stages"
}

test_a_pipeline_in_a_substitution_is_measured_on_its_own() {
  local file
  file="$(proof::write subst.sh <<'SH'
#!/usr/bin/env bash
echo "$(ls | sort | uniq | head -n 3)" | tr a-z A-Z | sed 's/^/- /' | cat
SH
)"
  proof::silent pipeline-length "${file}"
}
