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

```bash
#!/usr/bin/env bash
set -euo pipefail
# Runs the build agent.
docker run -d --privileged --pid=host buildagent:1.4
```

The command line asks the daemon for a privileged container
(`Privileged: true`) in the host's PID namespace (`PidMode: "host"`). What
a daemon then does with these settings, a container that is root on the
host, needs a daemon and root, and is not run by the proof: it checks the
request the command line sends.

## How to fix it

Drop the option, and add only what the container needs:
`--cap-add=NET_BIND_SERVICE`, a volume of the one directory it works on, a
user network. To build images in CI, use a rootless builder (BuildKit
rootless, kaniko, buildah) rather than the host's socket.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
# Runs the build agent.
docker run -d --cap-add=NET_BIND_SERVICE buildagent:1.4
```

The command line asks for no privilege, no host namespace, and the one
capability `NET_BIND_SERVICE`.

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

```bash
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

```text
run.sh:1:1 warning docker -v /var/run/docker.sock gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
run.sh:4:1 warning docker --net=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
```

The command line asks the daemon for each of them: the socket and `/` as
`Binds`, `host` as the network, IPC, UTS and user namespace modes, the
capability in `CapAdd`, `seccomp=unconfined` in `SecurityOpt`.

## What is not reported

- Options after the image: they are the container's command, not
  docker's.
- `docker exec`, which is not checked.
- A volume of a directory of the project.

```bash
docker run img --privileged
docker exec --privileged c sh
docker run -v "$PWD:/work" img
```

Given after the image, `--privileged --pid=host` reach the container as
its command (`Cmd`): the daemon is asked for no privilege and no host
namespace.

## Resources

- [Docker Engine security](https://docs.docker.com/engine/security/)
- [OWASP: Docker Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Docker_Security_Cheat_Sheet.html)
