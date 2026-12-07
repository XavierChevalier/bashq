#!/usr/bin/env bash
# Proof of pipefail-sigpipe: under pipefail, a reader that stops early
# (grep -q, head, sed q, awk exit, read) makes the writer die of SIGPIPE,
# 141, when it still writes: certain past the 64 KiB a pipe holds. The
# readers of the "Reads to the end instead" column, and the writers that
# write little, pass.
#
# The git log of the example is a fake git that prints a fix, then 200000
# commits: no repository is needed. grep >/dev/null reading to the end is
# GNU grep's behaviour; head -n -5 is GNU head's.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
release() { echo "released"; }
# Releases when a fix landed.
if git log --oneline | grep -q fix; then release; else echo "no fix"; fi
first=$(find . -name '*.log' | head -n 1)
echo "first log: ${first}"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
release() { echo "released"; }
# Releases when a fix landed.
if git log --oneline | grep fix >/dev/null; then release; else echo "no fix"; fi
first=$(find . -name '*.log' | sed -n 1p)
echo "first log: ${first}"
SH
)"
  local bin
  bin="$(test::tmp_dir)"
  # One writer, sed: a short output is written at once, when sed ends.
  printf '#!/bin/sh\nseq -f "def456 commit %%g" "${COMMITS:-200000}" | sed "1i abc123 fix the parser"\n' >"${bin}/git"
  chmod +x "${bin}/git"
  PATH="${bin}:${PATH}"
  cd "$(test::tmp_dir)"
}

# _logs: makes 3000 logs; find prints about 130 KiB of their names.
_logs() {
  # shellcheck disable=SC2046 # one word per name
  touch $(seq -f 'build-output-of-the-nightly-job-%06g.log' 3000)
}

test_bashq_reports_the_readers_that_stop_early() {
  proof::check pipefail-sigpipe "${BAD}"
  assert "${STDOUT}" contains "release.sh:5:24 warning grep -q stops reading at the first match: git gets SIGPIPE when its output is long, and pipefail fails the pipeline"
  assert "${STDOUT}" contains "release.sh:6:32 warning head"
  proof::silent pipefail-sigpipe "${FIXED}"
}

test_grep_q_takes_the_else_branch_and_head_stops_the_set_e_script() {
  _logs
  capture bash "${BAD}"
  assert "${STDOUT}" == "no fix"
  assert "${STATUS}" == 141
}

test_the_readers_that_read_to_the_end_pass() {
  _logs
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" matches '^released
first log: \./build-output-of-the-nightly-job-[0-9]{6}\.log$'
}

test_a_short_output_fits_in_the_pipe_and_passes() {
  touch one.log
  COMMITS=10 capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "released
first log: ./one.log"
}

test_a_short_output_written_in_pieces_fails_at_times() {
  capture bash -o pipefail -c '{ echo fix; sleep 0.2; echo more; } | grep -q fix'
  assert "${STATUS}" == 141
}

test_seq_1000000_head_n_1_prints_141() {
  capture bash -c 'set -o pipefail; seq 1000000 | head -n 1; echo $?'
  assert "${STDOUT}" == "1
141"
}

# _pipe <reader>: writes a pipefail script whose if tests seq | <reader>,
# and prints its path.
_pipe() {
  proof::write "pipe-$RANDOM.sh" <<SH
#!/usr/bin/env bash
set -o pipefail
if seq 100000 | $1; then echo "passed"; fi
SH
}

# A row of the table: a reader that stops early, and its form that reads
# to the end.
test_the_reader_stops_early_and_its_other_form_reads_to_the_end() {
  local bad fixed
  bad="$(_pipe "$1")"
  fixed="$(_pipe "$2")"
  proof::reports pipefail-sigpipe "${bad}"
  proof::silent pipefail-sigpipe "${fixed}"
  capture bash -o pipefail -c "seq 100000 | $1"
  assert "${STATUS}" == 141
  capture bash -o pipefail -c "seq 100000 | $2"
  assert "${STATUS}" == 0
}
test::cases test_the_reader_stops_early_and_its_other_form_reads_to_the_end <<'EOF'
"grep -q 1"                        "grep 1 >/dev/null"
"grep --quiet 1"                   "grep -c 1"
"grep --silent 1"                  "grep 1 >/dev/null"
"grep -qE 1"                       "grep -E 1 >/dev/null"
"grep 1 -q"                        "grep 1 >/dev/null"
"grep -m 2 1"                      "grep 1 | sed -n 1,2p"
"grep --max-count 2 1"             "grep 1 | sed -n 1,2p"
"head -n 1"                        "sed -n 1p"
"head -1"                          "sed -n 1p"
"head"                             "sed -n 1,10p"
"head -n 3"                        "awk 'NR <= 3'"
"head -c 5"                        "{ head -c 5; cat >/dev/null; }"
"sed 5q"                           "sed -n 1,5p"
"sed -n '1p;q'"                    "sed -n 1p"
"sed '/^5\$/q'"                     "sed -n '1,/^5\$/p'"
"awk 'NR == 1 { print; exit }'"    "awk 'NR == 1'"
"awk 'BEGIN { exit }'"             "awk '/1/ && !n++'"
EOF

test_read_with_lastpipe_stops_after_one_line() {
  capture bash -c 'set -o pipefail; shopt -s lastpipe; seq 100000 | read -r line; echo "$? ${line}"'
  assert "${STDOUT}" == "141 1"
  capture bash -c 'set -o pipefail; line=$(seq 100000 | sed -n 1p); echo "$? ${line}"'
  assert "${STDOUT}" == "0 1"
}

# A reader the section does not report: it reads to the end, or fails on
# its own when it stops, and pipefail keeps its status, the rightmost.
test_the_reader_is_not_reported_and_the_pipeline_ends_with() {
  proof::silent pipefail-sigpipe "$(_pipe "$1")"
  capture bash -o pipefail -c "seq 100000 | $1"
  assert "${STATUS}" == "$2"
}
test::cases test_the_reader_is_not_reported_and_the_pipeline_ends_with <<'EOF'
"grep 1"                       0
"grep -c 1"                    0
"wc -l"                        0
"sort"                         0
"tail -n 1"                    0
"cut -c 1"                     0
"sed -n '\$p'"                 0
"sed '\$q'"                    0
"awk 'END { exit }'"           0
"head -n -5"                   0
"awk '{ exit 1 }'"             1
"sed q1"                       1
"cmp -s - /dev/null"           1
EOF

# A writer that writes little, before a reader that stops early: the
# pipeline passes, and is not reported.
test_the_writer_writes_little() {
  SCRIPT="$(proof::write "writer.sh" <<SH
#!/usr/bin/env bash
set -o pipefail
if $1; then echo "passed"; fi
SH
)"
  proof::silent pipefail-sigpipe "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" matches 'passed$'
}
test::cases test_the_writer_writes_little <<'EOF'
"echo usr | grep -q usr"
"printf '%s\n' a b | head -n 1"
"uname | grep -q ."
"seq 100000 | tail -n 20 | grep -q 9"
"echo \"\$PATH\" | tr ':' '\n' | grep -qx /usr/bin"
"seq 100000 >/dev/null | head -n 1"
"{ yes || true; } | head -n 1"
EOF

test_a_variable_larger_than_the_pipe_fails_but_not_in_a_here_string() {
  capture bash -o pipefail -c 'big=$(seq 100000); echo "${big}" | grep -q 1'
  assert "${STATUS}" == 141
  capture bash -o pipefail -c 'big=$(seq 100000); grep -q 1 <<<"${big}"'
  assert "${STATUS}" == 0
}

test_a_status_nobody_reads_does_not_stop_the_set_e_script() {
  SCRIPT="$(proof::write ignored.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
seq 100000 | grep -q 1 || true
f() { local first=$(seq 100000 | head -n 1); echo "local: ${first}"; }
f
echo "argument: $(seq 100000 | head -n 1)"
x=$(seq 100000 | head -n 1; echo last)
echo "not last: ${x}"
seq 100000 | head -n 1 >/dev/null &
wait
echo "end"
SH
)"
  proof::silent pipefail-sigpipe "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "local: 1
argument: 1
not last: 1
last
end"
}

test_a_statement_without_set_e_goes_on() {
  SCRIPT="$(proof::write no-e.sh <<'SH'
#!/usr/bin/env bash
set -o pipefail
seq 100000 | head -n 1 >/dev/null
echo "end"
SH
)"
  proof::silent pipefail-sigpipe "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "end"
}

test_the_last_command_of_a_script_gives_it_its_status() {
  SCRIPT="$(proof::write last.sh <<'SH'
#!/usr/bin/env bash
set -o pipefail
seq 100000 | head -n 1
SH
)"
  proof::reports pipefail-sigpipe "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 141
}

test_set_plus_o_pipefail_turns_it_off() {
  SCRIPT="$(proof::write off.sh <<'SH'
#!/usr/bin/env bash
set -eo pipefail
set +o pipefail
if seq 100000 | grep -q 1; then echo "found"; fi
SH
)"
  proof::silent pipefail-sigpipe "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "found"
}

test_a_writer_that_never_ends_only_stops_by_sigpipe() {
  capture bash -o pipefail -c 'yes | head -n 1'
  assert "${STATUS}" == 141
  # Read to the end, it would never end.
  capture timeout 0.5 bash -c 'yes | sed -n 1p'
  assert "${STATUS}" == 124
  SCRIPT="$(proof::write password.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
password=$({ tr -dc 'A-Za-z0-9' </dev/urandom || true; } | head -c 32)
echo "${#password}"
SH
)"
  proof::silent pipefail-sigpipe "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == 32
}
