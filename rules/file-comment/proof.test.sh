#!/usr/bin/env bash
# Proof of file-comment. No claim about how bash behaves: a comment at the
# top saying what the file does is a convention, and bash ignores comments.
# The cases check that bashq reports a file without one with the documented
# message, and not the fix; that the shebang, blank lines and directives are
# skipped, that a comment after the first command does not count, and that
# libraries are checked too.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
echo "releasing $1"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
# Builds the release archive of the app and uploads it.
# Usage: release.sh <version>
set -euo pipefail
echo "releasing $1"
SH
)"
}

test_bashq_reports_the_file_without_a_comment() {
  proof::reports file-comment "${BAD}"
  assert "${STDOUT}" contains "release.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]"
  proof::silent file-comment "${FIXED}"
}

test_bashq_skips_the_shebang_blank_lines_and_directives() {
  local script
  script="$(proof::write directives.sh <<'SH'
#!/usr/bin/env bash

# shellcheck disable=SC2034
# vim: set ft=sh:

# Builds the release archive of the app.
set -euo pipefail
SH
)"
  proof::silent file-comment "${script}"
  script="$(proof::write only-directives.sh <<'SH'
#!/usr/bin/env bash
# shellcheck disable=SC2034
set -euo pipefail
SH
)"
  proof::reports file-comment "${script}"
  assert "${STDOUT}" contains "only-directives.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]"
}

test_a_comment_after_the_first_command_does_not_count() {
  local script
  script="$(proof::write late.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Builds the release archive of the app.
echo "releasing"
SH
)"
  proof::reports file-comment "${script}"
  assert "${STDOUT}" contains "late.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]"
}

test_libraries_are_checked_too() {
  local lib
  lib="$(printf 'log() { echo "$*" >&2; }\n' | proof::write lib.sh)"
  proof::reports file-comment "${lib}"
  assert "${STDOUT}" contains "lib.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]"
}

test_the_comment_changes_nothing_bash_runs() {
  capture bash "${BAD}" 1.2.0
  local bad="${STDOUT}"
  capture bash "${FIXED}" 1.2.0
  assert "${STDOUT}" == "${bad}"
  assert "${STDOUT}" == "releasing 1.2.0"
}
