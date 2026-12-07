package check

import "testing"

func TestPermissivePermissions(t *testing.T) {
	runCases(t, "permissive-permissions", "", []ruleCase{
		{"chmod 777", "chmod 777 /srv/app\n", "1:(top level)"},
		{"owner and group only", "chmod 755 a\nchmod 644 b\nchmod 775 c\nchmod 0600 d\n", ""},
		{"leading zero and recursive", "f() {\n  chmod -R 0777 /srv\n}\n", "2:f"},
		{"symbolic others", "chmod o+w a\nchmod a+w b\nchmod ugo+rwx c\nchmod o=rwx d\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level)"},
		{"symbolic without others", "chmod u+w a\nchmod go-w b\nchmod g+w c\nchmod u=rwx,go=rx d\n", ""},
		{"symbolic list with others", "chmod u+x,o+w a\n", "1:(top level)"},
		{"no who follows the umask", "chmod +w a\nchmod +x b\n", ""},
		{"sticky shared directory", "chmod 1777 /srv/shared\n", ""},
		{"mode from a variable", "chmod \"$mode\" a\n", ""},
		{"umask that lets others write", "umask 000\numask 0\numask 0001\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"umask for the group", "umask 002\numask 022\numask 0077\n", ""},
		{"install and mkdir", "install -m 777 a /b\nmkdir -p -m 0777 /c\nmkdir --mode=666 /d\ninstall --mode 755 a /e\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"sudo chmod", "sudo chmod 666 /etc/app.conf\n", "1:(top level)"},
	})
	fs, _ := findingsOf(t, "permissive-permissions", "chmod -R 777 /srv\n", "")
	if f := fs[0]; f.Severity != "warning" || f.Message != "chmod 777 lets any user write: give write to the owner only (755, 644, u+w)" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = findingsOf(t, "permissive-permissions", "umask 000\n", "")
	if f := fs[0]; f.Message != "umask 000 lets any user write the files the script creates: use umask 022, or 077 for private files" {
		t.Errorf("umask message = %q", f.Message)
	}
}

func TestUnsafeMktemp(t *testing.T) {
	runCases(t, "unsafe-mktemp", "", []ruleCase{
		{"mktemp -u", "tmp=$(mktemp -u)\n", "1:(top level)"},
		{"in a cluster and long", "f() {\n  a=$(mktemp -du)\n  b=$(mktemp --dry-run /tmp/x.XXXX)\n}\n", "2:f 3:f"},
		{"mktemp that creates", "a=$(mktemp)\nb=$(mktemp -d)\nc=$(mktemp -p /usr/tmp x.XXXX)\nd=$(mktemp --suffix=.run)\n", ""},
	})
	fs, _ := findingsOf(t, "unsafe-mktemp", "mktemp -u\n", "")
	if f := fs[0]; f.Message != "mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory)" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestRelativePathEntry(t *testing.T) {
	runCases(t, "relative-path-entry", "", []ruleCase{
		{"dot first", "PATH=.:$PATH\n", "1:(top level)"},
		{"trailing colon", "PATH=\"$PATH:\"\n", "1:(top level)"},
		{"empty in the middle", "PATH=/usr/bin::/bin\n", "1:(top level)"},
		{"leading colon", "PATH=:/usr/bin\n", "1:(top level)"},
		{"export of a relative entry", "f() {\n  export PATH=bin:$PATH\n}\n", "2:f"},
		{"prefix assignment", "PATH=./tools make\n", "1:(top level)"},
		{"quoted tilde is not expanded", "PATH=\"~/bin:$PATH\"\n", "1:(top level)"},
		{"absolute and expansions", "PATH=/opt/bin:$PATH\nPATH=\"$HOME/bin:$PATH\"\nPATH=~/bin:$PATH\nPATH=\"$PATH:${HOME}/.local/bin\"\n", ""},
		{"append", "PATH+=:/opt/bin\nPATH+=\":$HOME/bin\"\n", ""},
		{"append of a relative entry", "PATH+=:bin\n", "1:(top level)"},
		{"other variables", "MANPATH=:/usr/share/man\nCDPATH=.:~\n", ""},
	})
	fs, _ := findingsOf(t, "relative-path-entry", "PATH=.:$PATH\n", "")
	if f := fs[0]; f.Message != "PATH has the relative entry .: commands are looked up in the current directory; use absolute directories only" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = findingsOf(t, "relative-path-entry", "PATH=$PATH:\n", "")
	if f := fs[0]; f.Message != "PATH has an empty entry: commands are looked up in the current directory; use absolute directories only" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestSourceFromUntrusted(t *testing.T) {
	runCases(t, "source-from-untrusted", "", []ruleCase{
		{"source from /tmp", "source /tmp/env.sh\n", "1:(top level)"},
		{"dot from /dev/shm", "f() {\n  . \"/dev/shm/$name.sh\"\n}\n", "2:f"},
		{"relative to the current directory", "source ./lib.sh\n. lib/net.sh\nsource \"lib/$name.sh\"\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"bare name searches the PATH", ". config.sh\n", "1:(top level)"},
		{"anchored to the script", "source \"$(dirname \"$0\")/lib.sh\"\n. \"${BASH_SOURCE%/*}/lib.sh\"\nsource \"$SCRIPT_DIR/lib.sh\"\n", ""},
		{"absolute and home", "source /etc/os-release\n. ~/.bashrc\nsource \"$HOME/.env\"\n", ""},
		{"source in a word is text", "echo source ./x\n", ""},
	})
	fs, _ := findingsOf(t, "source-from-untrusted", "source /tmp/env.sh\n", "")
	if f := fs[0]; f.Message != "source sources /tmp/env.sh, which any user can write: source files the script owns" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = findingsOf(t, "source-from-untrusted", ". lib/net.sh\n", "")
	if f := fs[0]; f.Message != ". sources lib/net.sh from the current directory, not from the script's: anchor it, . \"$(dirname \"${BASH_SOURCE[0]}\")/lib/net.sh\"" {
		t.Errorf("message = %q", f.Message)
	}
	// The path is shown whole, its expansions included, not cut at the
	// first one.
	fs, _ = findingsOf(t, "source-from-untrusted", "source \"lib/$name.sh\"\n. /dev/shm/${name}.sh\n", "")
	if f := fs[0]; f.Message != "source sources lib/$name.sh from the current directory, not from the script's: anchor it, source \"$(dirname \"${BASH_SOURCE[0]}\")/lib/$name.sh\"" {
		t.Errorf("message = %q", f.Message)
	}
	if f := fs[1]; f.Message != ". sources /dev/shm/${name}.sh, which any user can write: source files the script owns" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestArchiveExtraction(t *testing.T) {
	runCases(t, "archive-extraction", "", []ruleCase{
		{"tar -P", "tar -xPf backup.tar\n", "1:(top level)"},
		{"long -P", "tar --extract --absolute-names --file=b.tar\n", "1:(top level)"},
		{"-P when creating", "tar -cPf b.tar /etc\n", ""},
		{"downloaded then extracted", "curl -fsSLo app.tgz \"$url\"\ntar -xzf app.tgz\n", "2:(top level)"},
		{"wget and unzip", "f() {\n  wget -O tool.zip \"$url\"\n  unzip -q tool.zip -d /opt/tool\n}\n", "3:f"},
		{"verified first", "curl -fsSLo app.tgz \"$url\"\necho \"$sum  app.tgz\" | sha256sum -c -\ntar -xzf app.tgz\n", ""},
		{"signature checked", "curl -fsSLo app.tgz \"$url\"\ngpg --verify app.tgz.asc app.tgz\ntar xzf app.tgz\n", ""},
		{"another file", "curl -fsSLo app.tgz \"$url\"\ntar -xzf other.tgz\n", ""},
		{"piped into tar", "curl -fsSL \"$url\" | tar -xz -C /opt\n", "1:(top level)"},
		{"local archive", "tar -xzf backup.tgz\nunzip a.zip\n", ""},
		{"name from the URL", "curl -fsSLO https://x.io/dl/app-1.2.tgz\ntar xzf app-1.2.tgz\nwget -q https://x.io/tool.zip\nunzip tool.zip\n", "2:(top level) 4:(top level)"},
		{"download to stdout", "wget -qO- https://x.io/a.tgz > a.tgz\ntar xzf a.tgz\n", ""},
	})
	fs, _ := findingsOf(t, "archive-extraction", "curl -o a.tgz \"$u\"\ntar xzf a.tgz\n", "")
	if f := fs[0]; f.Message != "a.tgz is extracted right after its download, unchecked: verify its checksum or signature first (sha256sum -c)" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestUnauthenticatedPackages(t *testing.T) {
	runCases(t, "unauthenticated-packages", "", []ruleCase{
		{"apt allow unauthenticated", "apt-get install -y --allow-unauthenticated curl\n", "1:(top level)"},
		{"yum, dnf, rpm, zypper, apk", "yum install -y --nogpgcheck a\nsudo dnf install --nogpgcheck b\nrpm -i --nosignature c.rpm\nzypper --no-gpg-checks in d\napk add --allow-untrusted e.apk\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level) 5:(top level)"},
		{"apt -o", "apt-get -o Acquire::AllowInsecureRepositories=true update\napt-get -oAPT::Get::AllowUnauthenticated=true install x\n", "1:(top level) 2:(top level)"},
		{"trusted repository", "echo 'deb [trusted=yes] http://repo.local/ stable main' > /etc/apt/sources.list.d/x.list\n", "1:(top level)"},
		{"apt-key add", "f() {\n  curl -fsSL \"$url\" | apt-key add -\n}\n", "2:f"},
		{"checked installs", "apt-get install -y curl\nyum install -y git\napt-get -o Dpkg::Options::=--force-confnew install x\napt-key list\n", ""},
		{"in a comment", "# never use --nogpgcheck\necho hi\n", ""},
	})
	fs, _ := findingsOf(t, "unauthenticated-packages", "yum install --nogpgcheck x\n", "")
	if f := fs[0]; f.Severity != "error" || f.Message != "yum --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = findingsOf(t, "unauthenticated-packages", "apt-key add k.asc\n", "")
	if f := fs[0]; f.Message != "apt-key add trusts the key for every repository of the host: put it in /etc/apt/keyrings and name it with signed-by" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestUnpinnedDependency(t *testing.T) {
	runCases(t, "unpinned-dependency", "", []ruleCase{
		{"apt-get install", "apt-get install -y curl\n", "1:(top level)"},
		{"apt pinned, local and options", "apt-get install -y --no-install-recommends curl=7.88.1-10\napt install -y ./tool.deb\napt-get -o Dpkg::Options::=--force-confnew install -y\napt-get update\napt-get install -t bookworm-backports \"${pkgs[@]}\"\n", ""},
		{"apt", "f() {\n  sudo apt install -y git jq=1.6-2\n}\n", "2:f"},
		{"yum, dnf and apk", "yum install -y nginx\ndnf install -y nginx-1.20.1\napk add --no-cache curl\napk add --virtual .build gcc=13.2.1-r0\n", "1:(top level) 3:(top level)"},
		{"pip", "pip install requests\npip3 install -U pip\npython3 -m pip install flask\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"pip pinned or local", "pip install requests==2.31.0\npip install 'flask~=3.0'\npip install -r requirements.txt\npip install -e .\npip install .\npip install --index-url https://pypi.example/simple x==1.0\n", ""},
		{"npm, yarn, pnpm", "npm install -g typescript\nnpm i -D eslint@8.57.0\nyarn global add serve\npnpm add -g pnpm\n", "1:(top level) 3:(top level) 4:(top level)"},
		{"npm from the lockfile", "npm install\nnpm ci\nyarn install --frozen-lockfile\nnpm install @scope/pkg@1.2.3\n", ""},
		{"gem, go, cargo", "gem install bundler\ngem install rails -v 7.1.3\ngo install golang.org/x/tools/gopls@latest\ngo install golang.org/x/tools/gopls@v0.15.3\ncargo install ripgrep\ncargo install ripgrep --version 14.1.0\ncargo install --path .\n", "1:(top level) 3:(top level) 5:(top level)"},
	})
	fs, _ := findingsOf(t, "unpinned-dependency", "apt-get install -y curl git\n", "")
	if f := fs[0]; f.Message != "apt-get installs curl, git without a version: pin it (curl=<version>), so that every run installs the same code" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = findingsOf(t, "unpinned-dependency", "pip install requests\n", "")
	if f := fs[0]; f.Message != "pip installs requests without a version: pin it (requests==<version>), so that every run installs the same code" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = findingsOf(t, "unpinned-dependency", "gem install bundler\n", "")
	if f := fs[0]; f.Message != "gem installs bundler without a version: pin it (-v <version>), so that every run installs the same code" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = findingsOf(t, "unpinned-dependency", "go install golang.org/x/tools/gopls@latest\n", "")
	if f := fs[0]; f.Message != "go installs golang.org/x/tools/gopls@latest without a version: pin it (golang.org/x/tools/gopls@<version>), so that every run installs the same code" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestNpmInstallScripts(t *testing.T) {
	runCases(t, "npm-install-scripts", "", []ruleCase{
		{"npm ci", "npm ci\n", "1:(top level)"},
		{"every installer", "f() {\n  npm install -g serve\n  yarn\n  yarn add left-pad\n}\n", "2:f 3:f 4:f"},
		{"pnpm runs no dependency script unless allowed", "pnpm install\npnpm i --frozen-lockfile\npnpm add left-pad\n", ""},
		{"ignore-scripts", "npm ci --ignore-scripts\nyarn install --ignore-scripts\n", ""},
		{"other subcommands", "npm run build\nnpm test\nyarn run lint\npnpm exec tsc\n", ""},
		{"turned off for the file", "export npm_config_ignore_scripts=true\nnpm ci\n", ""},
		{"turned off by npm config", "npm config set ignore-scripts true\nnpm install\n", ""},
	})
	fs, _ := findingsOf(t, "npm-install-scripts", "npm ci\n", "")
	if f := fs[0]; f.Message != "npm install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestDockerPrivileged(t *testing.T) {
	runCases(t, "docker-privileged", "", []ruleCase{
		{"privileged", "docker run --privileged alpine sh\n", "1:(top level)"},
		{"docker socket", "docker run -v /var/run/docker.sock:/var/run/docker.sock ci\ndocker run --volume=/run/docker.sock:/s ci\ndocker run -v/var/run/docker.sock:/s ci\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"root of the host", "podman run -v /:/host alpine\ndocker run --mount type=bind,source=/,target=/host alpine\n", "1:(top level) 2:(top level)"},
		{"host namespaces", "f() {\n  docker run --pid=host --net host alpine\n  docker create --network=host --userns=host x\n}\n", "2:f 3:f"},
		{"capabilities and profiles", "docker run --cap-add=SYS_ADMIN x\ndocker run --cap-add ALL x\ndocker container run --security-opt seccomp=unconfined x\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"safe containers", "docker run --rm -v \"$PWD:/src\" -e HOME=/tmp --network ci-net -p 8080:80 nginx\ndocker run --cap-add=NET_BIND_SERVICE x\ndocker run --privileged=false x\n", ""},
		{"after the image", "docker run alpine echo --privileged\ndocker exec --privileged c sh\n", ""},
	})
	fs, _ := findingsOf(t, "docker-privileged", "docker run --privileged --pid=host alpine\n", "")
	if f := fs[0]; f.Message != "docker --privileged, --pid=host gives the container root access to the host: drop it, and add only the capabilities the container needs" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestHardcodedIP(t *testing.T) {
	runCases(t, "hardcoded-ip", "", []ruleCase{
		{"ssh to an address", "ssh deploy@10.0.4.12 uptime\n", "1:(top level)"},
		{"assignment and URL", "f() {\n  local db=192.168.1.20\n  curl \"http://172.16.0.5:8080/health\"\n}\n", "2:f 3:f"},
		{"heredoc config", "cat >/etc/hosts.app <<EOF\n10.1.2.3 db\nEOF\n", "2:(top level)"},
		{"ipv6", "ping -6 fd00:1234::17\nip addr add 2a01:4f8:c17:b8f::2/64 dev eth0\n", "1:(top level) 2:(top level)"},
		{"special addresses", "nc -l 0.0.0.0 80\ncurl http://127.0.0.1:8080\ncurl http://169.254.169.254/latest\nping ::1\n", ""},
		{"netmasks and documentation", "ifconfig eth0 netmask 255.255.255.0\nping 192.0.2.10\nping 203.0.113.7\nping 2001:db8::1\n", ""},
		{"versions", "VERSION=1.2.3.4\ncurl -fsSLO \"https://x.io/app-1.2.3.4.tgz\"\ntool --version 2.0.0.1\necho v1.2.3.4\n", ""},
		{"not an address", "echo 300.1.2.3\necho 1.2.3\ndeploy::main\necho 12:30:45\necho aa:bb:cc:dd:ee:ff\n", ""},
		{"in a comment", "# the db is on 10.0.0.5\necho hi\n", ""},
		{"one per line", "ping 10.0.0.1 10.0.0.2\n", "1:(top level)"},
	})
	fs, _ := findingsOf(t, "hardcoded-ip", "ssh 10.0.4.12\n", "")
	if f := fs[0]; f.Message != "10.0.4.12 is an IP address written in the code: take it from the configuration, or use a DNS name" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestHardcodedURI(t *testing.T) {
	runCases(t, "hardcoded-uri", "", []ruleCase{
		{"written twice", "curl https://api.example.com/v1/users\ncurl https://api.example.com/v1/users\n", "2:(top level)"},
		{"three times", "f() {\n  wget https://x.io/a\n  wget https://x.io/a\n  wget https://x.io/a\n}\n", "3:f 4:f"},
		{"base before an expansion", "curl \"https://x.io/dl/$v/app.tgz\"\ncurl \"https://x.io/dl/${w}.sig\"\n", "2:(top level)"},
		{"a constant", "readonly API=https://api.example.com\ncurl \"$API/users\"\ncurl \"$API/groups\"\n", ""},
		{"different URLs", "curl https://a.io/x\ncurl https://a.io/y\n", ""},
		{"same line", "diff <(curl https://a.io/x) <(curl https://a.io/x)\n", ""},
		{"heredoc and comment", "# see https://a.io/x\ncat <<EOF\nhttps://a.io/x\nEOF\ncurl https://a.io/x\n", ""},
		{"scheme alone", "curl \"http://$host/\"\ncurl \"http://$host/\"\n", ""},
	})
	fs, _ := findingsOf(t, "hardcoded-uri", "curl https://a.io/x\ncurl https://a.io/x\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != "https://a.io/x is written again (first on line 1): make it a constant" {
		t.Errorf("finding = %+v", f)
	}
}

func TestSudoInScript(t *testing.T) {
	runCases(t, "sudo-in-script", "", []ruleCase{
		{"sudo a command", "sudo systemctl restart app\n", "1:(top level)"},
		{"in a function and a pipe", "f() {\n  echo x | sudo tee /etc/x >/dev/null\n}\n", "2:f"},
		{"re-run the script as root", "[[ $EUID -eq 0 ]] || exec sudo \"$0\" \"$@\"\nexec sudo -E \"${BASH_SOURCE[0]}\" \"$@\"\nexec sudo -u app \"$0\"\n", ""},
		{"credential checks", "sudo -v\nsudo -n true\nsudo -k\n", ""},
		{"remote sudo", "ssh \"$host\" sudo systemctl restart app\n", ""},
		{"word in a string", "echo 'run with sudo'\n", ""},
		{"full path", "/usr/bin/sudo reboot\n", "1:(top level)"},
	})
	fs, _ := findingsOf(t, "sudo-in-script", "sudo reboot\n", "")
	if f := fs[0]; f.Message != "sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo \"$0\" \"$@\" at the top), or say which privilege it needs" {
		t.Errorf("message = %q", f.Message)
	}
}
