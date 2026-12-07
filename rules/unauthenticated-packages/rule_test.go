package unauthenticatedpackages

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestUnauthenticatedPackages(t *testing.T) {
	checktest.Cases(t, "unauthenticated-packages", "", []checktest.Case{
		{"apt allow unauthenticated", "apt-get install -y --allow-unauthenticated curl\n", "1:(top level)"},
		{"yum, dnf, rpm, zypper, apk", "yum install -y --nogpgcheck a\nsudo dnf install --nogpgcheck b\nrpm -i --nosignature c.rpm\nzypper --no-gpg-checks in d\napk add --allow-untrusted e.apk\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level) 5:(top level)"},
		{"apt -o", "apt-get -o Acquire::AllowInsecureRepositories=true update\napt-get -oAPT::Get::AllowUnauthenticated=true install x\n", "1:(top level) 2:(top level)"},
		{"trusted repository", "echo 'deb [trusted=yes] http://repo.local/ stable main' > /etc/apt/sources.list.d/x.list\n", "1:(top level)"},
		{"apt-key add", "f() {\n  curl -fsSL \"$url\" | apt-key add -\n}\n", "2:f"},
		{"checked installs", "apt-get install -y curl\nyum install -y git\napt-get -o Dpkg::Options::=--force-confnew install x\napt-key list\n", ""},
		{"in a comment", "# never use --nogpgcheck\necho hi\n", ""},
	})
	fs, _ := checktest.Findings(t, "unauthenticated-packages", "yum install --nogpgcheck x\n", "")
	if f := fs[0]; f.Severity != "error" || f.Message != "yum --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "unauthenticated-packages", "apt-key add k.asc\n", "")
	if f := fs[0]; f.Message != "apt-key add trusts the key for every repository of the host: put it in /etc/apt/keyrings and name it with signed-by" {
		t.Errorf("message = %q", f.Message)
	}
}
