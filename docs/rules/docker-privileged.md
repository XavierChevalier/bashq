[Documentation](../README.md) › [Rules](README.md) › `docker-privileged`

# docker-privileged

| Reports | Default |
| --- | --- |
| a container with root access to the host | on |

`docker run` or `docker create` (also `docker container run`, `podman`,
`nerdctl`) gives the container root access to the host:

- `--privileged`;
- the Docker socket mounted (`-v /var/run/docker.sock:…`, `--mount
  source=/run/docker.sock,…`, the Podman socket), which lets the container
  start a privileged container of its own, or the root of the host
  (`-v /:/host`);
- the host's namespaces: `--pid=host`, `--net=host`, `--network host`,
  `--ipc=host`, `--uts=host`, `--userns=host`;
- capabilities that amount to root: `--cap-add=ALL`, `SYS_ADMIN`,
  `SYS_PTRACE`, `SYS_MODULE`;
- protections turned off: `--security-opt seccomp=unconfined`,
  `apparmor=unconfined`, `label=disable`, `systempaths=unconfined`.

```text
ci.sh:21:1 warning docker --privileged, --pid=host gives the container root access to the host: drop it, and add only the capabilities the container needs [docker-privileged]
```

The options are read up to the image: what follows is the container's
command. `docker exec` is not checked.

**Fix it.** Drop the option, and add only what the container needs:
`--cap-add=NET_BIND_SERVICE`, a volume of the one directory it works on, a
user network. To build images in CI, use a rootless builder (BuildKit
rootless, kaniko, buildah) rather than the host's socket.
