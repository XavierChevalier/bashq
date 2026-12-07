package dockerprivileged

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "docker-privileged",
		Summary:        "a container with root access to the host",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(dockerPrivilegedCheck)
}

// dockerPrivilegedValueOpts are the options of docker run followed by a
// value, so that the image, which ends the options, can be found.
var dockerPrivilegedValueOpts = check.SecurityhostSet("-v --volume --mount -e --env --env-file -p --publish --name -w --workdir " +
	"-u --user --network --net --pid --ipc --uts --userns --cgroupns --cap-add --cap-drop --security-opt --entrypoint " +
	"-l --label --label-file --device --tmpfs -h --hostname --add-host --dns --dns-search --restart --log-driver --log-opt " +
	"-m --memory --memory-swap --cpus --cpu-shares -c --platform --pull --gpus --ulimit --shm-size --runtime " +
	"--health-cmd --health-interval --stop-signal --stop-timeout --mac-address --ip --ip6 --link --volumes-from " +
	"--group-add --sysctl --cidfile --expose -a --attach --network-alias --pids-limit --isolation --cgroup-parent")

// dockerPrivilegedCheck reports containers given root access to the host:
// --privileged, the Docker socket or / mounted, the host's PID, network,
// IPC or user namespace, ALL or SYS_ADMIN capabilities, seccomp or
// AppArmor turned off.
func dockerPrivilegedCheck(in *check.Inspector) {
	if !in.On("docker-privileged") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := check.Command(c)
		if name != "docker" && name != "podman" && name != "nerdctl" {
			return true
		}
		words := make([]string, len(args))
		for i, w := range args {
			words[i], _ = check.Static(w)
		}
		// docker run, docker create, docker container run.
		i := 0
		if i < len(words) && words[i] == "container" {
			i++
		}
		if i >= len(words) || (words[i] != "run" && words[i] != "create") {
			return true
		}
		var found []string
		for i++; i < len(words); i++ {
			opt, value, glued := words[i], "", false
			if !strings.HasPrefix(opt, "-") {
				break // the image: what follows is the container's command
			}
			if k := strings.Index(opt, "="); k > 0 && strings.HasPrefix(opt, "--") {
				opt, value, glued = opt[:k], opt[k+1:], true
			} else if len(opt) > 2 && !strings.HasPrefix(opt, "--") && dockerPrivilegedValueOpts[opt[:2]] {
				opt, value, glued = opt[:2], opt[2:], true // -v/x:/y
			}
			if dockerPrivilegedValueOpts[opt] && !glued && i+1 < len(words) {
				i++
				value = words[i]
			}
			if why := dockerPrivilegedRisk(opt, value); why != "" {
				found = append(found, why)
			}
		}
		if len(found) > 0 {
			in.Add("docker-privileged", c.Pos(), 1, fmt.Sprintf("%s %s gives the container root access to the host: drop it, and add only the capabilities the container needs", name, strings.Join(found, ", ")))
		}
		return true
	})
}

// dockerPrivilegedRisk describes an option of docker run that opens the
// host to the container, or returns "".
func dockerPrivilegedRisk(opt, value string) string {
	switch opt {
	case "--privileged":
		if value == "" || value == "true" {
			return "--privileged"
		}
	case "-v", "--volume":
		if src, _, _ := strings.Cut(value, ":"); dockerPrivilegedHostPath(src) {
			return opt + " " + src
		}
	case "--mount":
		for _, field := range strings.Split(value, ",") {
			k, v, _ := strings.Cut(field, "=")
			if (k == "source" || k == "src") && dockerPrivilegedHostPath(v) {
				return "--mount " + v
			}
		}
	case "--pid", "--ipc", "--userns", "--uts":
		if value == "host" {
			return opt + "=host"
		}
	case "--net", "--network":
		if value == "host" {
			return opt + "=host"
		}
	case "--cap-add":
		switch strings.TrimPrefix(strings.ToUpper(value), "CAP_") {
		case "ALL", "SYS_ADMIN", "SYS_PTRACE", "SYS_MODULE":
			return "--cap-add=" + value
		}
	case "--security-opt":
		switch strings.ReplaceAll(value, ":", "=") {
		case "seccomp=unconfined", "apparmor=unconfined", "label=disable", "systempaths=unconfined":
			return "--security-opt " + value
		}
	}
	return ""
}

// dockerPrivilegedHostPath is a host path whose mount gives the host away: the
// Docker socket, or the root of the host.
func dockerPrivilegedHostPath(p string) bool {
	switch strings.TrimSuffix(p, "/") {
	case "/var/run/docker.sock", "/run/docker.sock", "/run/podman/podman.sock", "":
		return p != ""
	}
	return false
}
