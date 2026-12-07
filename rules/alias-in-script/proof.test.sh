#!/usr/bin/env bash
# Proof of alias-in-script: a script does not expand aliases unless
# expand_aliases is set; with it, an alias is expanded when a line is read,
# so not on the line that defines it nor in a function read before it; and
# an alias takes no arguments: they are only appended to its text. A
# function has none of these limits.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
alias ll='ls -l'
ll "$1"
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
ll() { ls -l "$@"; }
ll "$1"
SH
)"
  cd "$(test::tmp_dir)"
  mkdir dist
  touch dist/app.tgz
}

test_bashq_reports_the_alias() {
  proof::reports alias-in-script "${BAD}"
  assert "${STDOUT}" contains "build.sh:2:1 warning alias ll: a script does not expand aliases by default; define a function [alias-in-script]"
  proof::silent alias-in-script "${FIXED}"
}

test_listing_printing_and_removing_aliases_are_not_reported() {
  proof::silent alias-in-script "$(printf '#!/usr/bin/env bash\nalias\nalias ll\nunalias ll\n' | proof::write list.sh)"
}

test_alias_alone_lists_them_and_alias_name_prints_one() {
  capture bash -c "alias ll='ls -l' la='ls -a'; alias"
  assert "${STDOUT}" == $'alias la=\'ls -a\'\nalias ll=\'ls -l\''
  capture bash -c "alias ll='ls -l' la='ls -a'; alias ll"
  assert "${STDOUT}" == "alias ll='ls -l'"
}

test_a_script_does_not_expand_the_alias() {
  capture bash "${BAD}" dist
  assert "${STATUS}" == 127
  assert "${STDERR}" contains "ll: command not found"
}

test_the_function_runs() {
  capture bash "${FIXED}" dist
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "app.tgz"
}

test_expand_aliases_makes_the_script_expand_it() {
  capture bash -c $'shopt -s expand_aliases\nalias ll=\'ls -l\'\nll dist'
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "app.tgz"
}

test_the_alias_is_expanded_when_the_line_is_read() {
  # Defined and used on one line: the line was read before the alias existed.
  capture bash -c $'shopt -s expand_aliases\nalias ll=\'ls -l\'; ll dist'
  assert "${STATUS}" == 127
  assert "${STDERR}" contains "ll: command not found"
  # A function read before the alias is defined keeps the plain name.
  capture bash -c $'shopt -s expand_aliases\nlist() { ll dist; }\nalias ll=\'ls -l\'\nlist'
  assert "${STATUS}" == 127
  assert "${STDERR}" contains "ll: command not found"
}

test_the_alias_takes_no_arguments() {
  capture bash -c $'shopt -s expand_aliases\nalias greet=\'echo "hello, $1!"\'\ngreet world'
  assert "${STDOUT}" == "hello, ! world"
  capture bash -c $'greet() { echo "hello, $1!"; }\ngreet world'
  assert "${STDOUT}" == "hello, world!"
}
