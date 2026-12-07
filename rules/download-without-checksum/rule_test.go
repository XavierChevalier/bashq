package downloadwithoutchecksum

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestDownloadWithoutChecksum(t *testing.T) {
	checktest.Cases(t, "download-without-checksum", "", []checktest.Case{
		// Downloads.
		{"curl -o, then bash", "curl -fsSLo install.sh \"$url\"\nbash install.sh\n", "2:(top level)"},
		{"curl --output", "curl --fail --output setup.sh https://x.io/setup.sh\nsh setup.sh\n", "2:(top level)"},
		{"curl -O names the file after the URL", "curl -fsSLO https://x.io/get/install.sh?v=2\nsh install.sh\n", "2:(top level)"},
		{"curl -o and -O go to the URLs in order", "curl -fsSL -o a.sh \"$u\" -O https://x.io/b.sh\nbash a.sh\nbash b.sh\n", "2:(top level) 3:(top level)"},
		{"curl --output-dir", "curl -fsSLO --output-dir \"$tmp\" https://x.io/get.sh\nbash \"$tmp\"/get.sh\n", "2:(top level)"},
		{"curl to standard output, redirected", "curl -fsSL https://x.io/i.sh > i.sh\nbash i.sh\n", "2:(top level)"},
		{"values of options are not URLs", "curl -fsSL -H \"X-Token: $t\" -o i.sh \"$u\"\nbash i.sh\n", "2:(top level)"},
		{"wget -O", "wget -qO install.sh https://x.io/i\nbash install.sh\n", "2:(top level)"},
		{"wget names the file after the URL", "wget -q https://x.io/dl/get.sh\nbash get.sh\n", "2:(top level)"},
		{"wget -o is its log", "wget -o wget.log https://x.io/get.sh\nbash get.sh\n", "2:(top level)"},
		{"wget -P", "wget -q -P \"$tmp\" https://x.io/get.sh\nbash \"$tmp/get.sh\"\n", "2:(top level)"},
		{"wget -qO- redirected", "wget -qO- https://x.io/i.sh > i.sh\nbash i.sh\n", "2:(top level)"},
		// Runs.
		{"source and .", "curl -fsSLo env.sh \"$u\"\nsource env.sh\ncurl -fsSLo lib.sh \"$u2\"\n. ./lib.sh\n", "2:(top level) 4:(top level)"},
		{"run as a command after chmod +x", "curl -fsSLo \"$tmp/tool\" \"$u\"\nchmod +x \"$tmp/tool\"\n\"$tmp/tool\" --version\n", "3:(top level)"},
		{"./file", "curl -fsSLO https://x.io/installer\nchmod +x installer\n./installer\n", "3:(top level)"},
		{"the same variable written otherwise", "curl -fsSL -o \"$tmp/install.sh\" \"$u\"\nbash ${tmp}/install.sh\n", "2:(top level)"},
		{"a temporary file", "f=$(mktemp)\ncurl -fsSL -o \"$f\" \"$u\"\nbash \"$f\"\n", "3:(top level)"},
		{"python", "curl -fsSLo get-pip.py https://bootstrap.pypa.io/get-pip.py\npython3 -I get-pip.py --user\n", "2:(top level)"},
		{"perl, ruby, node, php", "curl -fsSLo a.pl \"$u\"\nperl -w -I lib a.pl\ncurl -fsSLo b.rb \"$u\"\nruby -I lib b.rb\ncurl -fsSLo c.js \"$u\"\nnode --require dotenv/config c.js\ncurl -fsSLo d.php \"$u\"\nphp -f d.php\n", "2:(top level) 4:(top level) 6:(top level) 8:(top level)"},
		{"shell options before the file", "curl -fsSLo i.sh \"$u\"\nbash -euo pipefail i.sh --yes\n", "2:(top level)"},
		{"the file on standard input", "curl -fsSLo i.sh \"$u\"\nsh -s -- --yes < i.sh\n", "2:(top level)"},
		{"through sudo, env and timeout", "curl -fsSLo i.sh \"$u\"\nsudo -E env A=1 timeout 300 bash i.sh\n", "2:(top level)"},
		// Installs.
		{"dpkg -i and gdebi", "wget -q https://x.io/tool_1.0_amd64.deb\nsudo dpkg -i tool_1.0_amd64.deb\nwget -q https://x.io/b.deb\ngdebi -n b.deb\n", "2:(top level) 4:(top level)"},
		{"apt-get install ./file", "curl -fsSLO https://x.io/tool.deb\napt-get install -y ./tool.deb\n", "2:(top level)"},
		{"rpm -U, yum and dnf", "curl -fsSLO https://x.io/a.rpm\nrpm -Uvh a.rpm\ncurl -fsSLO https://x.io/b.rpm\nyum localinstall -y b.rpm\ncurl -fsSLO https://x.io/c.rpm\ndnf install -y ./c.rpm\n", "2:(top level) 4:(top level) 6:(top level)"},
		{"pip install", "curl -fsSLO https://x.io/p-1.0-py3-none-any.whl\npip install p-1.0-py3-none-any.whl\ncurl -fsSLO https://x.io/q.tar.gz\npython3 -m pip install --user ./q.tar.gz\n", "2:(top level) 4:(top level)"},
		{"install into a bin directory", "curl -fsSLO https://x.io/kubectl\nsudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl\n", "2:(top level)"},
		{"install -m 755 anywhere", "curl -fsSLo tool \"$u\"\ninstall -Dm755 tool \"$prefix/libexec/tool\"\n", "2:(top level)"},
		{"mv into a bin directory", "curl -fsSLo jq \"$u\"\nmv jq ~/.local/bin/\ncurl -fsSLo yq \"$u2\"\ncp yq \"$BIN_DIR\"\n", "2:(top level) 4:(top level)"},
		{"downloaded into a bin directory, made executable", "curl -fsSLo /usr/local/bin/jq \"$u\"\nchmod +x /usr/local/bin/jq\n", "2:(top level)"},
		// Where.
		{"in a function", "install_tool() {\n  curl -fsSLo \"$tmp/i.sh\" \"$url\"\n  bash \"$tmp/i.sh\"\n}\n", "3:install_tool"},
		{"on the same line", "curl -fsSLo i.sh \"$u\" && bash i.sh\n", "1:(top level)"},
		{"once per download", "curl -fsSLo i.sh \"$u\"\nbash i.sh\nbash i.sh --again\n", "2:(top level)"},
		{"a check before the download", "sha256sum -c SHA256SUMS\ncurl -fsSLo i.sh \"$u\"\nbash i.sh\n", "3:(top level)"},
		{"a function of the file that checks nothing", "log() { echo \"$*\"; }\ncurl -fsSLo i.sh \"$u\"\nlog fetched\nbash i.sh\n", "4:(top level)"},
		// Checks.
		{"sha256sum -c", "curl -fsSLo i.sh \"$u\"\necho \"$sum  i.sh\" | sha256sum -c -\nbash i.sh\n", ""},
		{"a digest compared", "curl -fsSLo i.sh \"$u\"\n[[ \"$(sha256sum i.sh | cut -d' ' -f1)\" == \"$want\" ]] || exit 1\nbash i.sh\n", ""},
		{"shasum and openssl dgst", "curl -fsSLo a.sh \"$u\"\nshasum -a 256 -c a.sh.sha256\nbash a.sh\ncurl -fsSLo b.sh \"$u\"\ntest \"$(openssl dgst -sha256 -r b.sh)\" = \"$want\"\nbash b.sh\n", ""},
		{"gpg --verify and gpgv", "curl -fsSLo a.deb \"$u\"\ngpg --batch --verify a.deb.asc a.deb\ndpkg -i a.deb\ncurl -fsSLo b.sh \"$u\"\ngpgv --keyring k.gpg b.sh.sig b.sh\nbash b.sh\n", ""},
		{"cosign, minisign, rpm -K", "curl -fsSLo a \"$u\"\ncosign verify-blob --bundle a.bundle a\n./a\ncurl -fsSLo b \"$u\"\nminisign -Vm b -P \"$key\"\n./b\ncurl -fsSLO https://x.io/c.rpm\nrpm -K c.rpm\nrpm -i c.rpm\n", ""},
		{"slsa-verifier, gh attestation", "curl -fsSLo a \"$u\"\nslsa-verifier verify-artifact a --provenance-path a.intoto.jsonl\n./a\ncurl -fsSLo b \"$u\"\ngh attestation verify b --repo o/r\n./b\n", ""},
		{"a function of the file that checks", "verify() {\n  echo \"$1  $2\" | sha256sum -c -\n}\ncurl -fsSLo i.sh \"$u\"\nverify \"$sum\" i.sh\nbash i.sh\n", ""},
		{"a library function named like a check", "curl -fsSLo i.sh \"$u\"\nlib::verify_download i.sh\nbash i.sh\n", ""},
		{"a check run by another command", "retry() { \"$@\"; }\ncurl -fsSLo i.sh \"$u\"\nretry sha256sum -c i.sh.sha256\nbash i.sh\n", ""},
		{"a checker chosen at run time", "curl -fsSLo i.sh \"$u\"\n\"$SHA256SUM\" -c i.sh.sha256\nbash i.sh\n", ""},
		// Not runs, not installs.
		{"files only read", "curl -fsSLo data.json \"$u\"\njq . data.json\ncat data.json\ngrep -q x data.json\n", ""},
		{"an archive, left to archive-extraction", "curl -fsSLO https://x.io/app.tgz\ntar -xzf app.tgz -C /usr/local\n", ""},
		{"another file", "curl -fsSLo i.sh \"$u\"\nbash other.sh\n", ""},
		{"run before the download", "bash i.sh\ncurl -fsSLo i.sh \"$u\"\n", ""},
		{"a name looked up in the PATH", "curl -fsSLO https://x.io/tool\ntool --version\n", ""},
		{"code given inline, a syntax check", "curl -fsSLo i.sh \"$u\"\nbash -n i.sh\nbash -c 'echo hi' i.sh\npython3 -m venv i.sh\n", ""},
		{"chmod +x outside a bin directory", "curl -fsSLo tool \"$u\"\nchmod +x tool\n", ""},
		{"mv or install a data file", "curl -fsSLo app.conf \"$u\"\nmv app.conf /etc/app/\ninstall -m 0644 app.conf /etc/app/app.conf\n", ""},
		{"apt-get install of a package name", "curl -fsSLO https://x.io/jq\napt-get install -y jq\n", ""},
		{"rpm query", "curl -fsSLO https://x.io/a.rpm\nrpm -qip a.rpm\n", ""},
		{"pip requirements file", "curl -fsSLo req.txt \"$u\"\npip install -r req.txt\n", ""},
		{"standard output, not redirected", "curl -fsSL \"$u\" -o -\nwget -qO- \"$u\" >/dev/null\nbash -\n", ""},
		// Doubts.
		{"download and run in different functions", "fetch() {\n  curl -fsSLo /opt/i.sh \"$u\"\n}\nrun() {\n  bash /opt/i.sh\n}\n", ""},
		{"branches that never both run", "case $1 in\n  fetch) curl -fsSLo i.sh \"$u\" ;;\n  run) bash i.sh ;;\nesac\nif [[ $1 == get ]]; then\n  curl -fsSLo j.sh \"$u\"\nelse\n  bash j.sh\nfi\n", ""},
		{"the variable changes in between", "f=a.sh\ncurl -fsSLo \"$f\" \"$u\"\nf=local.sh\nbash \"$f\"\n", ""},
		{"positional parameters", "curl -fsSLo \"$1\" \"$u\"\nbash \"$1\"\nwget -q -P \"$1\" https://x.io/get.sh\nbash get.sh\n", ""},
		{"a URL of this machine", "curl -fsSLo i.sh file:///opt/i.sh\nbash i.sh\ncurl -fsSLo j.sh http://localhost:8080/j.sh\nbash j.sh\n", ""},
		{"the server or a file names the output", "wget -r https://x.io/i.sh\nbash i.sh\nwget --content-disposition https://x.io/dl/get.sh\nbash get.sh\ncurl -fsSLOJ https://x.io/dl/k.sh\nbash k.sh\n", ""},
	})
	fs, _ := checktest.Findings(t, "download-without-checksum", "curl -fsSLo install.sh \"$url\"\nsudo bash install.sh\n", "")
	if f := fs[0]; f.Line != 2 || f.Col != 1 || f.Severity != "warning" ||
		f.Message != "install.sh is downloaded at line 1 and run without a checksum or signature check: a tampered download runs with the script's rights; check it first, sha256sum -c" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "download-without-checksum", "setup() {\n  wget -q -O \"$tmp/a.deb\" \"$u\"\n  sudo dpkg -i \"$tmp/a.deb\"\n}\n", "")
	if f := fs[0]; f.Col != 3 ||
		f.Message != "$tmp/a.deb is downloaded at line 2 and installed without a checksum or signature check: a tampered download is installed and runs on the host; check it first, sha256sum -c" {
		t.Errorf("finding = %+v", f)
	}
}
