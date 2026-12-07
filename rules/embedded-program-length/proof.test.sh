#!/usr/bin/env bash
# Proof of embedded-program-length: the length is a convention (max 20
# lines), but the section gives a reason that is a behaviour: the program's
# quoting mixes with the shell's. The cases check that bashq reports the
# 33-line awk program and not its fix, the programs the section lists and
# not those read from a file or a module; that an apostrophe in a
# single-quoted awk program breaks the script, not the program in a file;
# and that the fix finds its awk file from any directory.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _awk_body prints the awk program of the page: the count, sum, mean, min,
# max and median of column 1, in 31 lines.
_awk_body() {
  cat <<'AWK'
# The count, sum, mean, min, max and median of column 1.
{
  v = $1 + 0
  values[++n] = v
  sum += v
  if (n == 1 || v < min) min = v
  if (n == 1 || v > max) max = v
}
END {
  if (n == 0) {
    print "no values"
    exit 1
  }
  # an insertion sort, for the median
  for (i = 2; i <= n; i++) {
    x = values[i]
    for (j = i - 1; j >= 1 && values[j] > x; j--)
      values[j + 1] = values[j]
    values[j + 1] = x
  }
  if (n % 2)
    median = values[(n + 1) / 2]
  else
    median = (values[n / 2] + values[n / 2 + 1]) / 2
  printf "count  %d\n", n
  printf "sum    %g\n", sum
  printf "mean   %g\n", sum / n
  printf "min    %g\n", min
  printf "max    %g\n", max
  printf "median %g\n", median
}
AWK
}

# STATS is what the program prints for 3, 30 and 7.
STATS="$(printf '%s\n' "count  3" "sum    40" "mean   13.3333" "min    3" "max    30" "median 7")"

# _program <n> prints the n lines of a program: a first line, n-2 lines,
# and a last line (bashq counts lines, not what they say).
_program() {
  local k
  echo "# first"
  for k in $(seq $(($1 - 2))); do
    echo "# step ${k}"
  done
  echo "# last"
}

before_each() {
  BAD="$(
    {
      printf '%s\n' '#!/usr/bin/env bash' '# Prints statistics of a column of numbers.'
      printf "awk '\n"
      _awk_body
      printf "' \"\$1\"\n"
    } | proof::write stats.sh
  )"
  FIXED="$(proof::write fixed/stats.sh <<'SH'
#!/usr/bin/env bash
# Prints statistics of a column of numbers.
awk -f "$(dirname "${BASH_SOURCE[0]}")/stats.awk" "$1"
SH
)"
  _awk_body >"${FIXED%/*}/stats.awk"
  cd "$(test::tmp_dir)"
  printf '%s\n' 3 30 7 >numbers.txt
}

test_bashq_reports_the_33_line_awk_program() {
  proof::reports embedded-program-length "${BAD}"
  assert "${STDOUT}" contains "stats.sh:3:1 warning awk program is 33 lines long: move it to a file of its own (max 20) [embedded-program-length]"
  proof::silent embedded-program-length "${FIXED}"
}

test_bashq_reports_the_programs_of_the_listed_commands() {
  local file p
  p="$(_program 22)"
  file="$(proof::write all.sh <<SH
#!/usr/bin/env bash
gawk '${p}' a
sed -e '${p}' a
jq '${p}' a.json
perl -e '${p}'
python3 -c '${p}'
ruby -e '${p}'
node -e '${p}'
php -r '${p}'
python3 - <<'PY'
${p}
PY
SH
)"
  proof::reports embedded-program-length "${file}"
  assert "$(grep -c 'program is 22 lines long' <<<"${STDOUT}")" == 9
}

test_a_program_read_from_a_file_or_a_module_is_not_reported() {
  local file p
  p="$(_program 25)"
  file="$(proof::write files.sh <<SH
#!/usr/bin/env bash
awk -f prog.awk a
jq -f filter.jq a.json
python3 tool.py <<'DATA'
${p}
DATA
python3 -m json.tool <<'JSON'
${p}
JSON
SH
)"
  proof::silent embedded-program-length "${file}"
}

test_an_apostrophe_in_a_quoted_awk_program_breaks_the_script() {
  local file
  file="$(proof::write quote.sh <<'SH'
#!/usr/bin/env bash
awk 'BEGIN { print "don't" }'
SH
)"
  capture bash "${file}"
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "unexpected EOF while looking for matching"
  assert "${STDOUT}" empty
}

test_the_same_program_in_a_file_prints_the_apostrophe() {
  printf '%s\n' 'BEGIN { print "don'"'"'t" }' >quote.awk
  capture awk -f quote.awk
  assert "${STDOUT}" == "don't"
}

test_the_script_prints_the_statistics() {
  capture bash "${BAD}" numbers.txt
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "${STATS}"
}

test_an_apostrophe_in_a_comment_of_the_program_breaks_the_script() {
  sed "s/for the median/for the median, if there's one/" "${BAD}" >broken.sh
  capture bash broken.sh numbers.txt
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "syntax error"
  assert "${STDOUT}" !contains "count"
}

test_the_fix_prints_what_the_script_printed() {
  capture bash "${FIXED}" numbers.txt
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "${STATS}"
}

test_the_fix_finds_its_awk_file_from_another_directory() {
  mkdir elsewhere
  cd elsewhere
  capture bash "${FIXED}" ../numbers.txt
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "${STATS}"
}

test_in_the_awk_file_the_apostrophe_is_only_a_character() {
  sed -i "s/for the median/for the median, if there's one/" "${FIXED%/*}/stats.awk"
  capture bash "${FIXED}" numbers.txt
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "${STATS}"
}

# _check_max3 <path> runs bashq on the path with only the rule on and a max
# of 3 lines.
_check_max3() {
  capture "${BASHQ}" check --shellcheck never --no-baseline \
    --rule embedded-program-length --max embedded-program-length=3 -- "$1"
}

test_with_a_max_of_3_each_listed_command_is_reported_on_4_lines() {
  local file line
  file="$(proof::write all.sh <<'SH'
#!/usr/bin/env bash
gawk '# 1
# 2
# 3
# 4' a
sed -e '# 1
# 2
# 3
# 4' a
jq '# 1
# 2
# 3
# 4' a.json
perl -e '# 1
# 2
# 3
# 4'
python3 -c '# 1
# 2
# 3
# 4'
ruby -e '# 1
# 2
# 3
# 4'
node -e '// 1
// 2
// 3
// 4'
php -r '// 1
// 2
// 3
// 4'
python3 - <<'PY'
# 1
# 2
# 3
# 4
PY
SH
)"
  _check_max3 "${file}"
  for line in 2:1:awk 6:1:sed 10:1:jq 14:1:perl 18:1:python 22:1:ruby 26:1:node 30:1:php 34:1:python; do
    assert "${STDOUT}" contains "all.sh:${line%:*} warning ${line##*:} program is 4 lines long: move it to a file of its own (max 3) [embedded-program-length]"
  done
  assert "$(grep -c '\[embedded-program-length\]' <<<"${STDOUT}")" == 9
}

test_with_a_max_of_3_programs_read_from_files_are_not_reported() {
  local file
  file="$(proof::write files.sh <<'SH'
#!/usr/bin/env bash
awk -f prog.awk a
jq -f filter.jq a.json
python3 tool.py <<'DATA'
1
2
3
4
DATA
python3 -m json.tool <<'JSON'
{
  "a": 1,
  "b": 2
}
JSON
SH
)"
  _check_max3 "${file}"
  assert "${STDOUT}" !contains "[embedded-program-length]"
}
