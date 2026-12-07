#!/usr/bin/env bash
# Proof of commented-code. No claim about how bash behaves beyond two: a
# commented line never runs, and most English sentences are valid bash,
# which is why the rule needs more than "it parses". The rest is a
# convention: the cases check that bashq reports each kind of code the
# section lists, not the prose, once per block.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write cleanup.sh <<'SH'
#!/usr/bin/env bash
dir="$1"
# Removes the build directory.
# rm -rf "$dir"
echo "cleaned ${dir}"
SH
)"
  FIXED="$(proof::write fixed/cleanup.sh <<'SH'
#!/usr/bin/env bash
dir="$1"
# Removes the build directory.
rm -rf "$dir"
echo "cleaned ${dir}"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_commented_out_code() {
  proof::reports commented-code "${BAD}"
  assert "${STDOUT}" contains "cleanup.sh:4 warning commented-out code: delete it, version control keeps it [commented-code]"
  proof::silent commented-code "${FIXED}"
}

test_the_commented_out_code_does_not_run() {
  mkdir build
  capture bash "${BAD}" build
  assert "${STDOUT}" == "cleaned build"
  assert build is_dir
  capture bash "${FIXED}" build
  assert "${STDOUT}" == "cleaned build"
  assert build !exists
}

test_most_english_sentences_are_valid_bash() {
  local sentence
  for sentence in 'cd into the build directory' 'remove the old archives first' 'see the manual for details'; do
    echo "sentence: ${sentence}"
    capture bash -n -c "${sentence}"
    assert "${STATUS}" == 0
  done
}

# A comment the section lists as code: bashq reports it.
test_bashq_reports_the_code() {
  proof::reports commented-code "$(printf '#!/usr/bin/env bash\nmain() { :; }\n%s\nmain\n' "$1" | proof::write code.sh)"
}
test::cases test_bashq_reports_the_code <<'EOF'
"# retries=3"
"# export PATH=/opt/bin:\$PATH"
"# if [[ -n \$x ]]; then"
"# for f in *; do"
"# [[ -f \$f ]] || exit"
"# old_main() {"
"# fi"
"# done"
"# cat file | sort"
"# make && make install"
"# rm -rf \"\$dir\""
"# echo \"\$x\""
"# main --dry-run"
EOF

# A comment the section lists as prose: bashq does not report it.
test_bashq_does_not_report_the_prose() {
  proof::silent commented-code "$(printf '#!/usr/bin/env bash\nmain() { :; }\n%s\nmain\n' "$1" | proof::write prose.sh)"
}
test::cases test_bashq_does_not_report_the_prose <<'EOF'
"# Removes the build directory."
"# deploy.sh [-n] <version> <host>..."
"# (see the manual)"
"# name | size | owner"
"# cd into the build directory"
"# shellcheck disable=SC2086"
"# vim: set ft=sh:"
"# Example: deploy.sh -n 1.2 web1"
"echo done # rm -rf \"\$dir\""
EOF

test_a_block_is_reported_once_on_its_first_line_of_code() {
  proof::check commented-code "$(proof::write block.sh <<'SH'
#!/usr/bin/env bash
echo start
# The old way:
# for f in *.log; do
#   rm -f "$f"
# done
echo end
SH
)"
  assert "${STDOUT}" contains "block.sh:4 warning commented-out code"
  assert "$(grep -c '\[commented-code\]' <<<"${STDOUT}")" == 1
}

test_version_control_keeps_the_deleted_code() {
  proof::requires git
  # Neither the system's nor the user's configuration (signing, hooks…).
  export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
  cp "${FIXED}" cleanup.sh
  git init -q .
  git -c user.name=proof -c user.email=proof@example.com add cleanup.sh
  git -c user.name=proof -c user.email=proof@example.com commit -qm "cleanup"
  sed -i.bak '/^rm -rf/d' cleanup.sh
  git -c user.name=proof -c user.email=proof@example.com commit -qam "drop the rm"
  assert cleanup.sh !has 'rm -rf "$dir"'
  assert "$(git show HEAD~1:cleanup.sh)" contains 'rm -rf "$dir"'
}
