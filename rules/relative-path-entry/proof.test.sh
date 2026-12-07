#!/usr/bin/env bash
# Proof of relative-path-entry: an empty or relative entry of PATH makes
# bash look up commands in the current directory, so whoever controls that
# directory picks the program the script runs. A quoted "~/bin" stays in
# the value as is: bash expands it when it looks a command up, but env,
# xargs, sh and bash --posix read it as a directory named ~ under the
# current one. An unquoted ~/bin, even after a colon, is the home.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write project/env.sh <<'SH'
#!/usr/bin/env bash
# Runs the deploy tool of the project.
export PATH="./tools:${PATH}"
deploy
SH
)"
  FIXED="$(proof::write fixed/project/env.sh <<'SH'
#!/usr/bin/env bash
# Runs the deploy tool of the project.
export PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/tools:${PATH}"
deploy
SH
)"
  _tool "${BAD%/*}/tools/deploy" "the project's deploy"
  _tool "${FIXED%/*}/tools/deploy" "the project's deploy"
  # The directory the script is run from, where someone left a tools/.
  ELSEWHERE="$(test::tmp_dir)"
  _tool "${ELSEWHERE}/tools/deploy" "planted"
  _tool "${ELSEWHERE}/hello" "planted"
  cd "${ELSEWHERE}"
}

# _tool <path> <text>: an executable that prints <text>.
_tool() {
  mkdir -p "${1%/*}"
  printf '#!/bin/sh\necho "%s"\n' "$2" >"$1"
  chmod +x "$1"
}

test_bashq_reports_the_relative_entry() {
  proof::reports relative-path-entry "${BAD}"
  assert "${STDOUT}" contains "env.sh:3:8 warning PATH has the relative entry ./tools: commands are looked up in the current directory"
  proof::silent relative-path-entry "${FIXED}"
}

test_bashq_reports_empty_entries_and_every_kind_of_assignment() {
  local code file
  for code in 'PATH=:/usr/bin' 'PATH="$PATH:"' 'PATH=/usr/bin::/bin' 'PATH="~/bin:$PATH"' \
    'local PATH=bin' 'PATH+=:.' 'PATH=./bin make'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::reports relative-path-entry "${file}"
  done
  for code in 'PATH+=:/opt/bin' 'PATH=~/bin:/usr/bin' 'PATH=/usr/bin:~/bin' 'PATH="$HOME/bin:$PATH"' 'MANPATH=.:/usr/share/man'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::silent relative-path-entry "${file}"
  done
}

test_bashq_names_the_empty_or_relative_entry_it_reports() {
  local file
  # shellcheck disable=SC2016 # the $PATH are the script's
  file="$(proof::write paths.sh <<'SH'
PATH=:/usr/bin
PATH="$PATH:"
PATH=/usr/bin::/bin
PATH="~/bin:$PATH"
f() { local PATH=bin; }
PATH+=:.
PATH=./bin make
SH
)"
  proof::reports relative-path-entry "${file}"
  assert "${STDOUT}" contains "paths.sh:1:1 warning PATH has an empty entry"
  assert "${STDOUT}" contains "paths.sh:2:1 warning PATH has an empty entry"
  assert "${STDOUT}" contains "paths.sh:3:1 warning PATH has an empty entry"
  assert "${STDOUT}" contains "paths.sh:4:1 warning PATH has the relative entry ~/bin:"
  assert "${STDOUT}" contains "paths.sh:5:13 warning PATH has the relative entry bin:"
  assert "${STDOUT}" contains "paths.sh:6:1 warning PATH has the relative entry .:"
  assert "${STDOUT}" contains "paths.sh:7:1 warning PATH has the relative entry ./bin:"
}

test_the_relative_entry_runs_the_tool_of_the_current_directory() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "planted"
}

test_the_entry_anchored_to_the_script_runs_its_own_tool() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "the project's deploy"
}

test_an_empty_entry_looks_up_commands_in_the_current_directory() {
  local path
  for path in :/usr/bin:/bin /usr/bin:/bin: /usr/bin::/bin; do
    capture env PATH="${path}" /bin/bash -c hello
    echo "PATH=${path}"
    assert "${STDOUT}" == "planted"
  done
  capture env PATH=/usr/bin:/bin /bin/bash -c hello
  assert "${STATUS}" == 127
}

test_a_quoted_tilde_is_left_as_is_in_the_value() {
  # shellcheck disable=SC2016 # expanded by the inner bash
  capture env HOME=/home/someone /bin/bash -c 'PATH="~/bin:/usr/bin:/bin"; echo "$PATH"'
  assert "${STDOUT}" == "~/bin:/usr/bin:/bin"
}

test_bash_expands_a_quoted_tilde_at_lookup_but_other_programs_read_it_relative() {
  _tool "${ELSEWHERE}/~/bin/hello" "planted under a directory named ~"
  _tool "${ELSEWHERE}/home/bin/hello" "the home's hello"
  local run
  for run in hello 'env hello' 'xargs hello </dev/null' 'sh -c hello'; do
    capture env HOME="${ELSEWHERE}/home" /bin/bash -c "PATH='~/bin:/usr/bin:/bin'; ${run}"
    echo "run: ${run}"
    if [[ ${run} == hello ]]; then
      assert "${STDOUT}" == "the home's hello"
    else
      assert "${STDOUT}" == "planted under a directory named ~"
    fi
  done
  capture env HOME="${ELSEWHERE}/home" /bin/bash --posix -c "PATH='~/bin:/usr/bin:/bin'; hello"
  assert "${STDOUT}" == "planted under a directory named ~"
}

test_an_unquoted_tilde_is_the_home_even_after_a_colon() {
  # shellcheck disable=SC2016 # expanded by the inner bash
  capture env HOME=/home/someone /bin/bash -c 'PATH=/usr/bin:~/bin; echo "$PATH"'
  assert "${STDOUT}" == "/usr/bin:/home/someone/bin"
}

test_the_leading_colon_of_an_append_only_separates_the_entry() {
  # shellcheck disable=SC2016 # expanded by the inner bash
  capture /bin/bash -c 'PATH=/usr/bin; PATH+=:/opt/bin; echo "$PATH"'
  assert "${STDOUT}" == "/usr/bin:/opt/bin"
}
