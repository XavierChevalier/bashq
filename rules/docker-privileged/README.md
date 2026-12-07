[Documentation](../../docs/README.md) › [Rules](../README.md) › `docker-privileged`

# docker-privileged

| Reports | Default |
| --- | --- |
| a container with root access to the host | on |

## Why is this an issue?

`docker run` or `docker create` is given an option that lets the
container out of its box: `--privileged` gives it every capability and
every device of the host, the host's PID namespace lets it see and signal
the host's processes, the Docker socket lets it start a privileged
container of its own. A process that takes the container over, through a
flaw of the image or of what it runs, is then root on the host.

### Noncompliant code example

<!--
A daemon needs root, so no daemon runs here: the docker command line
talks to a fake daemon on 127.0.0.1 (python3) that records the container
it is asked to create in create.json. asked prints fields of that request
(those of HostConfig, or Cmd), then forgets it.

```bash run requires=docker,python3
unset DOCKER_CONTEXT DOCKER_TLS_VERIFY DOCKER_CERT_PATH HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
export DOCKER_CONFIG="$PWD/.docker" NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
cat >daemon.py <<'PY'
import http.server, os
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
        ping = self.path.endswith("/_ping")
        self.reply(200 if ping else 404, b"OK" if ping else b'{"message": "fake daemon"}')
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
        if "/containers/create" in self.path:
            open("create.json", "wb").write(body)
            self.reply(201, b'{"Id": "0123456789ab", "Warnings": []}')
        else:
            self.reply(404, b'{"message": "fake daemon"}')
    def log_message(self, *args):
        pass
server = http.server.HTTPServer(("127.0.0.1", 0), Daemon)
open("port.tmp", "w").write(str(server.server_address[1]))
os.rename("port.tmp", "port")
server.serve_forever()
PY
cat >asked.py <<'PY'
import json, os, sys
try:
    r = json.load(open("create.json"))
except FileNotFoundError:
    sys.exit("no container asked for")
os.remove("create.json")
for k in sys.argv[1:]:
    v = r[k] if k == "Cmd" else r["HostConfig"].get(k)
    if k == "CapAdd":  # recent clients add CAP_
        v = [c.removeprefix("CAP_") for c in v or []]
    if isinstance(v, list) and k != "Cmd":  # the client lists them in any order
        v = sorted(v)
    print(f"{k}: {json.dumps(v)}")
PY
asked() { python3 -I asked.py "$@"; }
python3 daemon.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
export DOCKER_HOST="tcp://127.0.0.1:$(<port)"
```
-->

```bash file=ci.sh
#!/usr/bin/env bash
set -euo pipefail
# Runs the build agent.
docker run -d --privileged --pid=host buildagent:1.4
```

No daemon runs here, so what a daemon does with these settings, a
container that is root on the host, is not shown. What is shown is what
the command line asks the daemon for: `docker` talks to a stand-in that
records the container it is asked to create, and `asked` prints fields of
that request.

```console requires=docker,python3
$ bashq check --rule docker-privileged ci.sh
ci.sh:4:1 warning docker --privileged, --pid=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]

✗ 1 issue: docker-privileged 1 (1 file, 0 functions)
$ bash ci.sh >/dev/null 2>&1; asked Privileged PidMode
Privileged: true
PidMode: "host"
```

## How to fix it

Drop the option, and add only what the container needs:
`--cap-add=NET_BIND_SERVICE`, a volume of the one directory it works on, a
user network. To build images in CI, use a rootless builder (BuildKit
rootless, kaniko, buildah) rather than the host's socket.

### Compliant solution

```bash file=ci.sh
#!/usr/bin/env bash
set -euo pipefail
# Runs the build agent.
docker run -d --cap-add=NET_BIND_SERVICE buildagent:1.4
```

```console requires=docker,python3
$ bashq check --rule docker-privileged ci.sh
✓ No issues (1 file, 0 functions)
$ bash ci.sh >/dev/null 2>&1; asked Privileged PidMode CapAdd
Privileged: false
PidMode: ""
CapAdd: ["NET_BIND_SERVICE"]
```

## What bashq reports

`docker run` or `docker create` (also `docker container run`, `podman`,
`nerdctl`) with:

- `--privileged`;
- the Docker socket mounted (`-v /var/run/docker.sock:…`, `--mount
  source=/run/docker.sock,…`, the Podman socket), or the root of the host
  (`-v /:/host`);
- the host's namespaces: `--pid=host`, `--net=host`, `--network host`,
  `--ipc=host`, `--uts=host`, `--userns=host`;
- capabilities that amount to root: `--cap-add=ALL`, `SYS_ADMIN`,
  `SYS_PTRACE`, `SYS_MODULE`;
- protections turned off: `--security-opt seccomp=unconfined`,
  `apparmor=unconfined`, `label=disable`, `systempaths=unconfined`.

```bash file=run.sh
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
```

```console
$ bashq check --rule docker-privileged run.sh
run.sh:1:1 warning docker -v /var/run/docker.sock gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:2:1 warning docker --mount /run/docker.sock gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:3:1 warning docker -v / gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:4:1 warning docker --net=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:5:1 warning docker --network=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:6:1 warning docker --ipc=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:7:1 warning docker --uts=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:8:1 warning docker --userns=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:9:1 warning docker --cap-add=ALL gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:10:1 warning podman --cap-add=SYS_ADMIN gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:11:1 warning nerdctl --cap-add=SYS_PTRACE gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:12:1 warning docker --cap-add=SYS_MODULE gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:13:1 warning docker --security-opt seccomp=unconfined gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:14:1 warning docker --security-opt apparmor=unconfined gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:15:1 warning docker --security-opt label=disable gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:16:1 warning docker --security-opt systempaths=unconfined gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:17:1 warning docker -v /run/podman/podman.sock gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]

✗ 17 issues: docker-privileged 17 (1 file, 0 functions)
```

The command line asks the daemon for each of them:

```console requires=docker,python3
$ docker create -v /var/run/docker.sock:/var/run/docker.sock -v /:/host img >/dev/null 2>&1; asked Binds
Binds: ["/:/host", "/var/run/docker.sock:/var/run/docker.sock"]
$ docker create --network host --ipc=host --uts=host --userns=host --cap-add=SYS_ADMIN \
>   --security-opt seccomp=unconfined img >/dev/null 2>&1
$ asked NetworkMode IpcMode UTSMode UsernsMode CapAdd SecurityOpt
NetworkMode: "host"
IpcMode: "host"
UTSMode: "host"
UsernsMode: "host"
CapAdd: ["SYS_ADMIN"]
SecurityOpt: ["seccomp=unconfined"]
```

## What is not reported

- Options after the image: they are the container's command, not
  docker's.
- `docker exec`, which is not checked.
- A volume of a directory of the project.

```bash file=run.sh
docker run img --privileged
docker exec --privileged c sh
docker run -v "$PWD:/work" img
```

```console
$ bashq check --rule docker-privileged run.sh
✓ No issues (1 file, 0 functions)
```

```console requires=docker,python3
$ docker create img --privileged --pid=host >/dev/null 2>&1; asked Privileged PidMode Cmd
Privileged: false
PidMode: ""
Cmd: ["--privileged", "--pid=host"]
```

## Resources

- [Docker Engine security](https://docs.docker.com/engine/security/)
- [OWASP: Docker Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Docker_Security_Cheat_Sheet.html)
