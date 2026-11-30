#!/usr/bin/env bash
# Deploys a release of the app to a list of hosts.
set -euo pipefail

readonly RELEASES=/srv/app/releases
readonly SSH_OPTS=(-o ConnectTimeout=10)
readonly TRIES=3

# Prints how to call the script.
deploy::usage() {
  echo "usage: deploy.sh [-n] <version> <host>..." >&2
}

# Uploads, unpacks and switches every host to <version>; -n prints instead.
deploy::main() {
  local dry_run=false host attempt
  if [[ "${1:-}" == "-n" ]]; then
    dry_run=true
    shift
  fi
  if [[ $# -lt 2 ]]; then
    deploy::usage
    return 2
  fi
  local version="$1"
  shift

  for host in "$@"; do
    if ! ssh "${SSH_OPTS[@]}" "${host}" true; then
      echo "skip ${host}: unreachable" >&2
      continue
    fi
    if [[ "${dry_run}" == true ]]; then
      echo "would deploy ${version} to ${host}"
    else
      for ((attempt = 1; attempt <= TRIES; attempt++)); do
        if scp "${SSH_OPTS[@]}" "app-${version}.tar.gz" "${host}:${RELEASES}/"; then
          break
        fi
        if ((attempt == TRIES)); then
          echo "upload to ${host} failed" >&2
          return 1
        fi
        sleep $((attempt * 2))
      done
      deploy::switch "${host}" "${version}"
    fi
  done
}

# Points the current symlink of <host> to <version> and restarts the app.
deploy::switch() {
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

deploy::main "$@"
