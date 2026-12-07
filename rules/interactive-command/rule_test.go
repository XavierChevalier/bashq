package interactivecommand

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestInteractiveCommand(t *testing.T) {
	checktest.Cases(t, "interactive-command", "", []checktest.Case{
		// apt-get and apt.
		{"apt-get install without -y", "apt-get install curl\n", "1:(top level)"},
		{"apt install and apt-get remove", "apt install curl\napt-get remove curl\n", "1:(top level) 2:(top level)"},
		{"apt-get upgrade and autoremove", "apt-get upgrade\napt-get dist-upgrade\napt-get autoremove\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"-y, --yes, --assume-yes", "apt-get install -y curl\napt-get -y install curl\napt-get install --yes curl\napt-get install --assume-yes curl\napt-get install -qy curl\napt-get install curl -y\n", ""},
		{"-qq implies -y", "apt-get -qq install curl\napt-get install -q -q curl\napt-get install -q=2 curl\napt-get -o quiet=2 install curl\n", ""},
		{"-q alone asks", "apt-get -q install curl\n", "1:(top level)"},
		{"DEBIAN_FRONTEND does not answer", "DEBIAN_FRONTEND=noninteractive apt-get install curl\nexport DEBIAN_FRONTEND=noninteractive\napt-get install curl\n", "1:(top level) 3:(top level)"},
		{"--force-yes does not answer", "apt-get install --force-yes curl\n", "1:(top level)"},
		{"apt-get that does not ask", "apt-get update\napt-get clean\napt-get source curl\napt-get install -s curl\napt-get install --dry-run curl\napt-get install --assume-no curl\n", ""},
		{"Assume-Yes in apt.conf", "echo 'APT::Get::Assume-Yes \"true\";' > /etc/apt/apt.conf.d/90yes\napt-get install curl\n", ""},
		{"input piped in answers", "yes | apt-get install curl\necho y | sudo apt-get install curl\napt-get install curl <<< y\n", ""},
		{"/dev/null does not answer", "apt-get install curl < /dev/null\n", "1:(top level)"},
		{"options in a variable", "apt-get install $APT_OPTS curl\napt-get install \"${opts[@]}\" curl\napt-get install \"$@\"\napt-get install $(cat packages)\n", ""},
		{"-y in a constant", "APT_OPTS='-y --no-install-recommends'\napt-get install $APT_OPTS curl\n", ""},
		{"packages in a constant", "PKGS='curl git'\napt-get install $PKGS\n", "2:(top level)"},
		{"a package in a parameter", "f() {\n  sudo apt-get install \"$1\"\n}\n", "2:f"},
		{"through sudo and env", "sudo apt-get install curl\nenv DEBIAN_FRONTEND=noninteractive apt-get install curl\n", "1:(top level) 2:(top level)"},
		{"through $SUDO", "$SUDO apt-get install curl\n${SUDO} apt-get install -y git\n", "1:(top level)"},
		{"an apt.conf of its own", "export APT_CONFIG=ci/apt.conf\napt-get install curl\n", ""},
		{"in a string or a heredoc", "echo 'apt-get install curl'\nssh host 'apt-get install curl'\ncat <<'EOF'\napt-get install curl\nEOF\n", ""},
		// yum, dnf, microdnf, zypper, pacman.
		{"dnf, yum and microdnf without -y", "dnf install nginx\nyum remove nginx\nmicrodnf install nginx\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"dnf -y", "dnf install -y nginx\nyum -y update\nmicrodnf --assumeyes install nginx\ndnf --assumeno remove nginx\ndnf --enablerepo epel install -y nginx\n", ""},
		{"dnf that does not ask", "dnf makecache\nyum list installed\ndnf check-update\nyum clean all\n", ""},
		{"assumeyes in dnf.conf", "echo assumeyes=True >> /etc/dnf/dnf.conf\ndnf install nginx\n", ""},
		{"zypper without --non-interactive", "zypper install nginx\nzypper in -l nginx\n", "1:(top level) 2:(top level)"},
		{"zypper -n before the subcommand, -y after", "zypper -n install nginx\nzypper --non-interactive in nginx\nzypper install -y nginx\nzypper in --no-confirm nginx\n", ""},
		{"zypper -n after the subcommand is --name", "zypper install -n nginx\n", "1:(top level)"},
		{"zypper that does not ask", "zypper refresh\nzypper search nginx\n", ""},
		{"pacman without --noconfirm", "pacman -S git\npacman -Syu\npacman -Rns git\npacman -U ./git.pkg.tar.zst\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level)"},
		{"pacman --noconfirm", "pacman -Syu --noconfirm\npacman --noconfirm -S git\n", ""},
		{"pacman that does not ask", "pacman -Sy\npacman -Ss git\npacman -Qi git\npacman -Sp git\npacman -Sy --ignore linux\n", ""},
		// terraform.
		{"terraform apply and destroy", "terraform apply\nterraform destroy -var x=1\ntofu apply\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"-auto-approve", "terraform apply -auto-approve\nterraform -chdir=infra apply --auto-approve\nterraform destroy -auto-approve=true\n", ""},
		{"-auto-approve=false asks", "terraform apply -auto-approve=false\n", "1:(top level)"},
		{"a saved plan", "terraform plan -out=tf.plan\nterraform apply tf.plan\nterraform apply -input=false \"$plan\"\nterraform apply -var-file prod.tfvars tf.plan\n", ""},
		{"-var-file takes the next argument", "terraform apply -var-file prod.tfvars\n", "1:(top level)"},
		{"yes piped into terraform", "echo yes | terraform apply\n", ""},
		{"TF_CLI_ARGS", "export TF_CLI_ARGS_apply=-auto-approve\nterraform apply\n", ""},
		// git.
		{"git commit without a message", "git add -A\ngit commit\n", "2:(top level)"},
		{"git commit with a message", "git commit -m 'x'\ngit commit -am \"$msg\"\ngit commit --message=\"$msg\"\ngit commit -F msg.txt\ngit commit -C HEAD\n" +
			"git commit --fixup HEAD\ngit commit --amend --no-edit\ngit commit --dry-run\ngit -C repo commit -qm x\ngit commit -m\"$msg\" -a\n", ""},
		{"git commit --amend", "git commit --amend\n", "1:(top level)"},
		{"git commit --squash without -m", "git commit --squash HEAD\n", "1:(top level)"},
		{"git commit -e", "git commit -e -m x\n", "1:(top level)"},
		{"git tag -a or -s without -m", "git tag -a v1.0\ngit tag -s v1.0\n", "1:(top level) 2:(top level)"},
		{"git tag with a message or lightweight", "git tag v1.0\ngit tag -a v1.0 -m 'release'\ngit tag -am release v1\ngit tag -d v1\ngit tag -l 'v*'\n", ""},
		{"git rebase -i", "git rebase -i HEAD~3\n", "1:(top level)"},
		{"GIT_SEQUENCE_EDITOR", "GIT_SEQUENCE_EDITOR=: git rebase -i --autosquash HEAD~3\n", ""},
		{"GIT_EDITOR", "export GIT_EDITOR=true\ngit commit\n", ""},
		{"git merge opens no editor without a terminal", "git merge feature\n", ""},
		// docker.
		{"docker run -it", "docker run -it --rm -v \"$PWD:/src\" -w /src node:20 npm test\n", "1:(top level)"},
		{"docker exec -it", "docker exec -it db psql -U app -c 'select 1'\n", "1:(top level)"},
		{"spellings of -i and -t", "docker run -ti img make\ndocker run -i -t img make\ndocker run --interactive --tty img make\ndocker container run -it img make\ndocker exec -it \"$c\" php artisan migrate\n",
			"1:(top level) 2:(top level) 3:(top level) 4:(top level) 5:(top level)"},
		{"-t or -i alone", "docker run -t img make\ndocker run -i img make\ndocker exec -i db psql -c x\n", ""},
		{"detached", "docker run -dit img make\ndocker run -d -it img make\ndocker exec -dit app make\n", ""},
		{"a shell or a client for a person", "docker exec -it app bash\ndocker run -it --rm ubuntu\ndocker exec -it db psql -U app\ndocker exec -it app rails console\ndocker exec -it app /bin/sh -l\n", ""},
		{"a shell that runs a command", "docker exec -it app sh -c 'make test'\ndocker exec -it app bash -lc make\ndocker run -it img bash build.sh\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"piped input fails even for a shell", "echo 'select 1' | docker exec -it db psql -U app\ndocker exec -it db psql < dump.sql\n", "1:(top level) 2:(top level)"},
		{"a command in a variable", "docker exec -it app \"$@\"\ndocker run -it img $CMD\n", ""},
		{"an option bashq does not know", "docker run -it --frobnicate img make\n", ""},
		{"podman only warns", "podman run -it img make\n", ""},
		// Scripts meant for a person, and guards.
		{"a script that tests for a terminal", "if [ -t 0 ]; then echo tty; fi\napt-get install curl\n", ""},
		{"a script that asks a person", "read -r -p 'Install? ' answer\napt-get install curl\n", ""},
		{"read from a file is not a person", "while read -r p; do echo \"$p\"; done < list\napt-get install curl\n", "2:(top level)"},
		{"a select menu", "select x in a b; do break; done\ngit commit\n", ""},
		{"guarded by a terminal or CI test", "[ -t 1 ] && docker exec -it app make\nif [[ -z ${CI:-} ]]; then\n  apt-get install curl\nfi\n", ""},
		{"a guard does not cover what follows", "if [[ -n ${CI:-} ]]; then echo ci; fi\napt-get install curl\n", "2:(top level)"},
		{"redirected input fails in a script for a person", "read -r answer\ndocker exec -it db psql < dump.sql\n", "2:(top level)"},
		{"a function called with input piped in", "install() {\n  apt-get install curl\n}\nyes | install\n", ""},
		{"a function named like the command", "docker() { echo \"$@\"; }\ndocker run -it img make\n", ""},
		{"a bashx mock", "test_install() {\n  mock apt-get\n  apt-get install curl\n}\n", ""},
		{"ssh-keygen is not reported", "ssh-keygen -t ed25519 -f key\n", ""},
	})
	fs, _ := checktest.Findings(t, "interactive-command", "f() {\n  apt-get install curl\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Severity != "warning" ||
		f.Message != "apt-get install asks for confirmation: with no terminal the script hangs or fails; add -y" {
		t.Errorf("finding = %+v", f)
	}
}

func TestInteractiveCommandMessages(t *testing.T) {
	for script, want := range map[string]string{
		"dnf install x\n":                "dnf install asks for confirmation: with no terminal the script hangs or fails; add -y",
		"zypper in x\n":                  "zypper in asks for confirmation: with no terminal the script hangs or fails; add --non-interactive before in",
		"pacman -Syu\n":                  "pacman -Syu asks for confirmation: with no terminal the script hangs or fails; add --noconfirm",
		"terraform apply\n":              "terraform apply asks for approval: with no terminal the script hangs or fails; add -auto-approve, or apply a saved plan",
		"terraform destroy\n":            "terraform destroy asks for approval: with no terminal the script hangs or fails; add -auto-approve",
		"git commit -a\n":                "git commit opens an editor for the message: with no terminal the script hangs or fails; add -m or -F",
		"git commit --amend\n":           "git commit --amend opens an editor for the message: with no terminal the script hangs or fails; add --no-edit to keep the message, or -m",
		"git tag -s v1\n":                "git tag -s opens an editor for the message: with no terminal the script hangs or fails; add -m or -F",
		"git rebase -i HEAD~2\n":         "git rebase -i opens an editor for the todo list: with no terminal the script hangs or fails; set GIT_SEQUENCE_EDITOR=: to keep the list as it is",
		"docker exec -it db psql -c x\n": "docker exec -it needs a terminal: with no terminal, or with input from a pipe, it fails at once; drop -t",
	} {
		fs, _ := checktest.Findings(t, "interactive-command", script, "")
		if len(fs) != 1 || fs[0].Message != want {
			t.Errorf("%q: findings = %+v, want %q", script, fs, want)
		}
	}
}
