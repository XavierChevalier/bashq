#!/usr/bin/env bash
# Proof of duplicated-string. No claim about how bash behaves: the rule
# counts the copies of a string in a file, and a copy runs the same as a
# constant. The cases check that bashq reports the copies after the max with
# the message of docs/rules.md, counts what the section says it counts, and
# leaves alone what it says it does not count.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
cp build.tgz /srv/app/current
ls /srv/app/current
chmod -R go-w /srv/app/current
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
readonly CURRENT=/srv/app/current
cp build.tgz "${CURRENT}"
ls "${CURRENT}"
chmod -R go-w "${CURRENT}"
SH
)"
}

test_bashq_reports_the_third_copy() {
  proof::reports duplicated-string "${BAD}"
  assert "${STDOUT}" contains "release.sh:4:15 note \"/srv/app/current\" is written 3 times (first on line 2): make it a constant (max 2) [duplicated-string]"
  assert "$(grep -c '\[duplicated-string\]' <<<"${STDOUT}")" -eq 1
  proof::silent duplicated-string "${FIXED}"
}

test_each_copy_after_the_max_is_reported() {
  local script
  script="$({ cat "${BAD}"; echo "du -sh /srv/app/current"; } | proof::write copies.sh)"
  proof::check duplicated-string "${script}"
  assert "${STDOUT}" contains "copies.sh:4:15 note \"/srv/app/current\" is written 3 times (first on line 2)"
  assert "${STDOUT}" contains "copies.sh:5:8 note \"/srv/app/current\" is written 4 times (first on line 2)"
  assert "$(grep -c '\[duplicated-string\]' <<<"${STDOUT}")" -eq 2
}

test_arguments_assigned_values_and_redirection_targets_count() {
  local script
  script="$(proof::write counted.sh <<'SH'
#!/usr/bin/env bash
log=/var/log/app.log
echo started >/var/log/app.log
tail /var/log/app.log
SH
)"
  proof::reports duplicated-string "${script}"
  assert "${STDOUT}" contains "counted.sh:4:6 note \"/var/log/app.log\" is written 3 times (first on line 2)"
  assert "$(grep -c '\[duplicated-string\]' <<<"${STDOUT}")" -eq 1
}

test_names_options_urls_heredocs_short_and_expanded_strings_do_not_count() {
  local script
  script="$(proof::write exempt.sh <<'SH'
#!/usr/bin/env bash
journalctl_tail --no-pager https://example.com/a "${dir}/app/current" short.txt
journalctl_tail --no-pager https://example.com/a "${dir}/app/current" short.txt
journalctl_tail --no-pager https://example.com/a "${dir}/app/current" short.txt
cat <<EOF
/srv/app/current
/srv/app/current
/srv/app/current
EOF
SH
)"
  proof::silent duplicated-string "${script}"
}
