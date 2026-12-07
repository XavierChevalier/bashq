#!/usr/bin/env bash
# Proof of todo-comment. No claim about how bash behaves: a TODO is a note
# for the reader. The cases check that the rule is off by default, that
# turned on it reports each marker as a word, with severity note, and not
# the comment once the work is tracked in an issue.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write deploy.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# TODO: retry the upload
echo "uploaded"
SH
)"
  FIXED="$(proof::write fixed/deploy.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# The upload is not retried: https://github.com/example/deploy/issues/12
echo "uploaded"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_marker_once_turned_on() {
  proof::reports todo-comment "${BAD}"
  assert "${STDOUT}" contains "deploy.sh:3:1 note TODO comment"
  proof::silent todo-comment "${FIXED}"
}

test_the_rule_is_off_by_default() {
  capture "${BASHQ}" check --shellcheck never --no-baseline -- "${BAD}"
  assert "${STDOUT}" !contains "[todo-comment]"
  local config
  config="$(proof::write .bashq.yaml <<'YAML'
rules:
  todo-comment: {enabled: true}
YAML
)"
  capture "${BASHQ}" check --config "${config}" --shellcheck never --no-baseline -- "${BAD}"
  assert "${STDOUT}" contains "[todo-comment]"
}

test_bashq_reports_each_marker_as_a_word() {
  local marker file
  for marker in TODO FIXME XXX HACK; do
    file="$(printf '#!/usr/bin/env bash\n# %s: later\n' "${marker}" | proof::write "${marker}.sh")"
    echo "marker: ${marker}"
    proof::reports todo-comment "${file}"
    assert "${STDOUT}" contains "${marker} comment"
  done
  proof::silent todo-comment "$(printf '#!/usr/bin/env bash\n# TODOS are tracked in HACKING.md\n' | proof::write words.sh)"
}
