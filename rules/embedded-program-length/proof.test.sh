#!/usr/bin/env bash
# Proof of embedded-program-length: the length is a convention (max 20
# lines), but the section gives a reason that is a behaviour: the program's
# quoting mixes with the shell's. The cases check that bashq reports the
# 34-line awk program and not its fix, the programs the section lists and
# not those read from a file or a module; that an apostrophe in a
# single-quoted awk program breaks the script, not the program in a file;
# and that the fix finds its awk file from any directory.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _awk_body prints a 32-line awk program: counts, sums, and how many
# values reach each of 1 to 29.
_awk_body() {
  local k
  echo '{ n++; sum += $1 }'
  for k in $(seq 29); do
    echo "\$1 >= ${k} { at_least[${k}]++ }"
  done
  echo 'END { for (k = 1; k <= 29; k++) reached += at_least[k]'
  echo '      printf "n=%d sum=%d reached=%d\n", n, sum, reached }'
}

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

test_bashq_reports_the_34_line_awk_program() {
  proof::reports embedded-program-length "${BAD}"
  assert "${STDOUT}" contains "stats.sh:3:1 warning awk program is 34 lines long: move it to a file of its own (max 20) [embedded-program-length]"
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

test_the_fix_finds_its_awk_file_from_another_directory() {
  capture bash "${BAD}" numbers.txt
  assert "${STDOUT}" == "n=3 sum=40 reached=39"
  local expected="${STDOUT}"
  mkdir elsewhere
  cd elsewhere
  capture bash "${FIXED}" ../numbers.txt
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "${expected}"
}
