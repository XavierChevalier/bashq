package dockerprivileged

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestDockerPrivileged(t *testing.T) {
	checktest.Cases(t, "docker-privileged", "", []checktest.Case{
		{"privileged", "docker run --privileged alpine sh\n", "1:(top level)"},
		{"docker socket", "docker run -v /var/run/docker.sock:/var/run/docker.sock ci\ndocker run --volume=/run/docker.sock:/s ci\ndocker run -v/var/run/docker.sock:/s ci\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"root of the host", "podman run -v /:/host alpine\ndocker run --mount type=bind,source=/,target=/host alpine\n", "1:(top level) 2:(top level)"},
		{"host namespaces", "f() {\n  docker run --pid=host --net host alpine\n  docker create --network=host --userns=host x\n}\n", "2:f 3:f"},
		{"capabilities and profiles", "docker run --cap-add=SYS_ADMIN x\ndocker run --cap-add ALL x\ndocker container run --security-opt seccomp=unconfined x\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"safe containers", "docker run --rm -v \"$PWD:/src\" -e HOME=/tmp --network ci-net -p 8080:80 nginx\ndocker run --cap-add=NET_BIND_SERVICE x\ndocker run --privileged=false x\n", ""},
		{"after the image", "docker run alpine echo --privileged\ndocker exec --privileged c sh\n", ""},
	})
	fs, _ := checktest.Findings(t, "docker-privileged", "docker run --privileged --pid=host alpine\n", "")
	if f := fs[0]; f.Message != "docker --privileged, --pid=host gives the container root access to the host: drop it, and add only the capabilities the container needs" {
		t.Errorf("message = %q", f.Message)
	}
}
