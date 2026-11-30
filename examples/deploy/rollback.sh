#!/usr/bin/env bash
# Rolls the app of one host back to a previous release.
set -euo pipefail

readonly RELEASES=/srv/app/releases
readonly SSH_OPTS=(-o ConnectTimeout=10)

# Points the current symlink of <host> to <version> and restarts the app.
rollback::switch() {
  local host="$1" version="$2"
  ssh "${SSH_OPTS[@]}" "${host}" \
    "bash -s -- $(printf '%q ' "${RELEASES}" "${version}")" <<'REMOTE'
set -e
cd "$1"
tar -xzf "app-$2.tar.gz"
ln -sfn "$1/app-$2" /srv/app/current
REMOTE
  ssh "${SSH_OPTS[@]}" "${host}" sudo systemctl restart app
  local status
  status="$(ssh "${SSH_OPTS[@]}" "${host}" systemctl is-active app)"
  if [[ "${status}" != active ]]; then
    echo "${host}: app is ${status} after the switch" >&2
    journalctl_tail "${host}"
    return 1
  fi
  echo "${host}: app ${version} is active"
  curl --fail --silent --max-time 5 "https://${host}:8443/health" >/dev/null
  echo "${host}: health check passed"
}

# Prints the last lines of the app's log on <host>.
journalctl_tail() {
  ssh "${SSH_OPTS[@]}" "$1" journalctl -u app -n 20 --no-pager >&2
}

if [[ $# -ne 2 ]]; then
  echo "usage: rollback.sh <host> <version>" >&2
  exit 2
fi

rollback::switch "$1" "$2"
