package unpinneddependency

import (
	"fmt"
	"slices"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "unpinned-dependency",
		Summary:        "a package installed without a version",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(unpinnedDependencyCheck)
}

// unpinnedDependencyManager describes how a package manager installs, and what a
// pinned package looks like.
type unpinnedDependencyManager struct {
	install   []string          // the subcommands that install: install, add
	prefixes  []string          // words before the subcommand: yarn global add
	valueOpts map[string]bool   // the options followed by a value
	pinned    func(string) bool // a package spelled with its version
	pinAll    []string          // options that pin every package (gem -v)
	example   string            // how to pin, for the message; %s is the first package
	skip      func(string) bool // operands that are not package names
}

// unpinnedDependencyLocal is an operand that names a file or a directory, not a
// package of a registry: ./x.deb, /tmp/a.rpm, ., requirements.
func unpinnedDependencyLocal(pkg string) bool {
	return strings.ContainsAny(pkg, "/") || pkg == "." || strings.HasSuffix(pkg, ".deb") || strings.HasSuffix(pkg, ".rpm")
}

var unpinnedDependencyManagers = map[string]unpinnedDependencyManager{}

func init() {
	apt := unpinnedDependencyManager{
		install:   []string{"install"},
		valueOpts: check.SecurityhostSet("-o -t -c --target-release --option --config-file"),
		pinned:    func(p string) bool { return strings.Contains(p, "=") },
		example:   "%s=<version>",
		skip:      unpinnedDependencyLocal,
	}
	rpm := unpinnedDependencyManager{
		install:   []string{"install"},
		valueOpts: check.SecurityhostSet("--enablerepo --disablerepo --releasever --installroot -c --config --setopt -x --exclude"),
		pinned:    unpinnedDependencyVersionSuffix,
		example:   "%s-<version>",
		skip:      unpinnedDependencyLocal,
	}
	npm := unpinnedDependencyManager{
		install:   []string{"install", "i", "add"},
		valueOpts: check.SecurityhostSet("--registry --prefix -w --workspace --cache --tag"),
		pinned:    func(p string) bool { return strings.LastIndex(p, "@") > 0 },
		example:   "%s@<version>",
		skip: func(p string) bool {
			return unpinnedDependencyLocal(p) || strings.Contains(p, "://") || strings.HasSuffix(p, ".tgz")
		},
	}
	for _, name := range []string{"apt-get", "apt"} {
		unpinnedDependencyManagers[name] = apt
	}
	for _, name := range []string{"yum", "dnf", "microdnf"} {
		unpinnedDependencyManagers[name] = rpm
	}
	unpinnedDependencyManagers["apk"] = unpinnedDependencyManager{
		install:   []string{"add"},
		valueOpts: check.SecurityhostSet("-t --virtual -X --repository -p --root --arch"),
		pinned:    func(p string) bool { return strings.ContainsAny(p, "=~") },
		example:   "%s=<version>",
		skip:      unpinnedDependencyLocal,
	}
	pip := unpinnedDependencyManager{
		install: []string{"install"},
		valueOpts: check.SecurityhostSet("-r --requirement -c --constraint -e --editable -i --index-url --extra-index-url " +
			"-f --find-links -t --target --prefix --root --trusted-host --platform --python-version " +
			"--implementation --abi --no-binary --only-binary --progress-bar --cache-dir --src"),
		pinned: func(p string) bool {
			return strings.Contains(p, "==") || strings.Contains(p, "~=") || strings.Contains(p, "@") ||
				strings.HasSuffix(p, ".whl") || strings.HasSuffix(p, ".tar.gz") || strings.HasSuffix(p, ".zip")
		},
		example: "%s==<version>",
		skip:    unpinnedDependencyLocal,
	}
	for _, name := range []string{"pip", "pip3"} {
		unpinnedDependencyManagers[name] = pip
	}
	unpinnedDependencyManagers["npm"] = npm
	yarn := npm
	yarn.install = []string{"add"}
	yarn.prefixes = []string{"global"}
	unpinnedDependencyManagers["yarn"] = yarn
	pnpm := npm
	pnpm.install = []string{"add"}
	unpinnedDependencyManagers["pnpm"] = pnpm
	unpinnedDependencyManagers["gem"] = unpinnedDependencyManager{
		install:   []string{"install"},
		valueOpts: check.SecurityhostSet("-i --install-dir -n --bindir --source -s"),
		pinned:    func(p string) bool { return strings.Contains(p, ":") },
		pinAll:    []string{"-v", "--version"},
		example:   "-v <version>",
		skip:      unpinnedDependencyLocal,
	}
	unpinnedDependencyManagers["go"] = unpinnedDependencyManager{
		install:   []string{"install"},
		valueOpts: check.SecurityhostSet("-o -tags -ldflags -gcflags -mod"),
		pinned:    func(p string) bool { return strings.Contains(p, "@") && !strings.HasSuffix(p, "@latest") },
		example:   "%s@<version>",
		skip:      func(p string) bool { return strings.HasPrefix(p, ".") },
	}
	unpinnedDependencyManagers["cargo"] = unpinnedDependencyManager{
		install: []string{"install"},
		valueOpts: check.SecurityhostSet("--path --git --branch --tag --rev --root --registry --index --features -F " +
			"--target -j --jobs --bin --example --profile"),
		pinned:  func(p string) bool { return strings.Contains(p, "@") },
		pinAll:  []string{"--version", "--vers"},
		example: "--version <version>",
	}
}

// unpinnedDependencyVersionSuffix is an rpm name with its version: nginx-1.20.1.
func unpinnedDependencyVersionSuffix(p string) bool {
	for i := 0; i+1 < len(p); i++ {
		if p[i] == '-' && p[i+1] >= '0' && p[i+1] <= '9' {
			return true
		}
	}
	return false
}

// unpinnedDependencyCheck reports packages installed without a version: the
// same script installs different code from one run to the next, and a
// compromised release gets in unnoticed.
func unpinnedDependencyCheck(in *check.Inspector) {
	if !in.On("unpinned-dependency") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := check.Command(c)
		if strings.HasPrefix(name, "python") && len(args) >= 2 {
			// python3 -m pip install …
			if m, _ := check.Static(args[0]); m == "-m" {
				if mod, _ := check.Static(args[1]); mod == "pip" {
					name, args = "pip", args[2:]
				}
			}
		}
		m, ok := unpinnedDependencyManagers[name]
		if !ok {
			return true
		}
		if pkgs := unpinnedDependencyPackages(m, args); len(pkgs) > 0 {
			example := m.example
			if strings.Contains(example, "%s") {
				// go install x@latest: the version takes the place of latest.
				example = fmt.Sprintf(example, strings.TrimSuffix(pkgs[0], "@latest"))
			}
			in.Add("unpinned-dependency", c.Pos(), 1, fmt.Sprintf("%s installs %s without a version: pin it (%s), so that every run installs the same code", name, strings.Join(pkgs, ", "), example))
		}
		return true
	})
}

// unpinnedDependencyPackages returns the operands of an install that
// name a package without a version.
func unpinnedDependencyPackages(m unpinnedDependencyManager, args []*syntax.Word) []string {
	var operands []string
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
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
	for len(operands) > 0 && slices.Contains(m.prefixes, operands[0]) {
		operands = operands[1:]
	}
	if len(operands) == 0 || !slices.Contains(m.install, operands[0]) {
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
