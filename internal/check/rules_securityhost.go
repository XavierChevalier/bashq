package check

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	registerFileCheck(securityhostPermissions)
	registerFileCheck(securityhostMktemp)
	registerFileCheck(securityhostPathEntries)
	registerFileCheck(securityhostSource)
	registerFileCheck(securityhostArchives)
	registerFileCheck(securityhostUnauthenticated)
	registerFileCheck(securityhostUnpinned)
	registerFileCheck(securityhostInstallScripts)
	registerFileCheck(securityhostDocker)
	registerFileCheck(securityhostIPs)
	registerFileCheck(securityhostURIs)
	registerFileCheck(securityhostSudo)
}

// securityhostSudo reports sudo in a script: in the middle of a run it
// asks for a password (and fails at once with no terminal, as in CI), or,
// with cached credentials, runs as root without the reader of the script
// noticing. Not reported: re-running the whole
// script as root (exec sudo "$0" "$@"), and the credential checks a
// script does up front (sudo -v, sudo -n true, sudo -k, sudo -l). A sudo
// that is an argument (ssh host sudo …) runs elsewhere and is not read.
func securityhostSudo(in *inspector) {
	if !in.on("sudo-in-script") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		args := c.Args
		if v, _ := static(args[0]); v == "exec" || v == "command" {
			args = args[1:]
		}
		if len(args) == 0 {
			return true
		}
		if v, _ := static(args[0]); path.Base(v) != "sudo" {
			return true
		}
		if securityhostSudoExempt(args[1:]) {
			return true
		}
		in.add("sudo-in-script", c.Pos(), 1, "sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo \"$0\" \"$@\" at the top), or say which privilege it needs")
		return true
	})
}

// securityhostSudoExempt reports whether the arguments of sudo re-run the
// script itself, or only check the credentials.
func securityhostSudoExempt(args []*syntax.Word) bool {
	for i := 0; i < len(args); i++ {
		w := args[i]
		v, ok := static(w)
		if ok && sudoValueOptions[v] {
			i++ // sudo -u app: the value is no command
			continue
		}
		if ok && strings.HasPrefix(v, "-") {
			switch v {
			case "-v", "--validate", "-k", "--reset-timestamp", "-K", "--remove-timestamp", "-l", "--list":
				return true
			}
			if v == "-n" && i+1 < len(args) {
				if next, _ := static(args[i+1]); next == "true" || next == ":" {
					return true
				}
			}
			continue
		}
		// The command: the script itself?
		text := securityhostWordText(w)
		return text == `"$0"` || text == "$0" || strings.Contains(text, "BASH_SOURCE")
	}
	return false
}

var securityhostURL = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"'<>]+`)

// securityhostURIs reports a URL written again in a file: when it
// changes, every copy has to be found. The literal start of a word counts
// (https://x.io/dl/ in "https://x.io/dl/$version"), so a base URL
// followed by different expansions is reported too. Heredoc bodies, which are text,
// and comments are not read.
func securityhostURIs(in *inspector) {
	if !in.on("hardcoded-uri") {
		return
	}
	first := map[string]int{}
	check := func(w *syntax.Word) {
		for _, url := range securityhostURL.FindAllString(prefix(w), -1) {
			line := int(w.Pos().Line())
			if at, ok := first[url]; ok && at != line {
				in.add("hardcoded-uri", w.Pos(), 1, fmt.Sprintf("%s is written again (first on line %d): make it a constant", url, at))
				continue
			}
			if _, ok := first[url]; !ok {
				first[url] = line
			}
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Redirect:
			if c.Hdoc == nil && c.Word != nil {
				check(c.Word)
			}
			return false
		case *syntax.Word:
			check(c)
		}
		return true
	})
}

var (
	securityhostIPv4 = regexp.MustCompile(`(^|[^0-9.])((\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3}))([^0-9.]|$)`)
	// securityhostIPv6 matches the full form and the compressed one (::),
	// with at least one digit, so that a::b or dead::beef in a function
	// name is no address.
	securityhostIPv6        = regexp.MustCompile(`(^|[^\w:.])(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,6}(:[0-9a-fA-F]{1,4}){1,6}|([0-9a-fA-F]{1,4}:){1,7}:)([^\w:.]|$)`)
	securityhostVersionName = regexp.MustCompile(`(?i)version|^v(er)?$`)
)

// securityhostIPs reports IP addresses written in the code, in arguments,
// assignments, URLs and heredoc bodies: when the host moves, every copy
// has to be found. Not reported: addresses that mean the same everywhere
// (0.0.0.0, 127.x, 255.255.255.255, 169.254.169.254, ::, ::1), netmasks
// (255.255.255.0), the documentation ranges (192.0.2.x, 198.51.100.x,
// 203.0.113.x, 2001:db8::), and versions (v1.2.3.4, the value of a
// --version option or of a VERSION variable). One finding per line.
func securityhostIPs(in *inspector) {
	if !in.on("hardcoded-ip") {
		return
	}
	versions := map[*syntax.Word]bool{}
	reported := map[int]bool{}
	scan := func(pos syntax.Pos, text string) {
		ip := securityhostFindIP(text)
		if ip == "" || reported[int(pos.Line())] {
			return
		}
		reported[int(pos.Line())] = true
		in.add("hardcoded-ip", pos, 1, fmt.Sprintf("%s is an IP address written in the code: take it from the configuration, or use a DNS name", ip))
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CallExpr:
			for i := 1; i < len(c.Args); i++ {
				if prev, _ := static(c.Args[i-1]); strings.Contains(strings.ToLower(prev), "version") {
					versions[c.Args[i]] = true
				}
			}
		case *syntax.Assign:
			if c.Name != nil && c.Value != nil && securityhostVersionName.MatchString(c.Name.Value) {
				versions[c.Value] = true
			}
		case *syntax.Word:
			return !versions[c]
		case *syntax.Lit:
			scan(c.Pos(), c.Value)
		case *syntax.SglQuoted:
			scan(c.Pos(), c.Value)
		}
		return true
	})
}

// securityhostFindIP returns the first address of text that is worth
// reporting, or "".
func securityhostFindIP(text string) string {
	for _, m := range securityhostIPv4.FindAllStringSubmatchIndex(text, -1) {
		ip := text[m[4]:m[5]]
		if m[2] < m[3] { // the character before: a version or a name, v1.2.3.4, app-1.2.3.4
			if before := text[m[2]]; before == 'v' || before == 'V' || before == '-' || before == '_' ||
				(before >= 'a' && before <= 'z') || (before >= 'A' && before <= 'Z') {
				continue
			}
		}
		if securityhostReportableIPv4(text, m) {
			return ip
		}
	}
	for _, m := range securityhostIPv6.FindAllStringSubmatch(text, -1) {
		ip := m[2]
		lower := strings.ToLower(ip)
		if strings.ContainsAny(ip, "0123456789") && lower != "::1" && !strings.HasPrefix(lower, "2001:db8:") {
			return ip
		}
	}
	return ""
}

// securityhostReportableIPv4 reports whether a matched IPv4 address is a
// real address of some host: valid octets, not a special one.
func securityhostReportableIPv4(text string, m []int) bool {
	var octets [4]int
	for k := range octets {
		n, err := strconv.Atoi(text[m[6+2*k]:m[7+2*k]])
		if err != nil || n > 255 {
			return false
		}
		octets[k] = n
	}
	switch {
	case octets == [4]int{0, 0, 0, 0}, octets[0] == 127, octets[0] == 255,
		octets == [4]int{169, 254, 169, 254},
		octets[0] == 192 && octets[1] == 0 && octets[2] == 2,
		octets[0] == 198 && octets[1] == 51 && octets[2] == 100,
		octets[0] == 203 && octets[1] == 0 && octets[2] == 113:
		return false
	}
	return true
}

// securityhostDockerValueOpts are the options of docker run followed by a
// value, so that the image, which ends the options, can be found.
var securityhostDockerValueOpts = securityhostSet("-v --volume --mount -e --env --env-file -p --publish --name -w --workdir " +
	"-u --user --network --net --pid --ipc --uts --userns --cgroupns --cap-add --cap-drop --security-opt --entrypoint " +
	"-l --label --label-file --device --tmpfs -h --hostname --add-host --dns --dns-search --restart --log-driver --log-opt " +
	"-m --memory --memory-swap --cpus --cpu-shares -c --platform --pull --gpus --ulimit --shm-size --runtime " +
	"--health-cmd --health-interval --stop-signal --stop-timeout --mac-address --ip --ip6 --link --volumes-from " +
	"--group-add --sysctl --cidfile --expose -a --attach --network-alias --pids-limit --isolation --cgroup-parent")

// securityhostDocker reports containers given root access to the host:
// --privileged, the Docker socket or / mounted, the host's PID, network,
// IPC or user namespace, ALL or SYS_ADMIN capabilities, seccomp or
// AppArmor turned off.
func securityhostDocker(in *inspector) {
	if !in.on("docker-privileged") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := command(c)
		if name != "docker" && name != "podman" && name != "nerdctl" {
			return true
		}
		words := make([]string, len(args))
		for i, w := range args {
			words[i], _ = static(w)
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
			} else if len(opt) > 2 && !strings.HasPrefix(opt, "--") && securityhostDockerValueOpts[opt[:2]] {
				opt, value, glued = opt[:2], opt[2:], true // -v/x:/y
			}
			if securityhostDockerValueOpts[opt] && !glued && i+1 < len(words) {
				i++
				value = words[i]
			}
			if why := securityhostDockerRisk(opt, value); why != "" {
				found = append(found, why)
			}
		}
		if len(found) > 0 {
			in.add("docker-privileged", c.Pos(), 1, fmt.Sprintf("%s %s gives the container root access to the host: drop it, and add only the capabilities the container needs", name, strings.Join(found, ", ")))
		}
		return true
	})
}

// securityhostDockerRisk describes an option of docker run that opens the
// host to the container, or returns "".
func securityhostDockerRisk(opt, value string) string {
	switch opt {
	case "--privileged":
		if value == "" || value == "true" {
			return "--privileged"
		}
	case "-v", "--volume":
		if src, _, _ := strings.Cut(value, ":"); securityhostHostPath(src) {
			return opt + " " + src
		}
	case "--mount":
		for _, field := range strings.Split(value, ",") {
			k, v, _ := strings.Cut(field, "=")
			if (k == "source" || k == "src") && securityhostHostPath(v) {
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

// securityhostHostPath is a host path whose mount gives the host away: the
// Docker socket, or the root of the host.
func securityhostHostPath(p string) bool {
	switch strings.TrimSuffix(p, "/") {
	case "/var/run/docker.sock", "/run/docker.sock", "/run/podman/podman.sock", "":
		return p != ""
	}
	return false
}

// securityhostInstallCommands are, per JavaScript package manager, the
// subcommands that install and run the install scripts of dependencies.
// A bare yarn installs too. pnpm is not there: since version 10 it runs
// only the scripts of the dependencies listed in onlyBuiltDependencies.
var securityhostInstallCommands = map[string][]string{
	"npm":  {"install", "i", "ci", "add", "install-test", "it"},
	"yarn": {"install", "add", ""},
}

// securityhostInstallScripts reports npm and yarn installs without
// --ignore-scripts: every dependency, and its dependencies, can run code
// on the machine at install time (preinstall, postinstall). A file that
// turns the scripts off for good (npm_config_ignore_scripts=true, npm
// config set ignore-scripts true) is not reported.
func securityhostInstallScripts(in *inspector) {
	if !in.on("npm-install-scripts") {
		return
	}
	var installs []*syntax.CallExpr
	ignored := false
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Assign:
			if c.Name != nil && strings.EqualFold(c.Name.Value, "npm_config_ignore_scripts") {
				if v, _ := static(c.Value); v == "true" || v == "1" {
					ignored = true
				}
			}
		case *syntax.CallExpr:
			name, args := command(c)
			subs, ok := securityhostInstallCommands[name]
			if !ok {
				return true
			}
			var words []string
			for _, w := range args {
				v, _ := static(w)
				words = append(words, v)
			}
			if name == "npm" && len(words) >= 4 && words[0] == "config" && words[1] == "set" && words[2] == "ignore-scripts" && words[3] == "true" {
				ignored = true
				return true
			}
			sub := ""
			for _, v := range words {
				if !strings.HasPrefix(v, "-") {
					sub = v
					break
				}
			}
			if !securityhostContains(subs, sub) {
				return true
			}
			for _, v := range words {
				if v == "--ignore-scripts" || v == "--ignore-scripts=true" {
					return true
				}
			}
			installs = append(installs, c)
		}
		return true
	})
	if ignored {
		return
	}
	for _, c := range installs {
		name, _ := command(c)
		in.add("npm-install-scripts", c.Pos(), 1, fmt.Sprintf("%s install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself", name))
	}
}

// securityhostManager describes how a package manager installs, and what a
// pinned package looks like.
type securityhostManager struct {
	install   []string          // the subcommands that install: install, add
	prefixes  []string          // words before the subcommand: yarn global add
	valueOpts map[string]bool   // the options followed by a value
	pinned    func(string) bool // a package spelled with its version
	pinAll    []string          // options that pin every package (gem -v)
	example   string            // how to pin, for the message; %s is the first package
	skip      func(string) bool // operands that are not package names
}

func securityhostSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

// securityhostLocal is an operand that names a file or a directory, not a
// package of a registry: ./x.deb, /tmp/a.rpm, ., requirements.
func securityhostLocal(pkg string) bool {
	return strings.ContainsAny(pkg, "/") || pkg == "." || strings.HasSuffix(pkg, ".deb") || strings.HasSuffix(pkg, ".rpm")
}

var securityhostManagers = map[string]securityhostManager{}

func init() {
	apt := securityhostManager{
		install:   []string{"install"},
		valueOpts: securityhostSet("-o -t -c --target-release --option --config-file"),
		pinned:    func(p string) bool { return strings.Contains(p, "=") },
		example:   "%s=<version>",
		skip:      securityhostLocal,
	}
	rpm := securityhostManager{
		install:   []string{"install"},
		valueOpts: securityhostSet("--enablerepo --disablerepo --releasever --installroot -c --config --setopt -x --exclude"),
		pinned:    securityhostVersionSuffix,
		example:   "%s-<version>",
		skip:      securityhostLocal,
	}
	npm := securityhostManager{
		install:   []string{"install", "i", "add"},
		valueOpts: securityhostSet("--registry --prefix -w --workspace --cache --tag"),
		pinned:    func(p string) bool { return strings.LastIndex(p, "@") > 0 },
		example:   "%s@<version>",
		skip: func(p string) bool {
			return securityhostLocal(p) || strings.Contains(p, "://") || strings.HasSuffix(p, ".tgz")
		},
	}
	for _, name := range []string{"apt-get", "apt"} {
		securityhostManagers[name] = apt
	}
	for _, name := range []string{"yum", "dnf", "microdnf"} {
		securityhostManagers[name] = rpm
	}
	securityhostManagers["apk"] = securityhostManager{
		install:   []string{"add"},
		valueOpts: securityhostSet("-t --virtual -X --repository -p --root --arch"),
		pinned:    func(p string) bool { return strings.ContainsAny(p, "=~") },
		example:   "%s=<version>",
		skip:      securityhostLocal,
	}
	pip := securityhostManager{
		install: []string{"install"},
		valueOpts: securityhostSet("-r --requirement -c --constraint -e --editable -i --index-url --extra-index-url " +
			"-f --find-links -t --target --prefix --root --trusted-host --platform --python-version " +
			"--implementation --abi --no-binary --only-binary --progress-bar --cache-dir --src"),
		pinned: func(p string) bool {
			return strings.Contains(p, "==") || strings.Contains(p, "~=") || strings.Contains(p, "@") ||
				strings.HasSuffix(p, ".whl") || strings.HasSuffix(p, ".tar.gz") || strings.HasSuffix(p, ".zip")
		},
		example: "%s==<version>",
		skip:    securityhostLocal,
	}
	for _, name := range []string{"pip", "pip3"} {
		securityhostManagers[name] = pip
	}
	securityhostManagers["npm"] = npm
	yarn := npm
	yarn.install = []string{"add"}
	yarn.prefixes = []string{"global"}
	securityhostManagers["yarn"] = yarn
	pnpm := npm
	pnpm.install = []string{"add"}
	securityhostManagers["pnpm"] = pnpm
	securityhostManagers["gem"] = securityhostManager{
		install:   []string{"install"},
		valueOpts: securityhostSet("-i --install-dir -n --bindir --source -s"),
		pinned:    func(p string) bool { return strings.Contains(p, ":") },
		pinAll:    []string{"-v", "--version"},
		example:   "-v <version>",
		skip:      securityhostLocal,
	}
	securityhostManagers["go"] = securityhostManager{
		install:   []string{"install"},
		valueOpts: securityhostSet("-o -tags -ldflags -gcflags -mod"),
		pinned:    func(p string) bool { return strings.Contains(p, "@") && !strings.HasSuffix(p, "@latest") },
		example:   "%s@<version>",
		skip:      func(p string) bool { return strings.HasPrefix(p, ".") },
	}
	securityhostManagers["cargo"] = securityhostManager{
		install: []string{"install"},
		valueOpts: securityhostSet("--path --git --branch --tag --rev --root --registry --index --features -F " +
			"--target -j --jobs --bin --example --profile"),
		pinned:  func(p string) bool { return strings.Contains(p, "@") },
		pinAll:  []string{"--version", "--vers"},
		example: "--version <version>",
	}
}

// securityhostVersionSuffix is an rpm name with its version: nginx-1.20.1.
func securityhostVersionSuffix(p string) bool {
	for i := 0; i+1 < len(p); i++ {
		if p[i] == '-' && p[i+1] >= '0' && p[i+1] <= '9' {
			return true
		}
	}
	return false
}

// securityhostUnpinned reports packages installed without a version: the
// same script installs different code from one run to the next, and a
// compromised release gets in unnoticed.
func securityhostUnpinned(in *inspector) {
	if !in.on("unpinned-dependency") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := command(c)
		if strings.HasPrefix(name, "python") && len(args) >= 2 {
			// python3 -m pip install …
			if m, _ := static(args[0]); m == "-m" {
				if mod, _ := static(args[1]); mod == "pip" {
					name, args = "pip", args[2:]
				}
			}
		}
		m, ok := securityhostManagers[name]
		if !ok {
			return true
		}
		if pkgs := securityhostUnpinnedPackages(m, args); len(pkgs) > 0 {
			example := m.example
			if strings.Contains(example, "%s") {
				// go install x@latest: the version takes the place of latest.
				example = fmt.Sprintf(example, strings.TrimSuffix(pkgs[0], "@latest"))
			}
			in.add("unpinned-dependency", c.Pos(), 1, fmt.Sprintf("%s installs %s without a version: pin it (%s), so that every run installs the same code", name, strings.Join(pkgs, ", "), example))
		}
		return true
	})
}

// securityhostUnpinnedPackages returns the operands of an install that
// name a package without a version.
func securityhostUnpinnedPackages(m securityhostManager, args []*syntax.Word) []string {
	var operands []string
	for i := 0; i < len(args); i++ {
		v, ok := static(args[i])
		if !ok {
			return nil // a package list from a variable: not judged
		}
		if strings.HasPrefix(v, "-") {
			for _, all := range m.pinAll {
				if v == all || strings.HasPrefix(v, all+"=") {
					return nil
				}
			}
			if m.valueOpts[v] {
				i++
			}
			continue
		}
		operands = append(operands, v)
	}
	for len(operands) > 0 && securityhostContains(m.prefixes, operands[0]) {
		operands = operands[1:]
	}
	if len(operands) == 0 || !securityhostContains(m.install, operands[0]) {
		return nil
	}
	var out []string
	for _, p := range operands[1:] {
		if !m.pinned(p) && (m.skip == nil || !m.skip(p)) {
			out = append(out, p)
		}
	}
	return out
}

func securityhostContains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// securityhostInsecureFlags are, per package manager, the options that
// install packages whose signature was not checked.
var securityhostInsecureFlags = map[string][]string{
	"apt":      {"--allow-unauthenticated", "--allow-insecure-repositories", "--allow-downgrades-unauthenticated", "--force-yes"},
	"apt-get":  {"--allow-unauthenticated", "--allow-insecure-repositories", "--force-yes"},
	"aptitude": {"--allow-untrusted"},
	"yum":      {"--nogpgcheck"},
	"dnf":      {"--nogpgcheck", "--no-gpgchecks"},
	"microdnf": {"--nogpgcheck"},
	"zypper":   {"--no-gpg-checks", "--gpg-auto-import-keys"},
	"rpm":      {"--nosignature", "--nodigest", "--nogpgcheck"},
	"apk":      {"--allow-untrusted"},
}

// securityhostInsecureAptOptions are apt -o settings that turn the
// signature check off.
var securityhostInsecureAptOptions = []string{
	"Acquire::AllowInsecureRepositories=true", "Acquire::AllowInsecureRepositories=1",
	"APT::Get::AllowUnauthenticated=true", "APT::Get::AllowUnauthenticated=1",
}

// securityhostUnauthenticated reports packages installed without checking
// their signature: apt-get --allow-unauthenticated, yum --nogpgcheck,
// rpm --nosignature, a [trusted=yes] repository, and apt-key add, which
// trusts a key for every repository of the host.
func securityhostUnauthenticated(in *inspector) {
	if !in.on("unauthenticated-packages") {
		return
	}
	report := func(pos syntax.Pos, what string) {
		in.add("unauthenticated-packages", pos, 1, what+" installs packages without checking their signature: keep the check, and add the repository's key with signed-by")
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CallExpr:
			name, args := command(c)
			if name == "apt-key" {
				if len(args) > 0 {
					if v, _ := static(args[0]); v == "add" || v == "adv" {
						in.add("unauthenticated-packages", c.Pos(), 1, "apt-key "+v+" trusts the key for every repository of the host: put it in /etc/apt/keyrings and name it with signed-by")
					}
				}
				return true
			}
			flags, ok := securityhostInsecureFlags[name]
			if !ok {
				return true
			}
			for i, w := range args {
				v, _ := static(w)
				for _, f := range flags {
					if v == f || strings.HasPrefix(v, f+"=") {
						report(c.Pos(), name+" "+f)
						return true
					}
				}
				if strings.HasPrefix(name, "apt") && (v == "-o" || strings.HasPrefix(v, "-o")) {
					opt := strings.TrimPrefix(v, "-o")
					if opt == "" && i+1 < len(args) {
						opt, _ = static(args[i+1])
					}
					for _, bad := range securityhostInsecureAptOptions {
						if strings.EqualFold(opt, bad) {
							report(c.Pos(), name+" -o "+opt)
							return true
						}
					}
				}
			}
		case *syntax.Lit:
			if strings.Contains(c.Value, "trusted=yes") {
				report(c.Pos(), "a [trusted=yes] repository")
			}
		case *syntax.SglQuoted:
			if strings.Contains(c.Value, "trusted=yes") {
				report(c.Pos(), "a [trusted=yes] repository")
			}
		}
		return true
	})
}

// securityhostTarArgs is what bashq reads in the arguments of tar.
type securityhostTarArgs struct {
	extract  bool
	absolute bool         // -P, --absolute-names
	file     *syntax.Word // -f FILE, --file=FILE; nil for stdin
}

// securityhostParseTar reads the arguments of tar, in its three styles:
// tar xzf a.tgz, tar -xzf a.tgz, tar --extract --file=a.tgz.
func securityhostParseTar(args []*syntax.Word) securityhostTarArgs {
	var t securityhostTarArgs
	for i := 0; i < len(args); i++ {
		v, ok := static(args[i])
		if !ok {
			continue
		}
		cluster := ""
		switch {
		case v == "--extract" || v == "--get":
			t.extract = true
		case v == "--absolute-names":
			t.absolute = true
		case v == "--file" && i+1 < len(args):
			i++
			t.file = args[i]
		case strings.HasPrefix(v, "--file="):
			t.file = args[i] // --file=a.tgz: the word holds the name
		case strings.HasPrefix(v, "--"):
		case strings.HasPrefix(v, "-"):
			cluster = v[1:]
		case i == 0:
			cluster = v // the old style: tar xzf a.tgz
		}
		for j, r := range cluster {
			switch r {
			case 'x':
				t.extract = true
			case 'P':
				t.absolute = true
			case 'f':
				if j == len(cluster)-1 && i+1 < len(args) {
					i++
					t.file = args[i]
				}
			}
		}
	}
	return t
}

// securityhostArchives reports archives extracted without care:
//
//   - tar -P, which extracts absolute paths and .. as they are, so an
//     archive can write anywhere on the host;
//   - an archive downloaded (curl -o, wget -O) then extracted (tar x,
//     unzip) with no check of a checksum or signature in between, in
//     source order: a compromised server or a cut download unpacks
//     whatever it sent;
//   - a download piped straight into tar.
func securityhostArchives(in *inspector) {
	if !in.on("archive-extraction") {
		return
	}
	type event struct {
		kind byte // 'd'ownload, 'v'erify, 'x'tract
		file string
		pos  syntax.Pos
	}
	var events []event
	inPipe := map[*syntax.BinaryCmd]bool{}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.BinaryCmd:
			if (c.Op != syntax.Pipe && c.Op != syntax.PipeAll) || inPipe[c] {
				return true
			}
			stages := pipeline(c, inPipe)
			fetched := false
			for _, s := range stages {
				if downloads(s) {
					fetched = true
					continue
				}
				call, ok := s.Cmd.(*syntax.CallExpr)
				if !ok || !fetched {
					continue
				}
				if name, args := command(call); name == "tar" || name == "bsdtar" {
					if t := securityhostParseTar(args); t.extract && (t.file == nil || securityhostWordText(t.file) == "-") {
						in.add("archive-extraction", c.Pos(), 1, "a download is extracted as it arrives, unchecked: download it to a file, verify its checksum or signature (sha256sum -c), then extract it")
					}
				}
			}
		case *syntax.CallExpr:
			name, args := command(c)
			switch name {
			case "tar", "bsdtar":
				t := securityhostParseTar(args)
				if t.extract && t.absolute {
					in.add("archive-extraction", c.Pos(), 1, "tar -P extracts absolute paths and .. as they are: the archive can write anywhere; drop -P")
				}
				if t.extract && t.file != nil {
					events = append(events, event{'x', strings.TrimPrefix(securityhostWordText(t.file), "--file="), c.Pos()})
				}
			case "unzip":
				for _, w := range args {
					if v, ok := static(w); !ok || !strings.HasPrefix(v, "-") {
						events = append(events, event{'x', securityhostWordText(w), c.Pos()})
						break
					}
				}
			case "curl", "wget":
				if f := securityhostDownloadedFile(name, args); f != "" {
					events = append(events, event{'d', f, c.Pos()})
				}
			case "sha1sum", "sha224sum", "sha256sum", "sha384sum", "sha512sum", "shasum", "b2sum", "md5sum", "cksum", "gpgv", "cosign", "minisign":
				events = append(events, event{'v', "", c.Pos()})
			case "gpg", "gpg2", "openssl":
				for _, w := range args {
					if v, _ := static(w); v == "--verify" || v == "-verify" {
						events = append(events, event{'v', "", c.Pos()})
						break
					}
				}
			}
		}
		return true
	})
	sort.SliceStable(events, func(i, j int) bool { return events[i].pos.Offset() < events[j].pos.Offset() })
	downloaded := map[string]bool{}
	for _, e := range events {
		switch e.kind {
		case 'd':
			downloaded[e.file] = true
		case 'v':
			downloaded = map[string]bool{} // a check covers what came before
		case 'x':
			if downloaded[e.file] {
				in.add("archive-extraction", e.pos, 1, fmt.Sprintf("%s is extracted right after its download, unchecked: verify its checksum or signature first (sha256sum -c)", e.file))
				delete(downloaded, e.file)
			}
		}
	}
}

// securityhostDownloadedFile returns the file curl or wget writes, as the
// script spells it, or "" when it writes to standard output.
func securityhostDownloadedFile(name string, args []*syntax.Word) string {
	outShort, outLong := "o", "--output"
	if name == "wget" {
		outShort, outLong = "O", "--output-document"
	}
	url := ""
	remoteName := name == "wget"
	for i := 0; i < len(args); i++ {
		v, ok := static(args[i])
		if !ok {
			if strings.Contains(prefix(args[i]), "://") {
				url = prefix(args[i])
			}
			continue
		}
		switch {
		case v == outLong && i+1 < len(args):
			return securityhostStdout(securityhostWordText(args[i+1]))
		case strings.HasPrefix(v, outLong+"="):
			return securityhostStdout(strings.TrimPrefix(v, outLong+"="))
		case name == "curl" && (v == "-O" || v == "--remote-name"):
			remoteName = true
		case strings.HasPrefix(v, "--"):
		case strings.HasPrefix(v, "-") && len(v) > 1:
			cluster := v[1:]
			if k := strings.Index(cluster, outShort); k >= 0 {
				if k < len(cluster)-1 {
					return securityhostStdout(cluster[k+1:]) // -ofile, -O-
				}
				if i+1 < len(args) {
					return securityhostStdout(securityhostWordText(args[i+1]))
				}
			}
			if name == "curl" && strings.Contains(cluster, "O") {
				remoteName = true
			}
		case strings.Contains(v, "://"):
			url = v
		}
	}
	if remoteName && url != "" {
		base := url[strings.LastIndex(url, "/")+1:]
		if i := strings.IndexAny(base, "?#"); i >= 0 {
			base = base[:i]
		}
		return base
	}
	return ""
}

func securityhostStdout(file string) string {
	if file == "-" {
		return ""
	}
	return file
}

// securityhostWordText returns a word as the script spells it.
func securityhostWordText(w *syntax.Word) string {
	var b strings.Builder
	syntax.NewPrinter().Print(&b, w)
	return b.String()
}

// securityhostSourcePath returns the path a source command reads, as the
// script writes it without its double quotes: lib/$name.sh, not just its
// literal start lib/.
func securityhostSourcePath(w *syntax.Word, literal string) string {
	if len(w.Parts) == 1 {
		if dq, ok := w.Parts[0].(*syntax.DblQuoted); ok {
			text := securityhostWordText(&syntax.Word{Parts: dq.Parts})
			if !strings.ContainsAny(text, "\"' \t\n") {
				return text
			}
		}
	}
	if text := securityhostWordText(w); !strings.ContainsAny(text, "\"' \t\n") {
		return text
	}
	return firstField(literal)
}

// securityhostSource reports source and . of a file any user can write
// (/tmp/env.sh) or of a relative path, which resolves from the current
// directory (and, for a bare name, the PATH), not from the script's.
func securityhostSource(in *inspector) {
	if !in.on("source-from-untrusted") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) < 2 {
			return true
		}
		if name, _ := static(c.Args[0]); name != "source" && name != "." {
			return true
		}
		w := c.Args[1]
		p := prefix(w)
		path := securityhostSourcePath(w, p)
		for _, dir := range publicDirs {
			if strings.HasPrefix(p, dir) {
				in.add("source-from-untrusted", c.Pos(), 1, fmt.Sprintf("%s sources %s, which any user can write: source files the script owns", c.Args[0].Lit(), path))
				return true
			}
		}
		// A path that starts with an expansion ($dir/lib.sh, "$(dirname
		// "$0")/lib.sh") is anchored by the script, or not judged; ~ is
		// the home directory.
		if p == "" || strings.HasPrefix(p, "/") || securityhostTilde(w) {
			return true
		}
		rel := strings.TrimPrefix(path, "./")
		in.add("source-from-untrusted", c.Pos(), 1, fmt.Sprintf("%s sources %s from the current directory, not from the script's: anchor it, %s \"$(dirname \"${BASH_SOURCE[0]}\")/%s\"", c.Args[0].Lit(), path, c.Args[0].Lit(), rel))
		return true
	})
}

// securityhostTilde reports whether a word starts with an unquoted ~,
// which the shell expands to a home directory.
func securityhostTilde(w *syntax.Word) bool {
	if len(w.Parts) == 0 {
		return false
	}
	lit, ok := w.Parts[0].(*syntax.Lit)
	return ok && strings.HasPrefix(lit.Value, "~")
}

// securityhostPathEntries reports an assignment to PATH with an empty
// entry (PATH=:/bin, PATH="$PATH:", a::b) or a relative one (., ./bin,
// bin, a quoted "~/bin", which env, xargs and sh read as relative): the shell then looks up
// commands in the current directory, where anyone who controls it can
// plant an ls. Entries that start with an expansion ($PATH, $HOME/bin)
// are not judged.
func securityhostPathEntries(in *inspector) {
	if !in.on("relative-path-entry") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		a, ok := n.(*syntax.Assign)
		if !ok || a.Name == nil || a.Name.Value != "PATH" || a.Value == nil {
			return true
		}
		for _, entry := range securityhostPathSplit(a.Value, a.Append) {
			if bad := securityhostBadEntry(entry); bad != "" {
				in.add("relative-path-entry", a.Pos(), 1, fmt.Sprintf("PATH has %s: commands are looked up in the current directory; use absolute directories only", bad))
				break
			}
		}
		return true
	})
}

// securityhostEntry is one entry of a PATH value: its text, whether it
// starts with an expansion, and whether its first character is quoted.
type securityhostEntry struct {
	text      string
	expansion bool // starts with $…, `…`
	quoted    bool // its first character is quoted
}

// securityhostPathSplit cuts the value of PATH at its colons. For PATH+=,
// the value is appended to the old one: its leading colon separates it
// from the old value and is no empty entry.
func securityhostPathSplit(w *syntax.Word, appended bool) []securityhostEntry {
	var entries []securityhostEntry
	cur := securityhostEntry{}
	started := false
	flush := func() {
		entries = append(entries, cur)
		cur = securityhostEntry{}
		started = false
	}
	text := func(s string, quoted bool) {
		for _, r := range s {
			if r == ':' {
				flush()
				continue
			}
			if !started {
				cur.quoted, started = quoted, true
			}
			cur.text += string(r)
		}
	}
	expansion := func() {
		if !started {
			cur.expansion, started = true, true
		}
		cur.text += "$"
	}
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			text(p.Value, false)
		case *syntax.SglQuoted:
			text(p.Value, true)
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if lit, ok := inner.(*syntax.Lit); ok {
					text(lit.Value, true)
				} else {
					expansion()
				}
			}
		default:
			expansion()
		}
	}
	flush()
	if appended && len(entries) > 1 && entries[0].text == "" {
		entries = entries[1:]
	}
	return entries
}

// securityhostBadEntry describes what is wrong with a PATH entry, or "".
func securityhostBadEntry(e securityhostEntry) string {
	switch {
	case e.expansion:
		return ""
	case e.text == "":
		return "an empty entry"
	case strings.HasPrefix(e.text, "/"):
		return ""
	case strings.HasPrefix(e.text, "~") && !e.quoted:
		return "" // expanded to the home directory, even after a colon
	}
	return fmt.Sprintf("the relative entry %s", e.text)
}

// securityhostMktemp reports mktemp -u (--dry-run): it prints a name that
// is free now and creates nothing, so another process can create the file
// before the script does.
func securityhostMktemp(in *inspector) {
	if !in.on("unsafe-mktemp") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		if name, args := command(c); name == "mktemp" {
			for _, w := range args {
				v, _ := static(w)
				if v == "--dry-run" || (strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "--") && strings.Contains(v, "u")) {
					in.add("unsafe-mktemp", c.Pos(), 1, "mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory)")
					break
				}
			}
		}
		return true
	})
}

// securityhostPermissions reports modes that let any user write: chmod 777,
// chmod o+w.
func securityhostPermissions(in *inspector) {
	if !in.on("permissive-permissions") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := command(c)
		switch name {
		case "chmod":
			for _, w := range args {
				v, ok := static(w)
				if !ok || strings.HasPrefix(v, "-") {
					continue
				}
				if securityhostWorldWritable(v) {
					in.add("permissive-permissions", c.Pos(), 1, fmt.Sprintf("chmod %s lets any user write: give write to the owner only (755, 644, u+w)", v))
				}
				break
			}
		case "install", "mkdir":
			if v := securityhostModeOption(args); v != "" && securityhostWorldWritable(v) {
				in.add("permissive-permissions", c.Pos(), 1, fmt.Sprintf("%s -m %s lets any user write: give write to the owner only (755, 644, u+w)", name, v))
			}
		case "umask":
			if len(args) == 1 {
				v, ok := static(args[0])
				if n, err := strconv.ParseUint(v, 8, 32); ok && err == nil && n&0o002 == 0 {
					in.add("permissive-permissions", c.Pos(), 1, fmt.Sprintf("umask %s lets any user write the files the script creates: use umask 022, or 077 for private files", v))
				}
			}
		}
		return true
	})
}

// securityhostModeOption returns the value of -m MODE, -mMODE, --mode MODE
// or --mode=MODE, or "".
func securityhostModeOption(args []*syntax.Word) string {
	for i, w := range args {
		v, ok := static(w)
		if !ok {
			continue
		}
		switch {
		case v == "-m" || v == "--mode":
			if i+1 < len(args) {
				next, _ := static(args[i+1])
				return next
			}
		case strings.HasPrefix(v, "--mode="):
			return strings.TrimPrefix(v, "--mode=")
		case strings.HasPrefix(v, "-m") && !strings.HasPrefix(v, "--"):
			return v[2:]
		}
	}
	return ""
}

// securityhostWorldWritable reports whether a mode gives write to others:
// an octal mode with the write bit of others (777, 0666), or a symbolic
// clause that adds or sets w for o or a (o+w, a=rwx, ugo+w). A clause
// with no who (+w) follows the umask, which usually keeps others out: it
// is not reported. Neither is a sticky directory (1777), the deliberate
// form of a shared directory, where users cannot remove each other's
// files.
func securityhostWorldWritable(mode string) bool {
	if n, err := strconv.ParseUint(mode, 8, 32); err == nil {
		return n&0o002 != 0 && n&0o1000 == 0
	}
	for _, clause := range strings.Split(mode, ",") {
		i := strings.IndexAny(clause, "+-=")
		if i <= 0 {
			continue
		}
		who := clause[:i]
		if strings.Trim(who, "ugoa") != "" || !strings.ContainsAny(who, "oa") {
			continue
		}
		// One or more operations: o+w-x, a=rw.
		ops := clause[i:]
		for len(ops) > 0 {
			op := ops[0]
			j := strings.IndexAny(ops[1:], "+-=")
			perms := ops[1:]
			if j >= 0 {
				perms = ops[1 : j+1]
			}
			if op != '-' && strings.Contains(perms, "w") {
				return true
			}
			if j < 0 {
				break
			}
			ops = ops[j+1:]
		}
	}
	return false
}
