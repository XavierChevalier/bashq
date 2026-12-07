#!/usr/bin/env bash
# Proof of heredoc-length: no claim about how bash behaves but the fix's,
# that a template file filled with sed prints what the heredoc printed. The
# other cases check the length of its page: the body, over 50 lines, on
# the <<; not a heredoc an interpreter reads, not a here-string.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _body <lines>
#   Prints <lines> lines of a page that use ${name}.
_body() {
  local i
  for ((i = 1; i <= $1; i++)); do echo "<p>line ${i} for \${name}</p>"; done
}

before_each() {
  cd "$(test::tmp_dir)"
  {
    echo '#!/usr/bin/env bash'
    echo 'name=$1'
    echo 'page=$(cat <<EOF'
    _body 80
    echo 'EOF'
    echo ')'
    echo 'printf "%s\n" "${page}"'
  } >render.sh
  _body 80 >page.html.tmpl
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
name=$1
sed "s/\${name}/${name}/g" "$(dirname "${BASH_SOURCE[0]}")/page.html.tmpl"
SH
}

test_bashq_reports_80_lines_on_the_heredoc() {
  proof::reports heredoc-length render.sh
  assert "${STDOUT}" contains "render.sh:3:12 warning heredoc is 80 lines long: move it to a template file (max 50) [heredoc-length]"
  proof::silent heredoc-length fixed.sh
}

test_the_template_prints_what_the_heredoc_printed() {
  capture bash render.sh world
  local heredoc="${STDOUT}"
  assert "${heredoc}" starts_with "<p>line 1 for world</p>"
  assert "${heredoc}" ends_with $'\n<p>line 80 for world</p>'
  capture bash fixed.sh world
  assert "${STDOUT}" == "${heredoc}"
}

test_50_lines_pass_and_51_are_reported() {
  { echo 'cat <<EOF'; _body 50; echo 'EOF'; } >at.sh
  proof::silent heredoc-length at.sh
  { echo 'cat <<-EOF'; _body 51; printf '\tEOF\n'; } >over.sh
  proof::reports heredoc-length over.sh
  assert "${STDOUT}" contains "over.sh:1:5 warning heredoc is 51 lines long: move it to a template file (max 50)"
}

test_a_heredoc_an_interpreter_reads_is_not_this_rules() {
  {
    echo "python3 <<'PY'"
    for i in {1..60}; do echo "print(${i})"; done
    echo 'PY'
  } >program.sh
  proof::silent heredoc-length program.sh
  # It is embedded-program-length's.
  proof::reports embedded-program-length program.sh
}

test_a_here_string_is_not_a_heredoc() {
  {
    printf 'cat <<<"'
    _body 60
    echo '"'
  } >string.sh
  proof::silent heredoc-length string.sh
}
