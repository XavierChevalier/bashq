#!/usr/bin/env bash
# Proof of substitution-depth. No claim about how bash behaves: the rule
# measures a depth (max 2). The cases check that bashq reports the
# section's example 3 deep and not its fix, the section's claims about what
# counts (backticks, process substitutions, side by side), and that the
# named results give the same directory.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write setup.sh <<'SH'
#!/usr/bin/env bash
root=$(dirname $(cd $(dirname "$1") && pwd))
echo "${root}"
SH
)"
  FIXED="$(proof::write fixed/setup.sh <<'SH'
#!/usr/bin/env bash
dir="$(dirname "$1")"
dir="$(cd "${dir}" && pwd -P)"
root="$(dirname "${dir}")"
echo "${root}"
SH
)"
}

test_bashq_reports_the_example_3_deep() {
  proof::reports substitution-depth "${BAD}"
  assert "${STDOUT}" contains "setup.sh:2:6 warning command substitutions nested 3 deep: give the inner results a name (max 2) [substitution-depth]"
  proof::silent substitution-depth "${FIXED}"
}

test_backticks_and_process_substitutions_count_like_dollar_parens() {
  local file
  file="$(proof::write other.sh <<'SH'
#!/usr/bin/env bash
a=$(dirname `cd \`dirname "$1"\` && pwd`)
diff <(sort <(cut -d: -f1 <(cat /etc/passwd))) /dev/null
echo "${a}"
SH
)"
  proof::reports substitution-depth "${file}"
  assert "$(grep -c 'nested 3 deep' <<<"${STDOUT}")" == 2
}

test_the_finding_is_on_the_outermost_substitution() {
  local file
  file="$(proof::write other.sh <<'SH'
#!/usr/bin/env bash
a=$(dirname `cd \`dirname "$1"\` && pwd`)
diff <(sort <(cut -d: -f1 <(cat /etc/passwd))) /dev/null
echo "${a}"
SH
)"
  proof::reports substitution-depth "${file}"
  assert "${STDOUT}" contains "other.sh:2:3 warning command substitutions nested 3 deep"
  assert "${STDOUT}" contains "other.sh:3:6 warning command substitutions nested 3 deep"
}

test_substitutions_side_by_side_do_not_add_up() {
  local file
  file="$(proof::write side.sh <<'SH'
#!/usr/bin/env bash
echo "$(basename "$(pwd)") $(dirname "$(pwd)") $(date "+$(echo %Y)")"
SH
)"
  proof::silent substitution-depth "${file}"
}

test_the_named_results_give_the_same_directory() {
  local work
  work="$(cd "$(test::tmp_dir)" && pwd -P)"
  mkdir -p "${work}/project/bin"
  touch "${work}/project/bin/tool"
  capture bash "${BAD}" "${work}/project/bin/tool"
  assert "${STDOUT}" == "${work}/project"
  assert "$(bash "${FIXED}" "${work}/project/bin/tool")" == "${STDOUT}"
}
