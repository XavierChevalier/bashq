#!/usr/bin/env bash
# Proof of docker-privileged: the options the rule reports are what the
# docker command line asks the daemon for (Privileged, the host's PID and
# network namespaces, the Docker socket or / mounted, capabilities,
# seccomp off), and the options after the image are the container's
# command, not docker's.
#
# Not run: a daemon. A proof needs no docker daemon and no root, so what
# the daemon then does with these settings (a container that is root on
# the host) is not shown here. The docker command line talks to a fake
# daemon on 127.0.0.1 (python3) that records the container it is asked to
# create.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write ci.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Runs the build agent.
docker run -d --privileged --pid=host buildagent:1.4
SH
)"
  FIXED="$(proof::write fixed/ci.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Runs the build agent.
docker run -d --cap-add=NET_BIND_SERVICE buildagent:1.4
SH
)"
  WORK="$(test::tmp_dir)"
  mkdir -p "${WORK}/home"
  unset DOCKER_CONTEXT DOCKER_TLS_VERIFY DOCKER_CERT_PATH
  export HOME="${WORK}/home" DOCKER_CONFIG="${WORK}/home/.docker" no_proxy=127.0.0.1 NO_PROXY=127.0.0.1
}

after_each() {
  [[ -z ${SERVER_PID:-} ]] || kill "${SERVER_PID}" 2>/dev/null || true
}

# _daemon: starts a fake Docker daemon that answers the ping and records
# the body of the container create request in ${WORK}/create.json; sets
# DOCKER_HOST.
_daemon() {
  proof::requires docker python3
  python3 -I -c '
import http.server, os, sys
out = sys.argv[1]
class Daemon(http.server.BaseHTTPRequestHandler):
    def reply(self, code, body):
        self.send_response(code)
        self.send_header("Api-Version", "1.43")
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)
    def do_HEAD(self):
        self.reply(200, b"OK")
    def do_GET(self):
        self.reply(200 if self.path.endswith("/_ping") else 404, b"OK" if self.path.endswith("/_ping") else b"{\"message\": \"fake\"}")
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
        if "/containers/create" in self.path:
            with open(out, "wb") as f:
                f.write(body)
            self.reply(201, b"{\"Id\": \"0123456789ab\", \"Warnings\": []}")
        else:
            self.reply(404, b"{\"message\": \"fake daemon\"}")
    def log_message(self, *args):
        pass
server = http.server.HTTPServer(("127.0.0.1", 0), Daemon)
with open(out + ".port.new", "w") as f:
    f.write(str(server.server_address[1]))
os.rename(out + ".port.new", out + ".port")
server.serve_forever()
' "${WORK}/create.json" >/dev/null 2>&1 &
  SERVER_PID=$!
  local _
  for _ in {1..40}; do
    [[ -s ${WORK}/create.json.port ]] && break
    sleep 0.05
  done
  export DOCKER_HOST="tcp://127.0.0.1:$(<"${WORK}/create.json.port")"
}

# _asked <python expression on the request r>: prints it, as JSON.
_asked() {
  python3 -I -c 'import json, sys; r = json.load(open(sys.argv[1])); h = r["HostConfig"]; print(json.dumps(eval(sys.argv[2])))' \
    "${WORK}/create.json" "$1"
}

test_bashq_reports_the_privileged_container() {
  proof::reports docker-privileged "${BAD}"
  assert "${STDOUT}" contains "ci.sh:4:1 warning docker --privileged, --pid=host gives the container root access to the host: drop it, and add only the capabilities the container needs"
  proof::silent docker-privileged "${FIXED}"
  local code file
  for code in 'docker run -v /var/run/docker.sock:/var/run/docker.sock img' \
    'docker create --mount type=bind,source=/run/docker.sock,target=/s img' 'docker run -v /:/host img' \
    'docker run --net=host img' 'docker run --network host img' 'docker run --ipc=host img' \
    'docker run --uts=host img' 'docker run --userns=host img' 'docker container run --cap-add=ALL img' \
    'podman run --cap-add SYS_ADMIN img' 'nerdctl run --cap-add=SYS_PTRACE img' 'docker run --cap-add=SYS_MODULE img' \
    'docker run --security-opt seccomp=unconfined img' 'docker run --security-opt apparmor=unconfined img' \
    'docker run --security-opt label=disable img' 'docker run --security-opt systempaths=unconfined img' \
    'docker run -v /run/podman/podman.sock:/s img'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::reports docker-privileged "${file}"
  done
  for code in 'docker run img --privileged' 'docker exec --privileged c sh' 'docker run -v "$PWD:/work" img'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::silent docker-privileged "${file}"
  done
}

test_bashq_names_the_option_it_reports() {
  local file
  file="$(proof::write run.sh <<'SH'
docker run -v /var/run/docker.sock:/var/run/docker.sock img
docker create --mount type=bind,source=/run/docker.sock,target=/s img
docker run -v /:/host img
docker run --net=host img
docker run --network host img
docker run --ipc=host img
docker run --uts=host img
docker run --userns=host img
docker container run --cap-add=ALL img
podman run --cap-add SYS_ADMIN img
nerdctl run --cap-add=SYS_PTRACE img
docker run --cap-add=SYS_MODULE img
docker run --security-opt seccomp=unconfined img
docker run --security-opt apparmor=unconfined img
docker run --security-opt label=disable img
docker run --security-opt systempaths=unconfined img
docker run -v /run/podman/podman.sock:/s img
SH
)"
  proof::reports docker-privileged "${file}"
  assert "${STDOUT}" contains "run.sh:1:1 warning docker -v /var/run/docker.sock gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:2:1 warning docker --mount /run/docker.sock gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:3:1 warning docker -v / gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:4:1 warning docker --net=host gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:5:1 warning docker --network=host gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:6:1 warning docker --ipc=host gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:7:1 warning docker --uts=host gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:8:1 warning docker --userns=host gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:9:1 warning docker --cap-add=ALL gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:10:1 warning podman --cap-add=SYS_ADMIN gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:11:1 warning nerdctl --cap-add=SYS_PTRACE gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:12:1 warning docker --cap-add=SYS_MODULE gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:13:1 warning docker --security-opt seccomp=unconfined gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:14:1 warning docker --security-opt apparmor=unconfined gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:15:1 warning docker --security-opt label=disable gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:16:1 warning docker --security-opt systempaths=unconfined gives the container root access to the host"
  assert "${STDOUT}" contains "run.sh:17:1 warning docker -v /run/podman/podman.sock gives the container root access to the host"
}

test_the_command_line_asks_for_a_privileged_container_in_the_host_pid_namespace() {
  _daemon
  capture bash "${BAD}"
  assert "$(_asked 'h["Privileged"]')" == true
  assert "$(_asked 'h["PidMode"]')" == '"host"'
}

test_the_command_line_asks_for_the_socket_and_the_host_root_mounted() {
  _daemon
  capture docker create -v /var/run/docker.sock:/var/run/docker.sock -v /:/host img
  # The client lists them in any order.
  assert "$(_asked 'sorted(h["Binds"])')" == '["/:/host", "/var/run/docker.sock:/var/run/docker.sock"]'
}

test_the_command_line_asks_for_the_host_namespaces_capabilities_and_no_seccomp() {
  _daemon
  capture docker create --network host --ipc=host --uts=host --userns=host --cap-add=SYS_ADMIN \
    --security-opt seccomp=unconfined img
  assert "$(_asked '[h["NetworkMode"], h["IpcMode"], h["UTSMode"], h["UsernsMode"]]')" == '["host", "host", "host", "host"]'
  assert "$(_asked '[c.removeprefix("CAP_") for c in h["CapAdd"]]')" == '["SYS_ADMIN"]' # CAP_ added by recent clients
  assert "$(_asked 'h["SecurityOpt"]')" == '["seccomp=unconfined"]'
}

test_the_options_after_the_image_are_the_container_s_command() {
  _daemon
  capture docker create img --privileged --pid=host
  assert "$(_asked 'h["Privileged"]')" == false
  assert "$(_asked 'h["PidMode"]')" == '""'
  assert "$(_asked 'r["Cmd"]')" == '["--privileged", "--pid=host"]'
}

test_the_fix_asks_for_one_capability_and_no_privilege() {
  _daemon
  capture bash "${FIXED}"
  assert "$(_asked 'h["Privileged"]')" == false
  assert "$(_asked 'h["PidMode"]')" == '""'
  assert "$(_asked '[c.removeprefix("CAP_") for c in h["CapAdd"]]')" == '["NET_BIND_SERVICE"]'
}
