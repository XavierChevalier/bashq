#!/usr/bin/env bash
# Proof of line-length: no claim about how bash behaves but the fix's, that
# a command broken at its arguments with \ runs as on one line. The other
# cases check the width of its page and docs/metrics.md (characters,
# not bytes; a tab is 1; the \r of CRLF does not count; comments, strings
# and heredocs count), the exclude setting, and the baseline count.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _repeat <char> <n>
#   Prints <char> <n> times.
_repeat() {
  local out="" i
  for ((i = 0; i < $2; i++)); do out+="$1"; done
  printf '%s' "${out}"
}

before_each() {
  cd "$(test::tmp_dir)"
  # 117 characters on line 3.
  cat >deploy.sh <<'SH'
#!/usr/bin/env bash
deploy() {
  rsync --archive --compress --delete --exclude .git --exclude node_modules ./build/ "$1:/srv/app/releases/$2/public"
}
SH
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
deploy() {
  rsync --archive --compress --delete \
    --exclude .git --exclude node_modules \
    ./build/ "$1:/srv/app/releases/$2/public"
}
SH
}

test_bashq_reports_the_line_at_column_101() {
  assert "$(sed -n 3p deploy.sh | awk '{ print length($0) }')" == 117
  proof::reports line-length deploy.sh
  assert "${STDOUT}" contains "deploy.sh:3:101 warning line is 117 characters long (max 100) [line-length]"
  proof::silent line-length fixed.sh
}

test_the_broken_command_runs_with_the_same_arguments() {
  mkdir bin
  printf '#!/usr/bin/env bash\nprintf "<%%s>" "$@"\n' >bin/rsync
  chmod +x bin/rsync
  capture env PATH="${PWD}/bin:${PATH}" bash -c 'source deploy.sh; deploy web1 1.2'
  local long="${STDOUT}"
  assert "${long}" == "<--archive><--compress><--delete><--exclude><.git><--exclude><node_modules><./build/><web1:/srv/app/releases/1.2/public>"
  capture env PATH="${PWD}/bin:${PATH}" bash -c 'source fixed.sh; deploy web1 1.2'
  assert "${STDOUT}" == "${long}"
}

test_100_characters_pass_and_101_are_reported() {
  printf 'echo "%s"\n' "$(_repeat a 93)" >at.sh
  proof::silent line-length at.sh
  printf 'echo "%s"\n' "$(_repeat a 94)" >over.sh
  proof::reports line-length over.sh
  assert "${STDOUT}" contains "over.sh:1:101 warning line is 101 characters long (max 100)"
}

test_the_width_is_in_characters_not_bytes() {
  # 100 characters, 193 bytes and a line feed.
  printf 'echo "%s"\n' "$(_repeat é 93)" >accents.sh
  assert "$(wc -c <accents.sh)" -eq 194
  proof::silent line-length accents.sh
}

test_a_tab_counts_1() {
  printf '\techo "%s"\n' "$(_repeat a 92)" >tab.sh
  proof::silent line-length tab.sh
  printf '\techo "%s"\n' "$(_repeat a 93)" >tab2.sh
  proof::reports line-length tab2.sh
  assert "${STDOUT}" contains "tab2.sh:1:101 warning line is 101 characters long (max 100)"
}

test_the_carriage_return_of_crlf_does_not_count() {
  printf 'echo "%s"\r\n' "$(_repeat a 93)" >crlf.sh
  proof::silent line-length crlf.sh
}

test_comments_strings_and_heredoc_bodies_count() {
  {
    echo "# $(_repeat c 99)"
    echo "msg='$(_repeat s 95)'"
    echo 'cat <<EOF'
    _repeat h 101
    echo
    echo 'EOF'
  } >text.sh
  proof::reports line-length text.sh
  assert "${STDOUT}" contains "text.sh:1:101 warning line is 101 characters long"
  assert "${STDOUT}" contains "text.sh:2:101 warning line is 101 characters long"
  assert "${STDOUT}" contains "text.sh:4:101 warning line is 101 characters long"
}

test_each_long_line_is_a_finding_of_its_function() {
  {
    echo 'f() {'
    echo "  echo $(_repeat a 100)"
    echo "  echo $(_repeat b 100)"
    echo '}'
    echo "echo $(_repeat c 100)"
  } >two.sh
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule line-length --format json -- two.sh
  assert "$(grep -c '"rule": "line-length"' <<<"${STDOUT}")" == 3
  assert "$(grep '"function"' <<<"${STDOUT}" | tr -d ' ,')" == $'"function":"f"\n"function":"f"\n"function":"(toplevel)"'
}

test_the_exclude_of_the_page_skips_the_paths() {
  mkdir templates
  echo "echo $(_repeat a 100)" >templates/page.sh
  echo "echo $(_repeat a 100)" >app.generated.sh
  echo "echo $(_repeat a 100)" >app.sh
  cat >.bashq.yaml <<'YAML'
rules:
  line-length:
    exclude: ["templates", "*.generated.sh"]
YAML
  proof::check line-length .
  assert "${STDOUT}" contains "app.sh:1:101 warning line is 105 characters long (max 100)"
  assert "${STDOUT}" !contains "templates/page.sh"
  assert "${STDOUT}" !contains "app.generated.sh"
}

test_the_baseline_counts_the_long_lines_of_a_function() {
  {
    echo 'f() {'
    echo "  echo $(_repeat a 110)"
    echo "  echo $(_repeat b 100)"
    echo '}'
  } >lib.sh
  capture "${BASHQ}" baseline --shellcheck never --baseline base.tsv --rule line-length -- lib.sh
  assert "${STATUS}" == 0
  assert base.tsv has $'line-length\tlib.sh\tf\t2'
  # A third long line, narrower than the widest, fails.
  {
    echo 'f() {'
    echo "  echo $(_repeat a 110)"
    echo "  echo $(_repeat b 100)"
    echo "  echo $(_repeat c 96)"
    echo '}'
  } >lib.sh
  capture "${BASHQ}" check --shellcheck never --baseline base.tsv --rule line-length -- lib.sh
  assert "${STATUS}" == 1
  # Every long line of the function is listed.
  assert "${STDOUT}" contains "lib.sh:2:101 warning line is 117 characters long (max 100) (baseline allows 2) [line-length]"
  assert "${STDOUT}" contains "lib.sh:3:101 warning line is 107 characters long (max 100) (baseline allows 2) [line-length]"
  assert "${STDOUT}" contains "lib.sh:4:101 warning line is 103 characters long (max 100) (baseline allows 2) [line-length]"
  # One long line fixed: the row is stale.
  {
    echo 'f() {'
    echo "  echo $(_repeat a 110)"
    echo "  echo b"
    echo '}'
  } >lib.sh
  capture "${BASHQ}" check --shellcheck never --baseline base.tsv --rule line-length -- lib.sh
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "lib.sh:2 error f: baseline tolerates line-length at 2, the code is now at 1"
  assert "${STDOUT}" contains "[baseline-stale]"
}
