package unpinneddependency

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestUnpinnedDependency(t *testing.T) {
	checktest.Cases(t, "unpinned-dependency", "", []checktest.Case{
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
	fs, _ := checktest.Findings(t, "unpinned-dependency", "apt-get install -y curl git\n", "")
	if f := fs[0]; f.Message != "apt-get installs curl, git without a version: pin it (curl=<version>), so that every run installs the same code" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = checktest.Findings(t, "unpinned-dependency", "pip install requests\n", "")
	if f := fs[0]; f.Message != "pip installs requests without a version: pin it (requests==<version>), so that every run installs the same code" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = checktest.Findings(t, "unpinned-dependency", "gem install bundler\n", "")
	if f := fs[0]; f.Message != "gem installs bundler without a version: pin it (-v <version>), so that every run installs the same code" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = checktest.Findings(t, "unpinned-dependency", "go install golang.org/x/tools/gopls@latest\n", "")
	if f := fs[0]; f.Message != "go installs golang.org/x/tools/gopls@latest without a version: pin it (golang.org/x/tools/gopls@<version>), so that every run installs the same code" {
		t.Errorf("message = %q", f.Message)
	}
}
