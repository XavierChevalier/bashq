#!/usr/bin/env bash
# Proof of string-as-array: an unquoted expansion of a string splits it into
# words and expands the globs among them, and quotes inside the string are
# kept as characters, so an argument holding a space cannot be written in
# it. An array passes each word whole. (Not run: rsync, which the section's
# example calls; a function that prints its arguments stands for it.)
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write sync.sh <<'SH'
#!/usr/bin/env bash
args() { printf '[%s]\n' "$@"; }
opts="--exclude *.log --label 'my app'"
args $opts src dst
SH
)"
  FIXED="$(proof::write fixed/sync.sh <<'SH'
#!/usr/bin/env bash
args() { printf '[%s]\n' "$@"; }
opts=(--exclude '*.log' --label 'my app')
args "${opts[@]}" src dst
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_split_string() {
  proof::reports string-as-array "${BAD}"
  assert "${STDOUT}" contains "sync.sh:4:6 warning \$opts splits a string of options into words: make it an array, opts=(…), and pass \"\${opts[@]}\" [string-as-array]"
  proof::silent string-as-array "${FIXED}"
}

test_bashq_reports_a_string_run_as_a_command() {
  proof::reports string-as-array "$(printf '#!/usr/bin/env bash\ncmd="ls -l"\n$cmd /srv\n' | proof::write cmd.sh)"
  assert "${STDOUT}" contains "cmd.sh:3:1 warning \$cmd splits a string into a command and its options: make it an array, cmd=(…), and run \"\${cmd[@]}\""
}

test_quoted_expansions_operators_and_built_values_are_not_reported() {
  local script
  script="$(proof::write exempt.sh <<'SH'
#!/usr/bin/env bash
opts="-a -v --delete"
rsync "$opts" src dst
rsync ${opts:-} src dst
flags="$base -v"
rsync $flags src dst
SH
)"
  proof::silent string-as-array "${script}"
}

test_the_split_also_expands_globs() {
  touch debug.log error.log
  capture bash "${BAD}"
  assert "${STDOUT}" contains $'[--exclude]\n[debug.log]\n[error.log]\n[--label]'
  assert "${STDOUT}" !contains "[*.log]"
}

test_a_space_or_a_quote_cannot_be_written_in_the_string() {
  capture bash "${BAD}"
  assert "${STDOUT}" contains $'[--label]\n[\'my]\n[app\']\n[src]'
}

test_the_array_passes_each_word_whole() {
  touch debug.log error.log
  capture bash "${FIXED}"
  assert "${STDOUT}" == $'[--exclude]\n[*.log]\n[--label]\n[my app]\n[src]\n[dst]'
}

test_the_split_string_gives_eight_arguments() {
  touch debug.log error.log
  capture bash "${BAD}"
  assert "${STDOUT}" == $'[--exclude]\n[debug.log]\n[error.log]\n[--label]\n[\'my]\n[app\']\n[src]\n[dst]'
}
