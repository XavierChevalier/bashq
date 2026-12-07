#!/usr/bin/env bash
# Proof of function-comment-sections. No claim about how bash behaves: what
# a function comment says is a convention (Google's template), and bash
# ignores comments. The cases check that bashq reports the example with the
# documented message, and not the fix; what counts as reading arguments and
# as describing them; and that a function without a comment, or one that
# reads no argument, is left alone. The summary said the rule also wanted
# outputs and returns described: it never did, the summary now says
# arguments only, and a case checks it.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write lib/fs.sh <<'SH'
# Helpers on files.

# Copies a directory tree, keeping modes and times.
copy_tree() {
  cp -a -- "$1" "$2"
}
SH
)"
  FIXED="$(proof::write fixed/lib/fs.sh <<'SH'
# Helpers on files.

# Copies a directory tree, keeping modes and times.
# Arguments:
#   Source directory.
#   Destination directory, created when missing.
copy_tree() {
  cp -a -- "$1" "$2"
}
SH
)"
}

test_bashq_reports_the_comment_without_the_arguments() {
  proof::reports function-comment-sections "${BAD}"
  assert "${STDOUT}" contains "fs.sh:4 note the comment of copy_tree does not describe the arguments it reads: add an Arguments: section, or name them (\$1, <name>) [function-comment-sections]"
  proof::silent function-comment-sections "${FIXED}"
}

# test_each_way_to_read_arguments_is_reported <body>
test_each_way_to_read_arguments_is_reported() {
  local lib
  lib="$(printf '# Helpers.\n\n# Does the work.\nwork() {\n  %s\n}\n' "$1" | proof::write lib.sh)"
  proof::reports function-comment-sections "${lib}"
}
test::cases test_each_way_to_read_arguments_is_reported <<'EOF'
'echo "$1"'
'echo "${2}"'
'echo "$@"'
'echo "$*"'
'echo "$#"'
'shift'
EOF

# test_each_way_to_describe_them_is_enough <comment line>
test_each_way_to_describe_them_is_enough() {
  local lib
  lib="$(printf '# Helpers.\n\n# Copies a tree.\n# %s\ncopy_tree() {\n  cp -a -- "$1" "$2"\n}\n' "$1" | proof::write lib.sh)"
  proof::silent function-comment-sections "${lib}"
}
test::cases test_each_way_to_describe_them_is_enough <<'EOF'
Arguments:
Args:
Params:
Parameters:
'Usage: copy_tree src dst'
'$1 is the source, $2 the destination.'
'Copies <src> to <dst>.'
EOF

test_bashq_leaves_a_function_without_a_comment_to_function_comment() {
  local lib
  lib="$(printf '# Helpers.\n\ncopy_tree() {\n  cp -a -- "$1" "$2"\n}\n' | proof::write lib.sh)"
  proof::silent function-comment-sections "${lib}"
}

test_bashq_does_not_ask_for_outputs_or_returns() {
  local lib
  lib="$(proof::write lib.sh <<'SH'
# Helpers.

# Prints the version of the app.
version() {
  cat VERSION
}

# Copies a tree.
# Arguments:
#   Source and destination directories.
copy_tree() {
  cp -a -- "$1" "$2" || return 1
}
SH
)"
  proof::silent function-comment-sections "${lib}"
}

test_the_comment_changes_nothing_bash_runs() {
  cd "$(test::tmp_dir)"
  mkdir src
  echo data >src/file
  capture bash -c 'source "$1"; copy_tree src bad-copy' _ "${BAD}"
  capture bash -c 'source "$1"; copy_tree src fixed-copy' _ "${FIXED}"
  assert bad-copy/file has "data"
  assert fixed-copy/file has "data"
}
