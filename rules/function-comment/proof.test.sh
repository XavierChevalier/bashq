#!/usr/bin/env bash
# Proof of function-comment. No claim about how bash behaves: a comment is
# for the reader, bash skips it. The cases check that bashq reports the
# section's example (a 32-line function at line 12 of sync.sh, max 20) with
# its message, not the fix, and where the comment must be.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _function <name> <lines>: prints a function of <lines> lines.
_function() {
  local i
  echo "$1() {"
  for ((i = 2; i < $2; i++)); do
    echo "  echo \"step ${i}\""
  done
  echo "}"
}

# _script <lines above> <name> <lines>: prints a script whose function
# <name> of <lines> lines starts after the shebang, ten lines of code and
# the lines above (given on one argument, one per line).
_script() {
  local i
  echo "#!/usr/bin/env bash"
  for ((i = 0; i < 10; i++)); do
    echo "echo \"setup ${i}\""
  done
  [[ -z "$1" ]] || printf '%s\n' "$1"
  _function "$2" "$3"
}

before_each() {
  BAD="$(_script "" sync::all 32 | proof::write sync.sh)"
  FIXED="$(_script "# Uploads <version> to every host, then switches them to it.
# Arguments: [-n] <version> <host>...; -n prints instead.
# Returns 1 when an upload fails, 2 on bad usage." sync::all 32 | proof::write fixed/sync.sh)"
}

test_bashq_reports_the_long_function_without_a_comment() {
  proof::reports function-comment "${BAD}"
  assert "${STDOUT}" contains "sync.sh:12 warning sync::all is 32 lines long and has no comment above it: say what it does, its arguments and what it prints or returns (max 20) [function-comment]"
  proof::silent function-comment "${FIXED}"
}

test_bashq_reports_from_21_lines_counted_from_the_name_to_the_brace() {
  proof::silent function-comment "$(_script "" short 20 | proof::write short.sh)"
  proof::reports function-comment "$(_script "" long 21 | proof::write long.sh)"
  assert "${STDOUT}" contains "long.sh:12 warning long is 21 lines long and has no comment above it"
}

test_the_comment_must_be_right_above_the_function() {
  proof::reports function-comment "$(_script "# Syncs every host.
" sync::all 32 | proof::write blank.sh)"
  assert "${STDOUT}" contains "blank.sh:14 warning sync::all is 32 lines long"
}

test_a_shellcheck_directive_is_no_comment_but_a_comment_above_it_is() {
  proof::reports function-comment "$(_script "# shellcheck disable=SC2120" sync::all 32 | proof::write directive.sh)"
  assert "${STDOUT}" contains "directive.sh:13 warning sync::all is 32 lines long"
  proof::silent function-comment "$(_script "# Syncs every host.
# shellcheck disable=SC2120" sync::all 32 | proof::write above.sh)"
}
