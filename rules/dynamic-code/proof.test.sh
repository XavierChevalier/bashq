#!/usr/bin/env bash
# Proof of dynamic-code: eval and bash -c run the string they are given as
# code, so what a variable in it holds (a ;, a $( … ), a quote) is code too:
# a file name with a ; in it runs a command. The command in an array, or
# the value passed to bash -c as an argument, stays a value.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
src="$1"
cmd="ls -d $src"
eval "$cmd"
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
src="$1"
cmd=(ls -d -- "$src")
"${cmd[@]}"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_eval_of_a_built_string() {
  proof::reports dynamic-code "${BAD}"
  assert "${STDOUT}" contains "build.sh:4:1 warning eval runs a string built at run time as code: run the command itself, with its arguments in an array [dynamic-code]"
  proof::silent dynamic-code "${FIXED}"
}

test_bashq_reports_sh_c_with_an_expansion_through_sudo_and_env_too() {
  local line file
  for line in 'eval "$(ssh-agent -s)"' 'bash -c "cd $dir && make"' 'sudo sh -c "cd $dir && make"' 'env bash -c "cd $dir && make"'; do
    file="$(printf '#!/usr/bin/env bash\n%s\n' "${line}" | proof::write dyn.sh)"
    echo "line: ${line}"
    proof::reports dynamic-code "${file}"
  done
}

test_bashq_does_not_report_literal_strings() {
  proof::silent dynamic-code "$(proof::write literal.sh <<'SH'
#!/usr/bin/env bash
eval 'set -- a b'
bash -c 'echo "$1"' _ "$value"
sh -c 'cd "$1" && make' _ "$dir"
SH
)"
}

test_a_file_name_with_a_semicolon_is_a_command() {
  touch 'x; touch pwned'
  capture bash "${BAD}" 'x; touch pwned'
  assert pwned exists
}

test_a_command_substitution_in_the_value_runs() {
  capture bash "${BAD}" 'x$(touch pwned)'
  assert pwned exists
}

test_a_quote_in_the_value_breaks_the_code() {
  touch "it's"
  capture bash "${BAD}" "it's"
  assert "${STDERR}" contains "unexpected EOF while looking for matching"
  assert "${STATUS}" != 0
}

test_the_command_in_an_array_takes_the_name_as_a_value() {
  touch 'x; touch pwned' "it's"
  capture bash "${FIXED}" 'x; touch pwned'
  assert "${STDOUT}" == 'x; touch pwned'
  assert pwned !exists
  capture bash "${FIXED}" 'x$(touch pwned)'
  assert pwned !exists
  capture bash "${FIXED}" "it's"
  assert "${STDOUT}" == "it's"
}

test_bash_c_runs_what_the_variable_holds() {
  local dir='x; touch pwned'
  mkdir "${dir}"
  capture bash -c "cd ${dir} && pwd"
  assert pwned exists
  rm pwned
  capture env bash -c "cd ${dir} && pwd"
  assert pwned exists
}

test_values_passed_as_arguments_stay_values() {
  local dir='x; touch pwned'
  mkdir "${dir}"
  capture sh -c 'cd "$1" && pwd' _ "${dir}"
  assert "${STDOUT}" ends_with "/x; touch pwned"
  assert pwned !exists
  capture bash -c 'echo "$1"' _ '$(touch pwned)'
  assert "${STDOUT}" == '$(touch pwned)'
  assert pwned !exists
  capture bash -c 'eval "set -- a b"; echo "$#"'
  assert "${STDOUT}" == 2
}
