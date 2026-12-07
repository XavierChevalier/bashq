#!/usr/bin/env bash
# Proof of interactive-command: with no terminal and nobody to answer,
# apt-get aborts at its question, docker -it refuses to start, and git
# commit finds no editor (or runs one and waits for it).
#
# Run without root and offline: apt-get works on a repository of two
# packages in the case's directory (alpha depends on beta; nothing is ever
# downloaded nor installed), docker talks to a stand-in of its API on
# 127.0.0.1, git to a repository of the case. The editors are a script that
# records that it ran.
#
# Not run: yum, dnf, microdnf, zypper, pacman, terraform, tofu and podman,
# not installed here; their questions are taken from their documentation.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write setup.sh <<'SH'
#!/usr/bin/env bash
apt-get install curl
docker exec -it db psql -U app -c 'select 1'
SH
)"
  FIXED="$(proof::write fixed/setup.sh <<'SH'
#!/usr/bin/env bash
apt-get install -y curl
docker exec db psql -U app -c 'select 1'
SH
)"
  WORK="$(test::tmp_dir)"
  cd "${WORK}"
}

after_each() {
  [[ -z "${API_PID:-}" ]] || kill "${API_PID}" 2>/dev/null || true
}

# _apt_repo: points apt-get, through APT_CONFIG, at a repository of the
# case's directory and reads its index. Nothing outside the directory is
# read or written; no package file exists, so nothing can be installed.
_apt_repo() {
  local d="${WORK}/apt"
  mkdir -p "$d/repo" "$d/etc/apt/apt.conf.d" "$d/etc/apt/preferences.d" \
    "$d/etc/apt/sources.list.d" "$d/var/lib/dpkg" "$d/var/lib/apt/lists/partial" \
    "$d/var/cache/apt/archives/partial"
  : >"$d/var/lib/dpkg/status"
  printf '%s\n' "Package: alpha" "Version: 1.0" "Architecture: all" "Depends: beta" \
    "Filename: ./alpha_1.0_all.deb" "Size: 100" "Description: a" "" \
    "Package: beta" "Version: 1.0" "Architecture: all" \
    "Filename: ./beta_1.0_all.deb" "Size: 100" "Description: b" "" >"$d/repo/Packages"
  echo "deb [trusted=yes] file:$d/repo ./" >"$d/etc/apt/sources.list"
  printf '%s\n' "Dir \"$d/\";" "Dir::State::status \"$d/var/lib/dpkg/status\";" \
    'Debug::NoLocking "true";' "APT::Sandbox::User \"$(id -un)\";" >"$d/apt.conf"
  export APT_CONFIG="$d/apt.conf"
  apt-get update >/dev/null 2>&1
}

# _docker_api: starts a stand-in of the docker API on 127.0.0.1 that
# answers every request with {} and logs it to api.log.
_docker_api() {
  cat >api.py <<'PY'
import http.server, sys
class H(http.server.BaseHTTPRequestHandler):
    def r(self):
        open("api.log", "a").write(self.command + " " + self.path + "\n")
        self.send_response(200)
        self.send_header("Api-Version", "1.43")
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(b"{}")
    do_GET = do_POST = do_HEAD = r
    def log_message(self, *a): pass
s = http.server.HTTPServer(("127.0.0.1", 0), H)
open("port.tmp", "w").write(str(s.server_address[1]))
__import__("os").rename("port.tmp", "port")
s.serve_forever()
PY
  unset DOCKER_HTTPS_PROXY DOCKER_CONFIG DOCKER_CONTEXT
  unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
  python3 api.py >/dev/null 2>&1 &
  API_PID=$!
  local i
  for ((i = 0; i < 50; i++)); do [[ -f port ]] && break; sleep 0.1; done
  export DOCKER_HOST="tcp://127.0.0.1:$(<port)"
  : >api.log
}

# _git_repo: a repository with one commit, git's own configuration only,
# and an editor that records that it ran (it writes a message, and leaves a
# rebase's todo list as it is).
_git_repo() {
  export HOME="${WORK}" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
  export GIT_AUTHOR_NAME=a GIT_AUTHOR_EMAIL=a@example.com
  export GIT_COMMITTER_NAME=a GIT_COMMITTER_EMAIL=a@example.com
  unset GIT_EDITOR GIT_SEQUENCE_EDITOR VISUAL EDITOR
  cat >"${WORK}/editor" <<SH
#!/bin/sh
echo "editor ran on \${1##*/}" >>"${WORK}/editor.log"
case "\$1" in *-todo) ;; *) echo message >"\$1" ;; esac
SH
  chmod +x "${WORK}/editor"
  git init -q -b main repo
  cd repo
  echo 1 >file
  git add file
  git commit -q -m first
}

test_bashq_reports_apt_get_without_y_and_docker_it() {
  proof::reports interactive-command "${BAD}"
  assert "${STDOUT}" contains "apt-get install asks for confirmation"
  assert "$(grep -c '\[interactive-command\]' <<<"${STDOUT}")" == 2
  proof::silent interactive-command "${FIXED}"
}

test_apt_get_reads_no_answer_and_aborts() {
  proof::requires apt-get
  _apt_repo
  capture apt-get install alpha
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "Do you want to continue? [Y/n] Abort."
}

test_dev_null_and_debian_frontend_do_not_answer_apt_get() {
  proof::requires apt-get
  _apt_repo
  capture bash -c 'apt-get install alpha </dev/null'
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "Abort."
  capture env DEBIAN_FRONTEND=noninteractive apt-get install alpha
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "Abort."
}

test_apt_get_asks_only_when_it_installs_more_than_the_packages_named() {
  proof::requires apt-get
  _apt_repo
  capture apt-get install beta # no dependency: straight to the download
  assert "${STATUS}" == 100 # the download fails: no .deb here
  assert "${STDOUT}" !contains "Do you want to continue?"
  assert "${STDERR}" contains "Failed to fetch"
}

test_y_qq_s_and_a_pipe_answer_apt_get() {
  proof::requires apt-get
  _apt_repo
  local opt
  for opt in -y --yes --assume-yes -qq '-q -q' -q=2; do
    # shellcheck disable=SC2086 # -q -q is two words
    capture apt-get install ${opt} alpha
    echo "option: ${opt}"
    assert "${STATUS}" == 100
    assert "${STDOUT}" !contains "Do you want to continue?"
    assert "${STDERR}" contains "Failed to fetch" # past the question: no .deb here
  done
  capture apt-get install -s alpha
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "Inst alpha"
  capture bash -c 'yes | apt-get install alpha'
  assert "${STATUS}" == 100
  assert "${STDOUT}" contains "Do you want to continue? [Y/n] "
  assert "${STDOUT}" !contains "Abort."
  assert "${STDERR}" contains "Failed to fetch"
}

test_docker_it_refuses_to_start_without_a_terminal() {
  proof::requires docker python3
  _docker_api
  capture docker exec -it db psql -U app -c 'select 1'
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "TTY"
  assert api.log !has "POST" # it never asks the daemon to run the command
  echo 'select 1;' >dump.sql
  capture bash -c 'docker run -it postgres psql <dump.sql'
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "TTY"
  assert api.log !has "POST"
}

test_docker_exec_without_it_asks_the_daemon_to_run_the_command() {
  proof::requires docker python3
  _docker_api
  capture docker exec db psql -U app -c 'select 1'
  assert api.log has "POST /v1.43/containers/db/exec"
}

test_docker_with_t_or_i_alone_starts() {
  proof::requires docker python3
  _docker_api
  capture docker run -i alpine true
  assert api.log has "POST /v1.43/containers/create"
  : >api.log
  capture docker run -t alpine true
  assert api.log has "POST /v1.43/containers/create"
  : >api.log
  capture docker exec -i db true
  assert api.log has "POST /v1.43/containers/db/exec"
  : >api.log
  capture docker exec -t db true
  assert api.log has "POST /v1.43/containers/db/exec"
}

test_git_commit_finds_no_editor_without_a_terminal() {
  proof::requires git
  _git_repo
  echo 2 >file
  capture env -u TERM git commit -a
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "Terminal is dumb, but EDITOR unset"
  assert "$(git rev-list --count HEAD)" == 1
}

test_git_commit_and_tag_a_run_the_editor_and_m_does_not() {
  proof::requires git
  _git_repo
  echo 2 >file
  capture env TERM=xterm EDITOR="${WORK}/editor" git commit -a
  assert "${STATUS}" == 0
  assert "${WORK}/editor.log" has "editor ran on COMMIT_EDITMSG"
  capture env TERM=xterm EDITOR="${WORK}/editor" git tag -a v1
  assert "${WORK}/editor.log" has "editor ran on TAG_EDITMSG"
  rm "${WORK}/editor.log"
  echo 3 >file
  capture env TERM=xterm EDITOR="${WORK}/editor" git commit -a -m third
  capture env TERM=xterm EDITOR="${WORK}/editor" git commit --amend --no-edit
  capture env TERM=xterm EDITOR="${WORK}/editor" git tag -a v2 -m two
  assert "${STATUS}" == 0
  assert "${WORK}/editor.log" !exists
}

test_git_rebase_i_runs_the_editor_and_git_sequence_editor_answers_it() {
  proof::requires git
  _git_repo
  echo 2 >file
  git commit -q -a -m second
  capture env TERM=xterm EDITOR="${WORK}/editor" git rebase -i HEAD~1
  assert "${WORK}/editor.log" has "editor ran on git-rebase-todo"
  rm "${WORK}/editor.log"
  capture env TERM=xterm EDITOR="${WORK}/editor" GIT_SEQUENCE_EDITOR=: git rebase -i HEAD~1
  assert "${STATUS}" == 0
  assert "${WORK}/editor.log" !exists
}

test_git_merge_opens_no_editor_without_a_terminal() {
  proof::requires git
  _git_repo
  git checkout -q -b side
  echo side >other
  git add other
  git commit -q -m side
  git checkout -q main
  echo 2 >file
  git commit -q -a -m second
  capture env TERM=xterm EDITOR="${WORK}/editor" git merge --no-ff side
  assert "${STATUS}" == 0
  assert "${WORK}/editor.log" !exists
  assert "$(git log -1 --format=%s)" == "Merge branch 'side'"
}

test_ssh_keygen_with_its_input_closed_takes_an_empty_passphrase() {
  proof::requires ssh-keygen
  capture env -u SSH_ASKPASS -u DISPLAY ssh-keygen -q -t ed25519 -f key
  assert "${STATUS}" == 0
  assert key is_file
  capture ssh-keygen -y -P '' -f key # opens with no passphrase
  assert "${STATUS}" == 0
  assert "${STDOUT}" starts_with "ssh-ed25519 "
}

test_bashq_does_not_report_a_pipe_a_person_or_ssh_keygen() {
  local file
  file="$(proof::write quiet.sh <<'SH'
#!/usr/bin/env bash
yes | apt-get install curl
docker exec -it app bash
ssh-keygen -t ed25519 -f key
git merge --no-ff side
GIT_SEQUENCE_EDITOR=: git rebase -i HEAD~1
SH
)"
  proof::silent interactive-command "${file}"
  file="$(proof::write loud.sh <<'SH'
#!/usr/bin/env bash
DEBIAN_FRONTEND=noninteractive apt-get install curl
apt-get install curl </dev/null
docker run -it postgres psql <dump.sql
git commit -a
git tag -a v1
git rebase -i HEAD~1
SH
)"
  proof::reports interactive-command "${file}"
  assert "$(grep -c '\[interactive-command\]' <<<"${STDOUT}")" == 6
}
