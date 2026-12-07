#!/usr/bin/env bash
# Proof of braced-variables: without braces, "$name_backup" expands the
# variable name_backup, not $name followed by _backup; "${name}_backup" does
# what it says. Arithmetic reads variables without $, and single quotes and
# quoted heredocs expand nothing, which is why they are not reported.
# Not run: the count of findings on 158 system scripts that the section
# gives for the default (off), which needs those scripts.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
name="$1"
echo "$name_backup"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
name="$1"
echo "${name}_backup"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_expansion_without_braces() {
  proof::reports braced-variables "${BAD}"
  assert "${STDOUT}" contains "backup.sh:3:7 note \$name_backup has no braces: write \${name_backup} [braced-variables]"
  proof::silent braced-variables "${FIXED}"
}

test_the_rule_is_off_by_default_and_turned_on_in_the_configuration() {
  capture "${BASHQ}" check --shellcheck never --no-baseline -- "${BAD}"
  assert "${STDOUT}" !contains "[braced-variables]"
  printf 'rules:\n  braced-variables: {enabled: true}\n' >on.yaml
  capture "${BASHQ}" check --config on.yaml --shellcheck never --no-baseline -- "${BAD}"
  assert "${STDOUT}" contains "[braced-variables]"
}

test_one_finding_per_line_at_its_first_unbraced_expansion() {
  local script
  script="$(proof::write two.sh <<'SH'
#!/usr/bin/env bash
cp "$src" "$dst"
SH
)"
  proof::check braced-variables "${script}"
  assert "${STDOUT}" contains "two.sh:2:5 note \$src has no braces"
  assert "${STDOUT}" !contains "\$dst"
}

test_special_parameters_arithmetic_and_text_are_not_reported() {
  local script
  script="$(proof::write exempt.sh <<'SH'
#!/usr/bin/env bash
echo "$1" "$@" "$*" "$#" "$?" "$$" "$!" "$0" "$-"
echo "$(( n + 1 ))" "$(( $n + 1 ))"
(( i > 0 ))
let 'j = i + 1'
for (( k = 0; k < n; k++ )); do :; done
echo '$name'
cat <<'EOF'
$name
EOF
SH
)"
  proof::silent braced-variables "${script}"
}

test_without_braces_bash_expands_another_variable() {
  capture bash "${BAD}" db
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
  capture bash -u "${BAD}" db
  assert "${STDERR}" contains "name_backup: unbound variable"
}

test_with_braces_the_suffix_follows_the_value() {
  capture bash "${FIXED}" db
  assert "${STDOUT}" == "db_backup"
}

test_arithmetic_reads_variables_without_dollar() {
  capture bash -c 'n=4; echo "$(( n + 1 ))"; (( n > 3 )) && echo more'
  assert "${STDOUT}" == $'5\nmore'
}

test_single_quotes_and_quoted_heredocs_expand_nothing() {
  capture bash -c $'name=db\necho \'$name\'\ncat <<\'EOF\'\n$name\nEOF'
  assert "${STDOUT}" == $'$name\n$name'
}

test_under_set_u_the_script_stops() {
  capture bash -u "${BAD}" db
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

test_one_line_with_two_unbraced_expansions_is_one_finding() {
  proof::check braced-variables "$(printf '#!/usr/bin/env bash\ncp "$src" "$dst"\n' | proof::write two.sh)"
  assert "$(grep -c '\[braced-variables\]' <<<"${STDOUT}")" -eq 1
}
