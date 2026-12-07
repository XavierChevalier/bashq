#!/usr/bin/env bash
# Proof of todo-format. No claim about how bash behaves: naming the owner of
# a TODO is a convention, and bash ignores comments. The cases check that
# bashq reports the marker without an owner with the documented message and
# position, and not the fix; that the marker may be anywhere in the comment,
# that each comment is reported once, and that a custom pattern (an issue
# number) replaces the default.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
# Uploads the release.
upload() {
  # TODO retry on timeout
  curl -fsS -T "$1" https://example.invalid/
}
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
# Uploads the release.
upload() {
  # TODO(alice): retry on timeout
  curl -fsS -T "$1" https://example.invalid/
}
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_todo_without_an_owner() {
  proof::reports todo-format "${BAD}"
  assert "${STDOUT}" contains "release.sh:4:3 note TODO comment does not match ^(TODO|FIXME|XXX|HACK)\\([^)]+\\): (say who owns it, TODO(name): …) [todo-format]"
  proof::silent todo-format "${FIXED}"
}

# test_each_marker_needs_an_owner <marker>
test_each_marker_needs_an_owner() {
  local script
  script="$(printf '#!/usr/bin/env bash\n# Says hi.\n# %s: handle errors\necho hi\n' "$1" | proof::write todo.sh)"
  proof::reports todo-format "${script}"
  assert "${STDOUT}" contains "todo.sh:3:1 note $1 comment does not match ^(TODO|FIXME|XXX|HACK)\\([^)]+\\): (say who owns it, TODO(name): …) [todo-format]"
  script="$(printf '#!/usr/bin/env bash\n# Says hi.\n# %s(bob): handle errors\necho hi\n' "$1" | proof::write owned.sh)"
  proof::silent todo-format "${script}"
}
test::cases test_each_marker_needs_an_owner <<'EOF'
TODO
FIXME
XXX
HACK
EOF

test_the_marker_may_be_anywhere_in_the_comment() {
  local script
  script="$(proof::write later.sh <<'SH'
#!/usr/bin/env bash
# Says hi. TODO(alice): say it louder
echo hi # quietly for now, FIXME: say it louder
SH
)"
  proof::check todo-format "${script}"
  assert "${STDOUT}" contains "later.sh:3:9 note FIXME comment does not match ^(TODO|FIXME|XXX|HACK)\\([^)]+\\): (say who owns it, TODO(name): …) [todo-format]"
  assert "${STDOUT}" !contains "later.sh:2"
}

test_each_comment_is_reported_once() {
  local script
  script="$(proof::write twice.sh <<'SH'
#!/usr/bin/env bash
# Says hi.
# TODO and FIXME: both unowned
echo hi
SH
)"
  proof::reports todo-format "${script}"
  assert "$(grep -c '\[todo-format\]' <<<"${STDOUT}")" == 1
  assert "${STDOUT}" contains "twice.sh:3:1 note TODO comment does not match"
}

test_a_custom_pattern_asks_for_an_issue_number() {
  printf '%s\n' 'rules:' '  todo-format:' "    pattern: '^(TODO|FIXME) #[0-9]+:'" >.bashq.yaml
  local script
  script="$(printf '#!/usr/bin/env bash\n# Says hi.\n# TODO #123: say it louder\necho hi\n' | proof::write issue.sh)"
  proof::silent todo-format "${script}"
  proof::reports todo-format "${FIXED}"
  assert "${STDOUT}" contains "release.sh:4:3 note TODO comment does not match ^(TODO|FIXME) #[0-9]+: (say who owns it, TODO(name): …) [todo-format]"
}
