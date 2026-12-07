[Documentation](../README.md) › [Rules](README.md) › `interactive-command`

# interactive-command

| Reports | Default |
| --- | --- |
| a command waits for an answer or a terminal: apt-get without -y, docker -it | on |

A command asks a question, opens an editor or needs a terminal. In CI,
cron, a Dockerfile or over ssh there is no terminal and nobody to answer:
the command waits until the job times out, or gives up at once. `apt-get`
reads no answer and aborts, `docker run -it` refuses to start, `git commit`
finds no editor.

```text
setup.sh:12:3 warning apt-get install asks for confirmation: with no terminal the script hangs or fails; add -y [interactive-command]
```

One finding per command:

| Command | Waits for | Does not wait with |
| --- | --- | --- |
| `apt-get`, `apt` `install`, `remove`, `purge`, `upgrade`, `dist-upgrade`, `full-upgrade`, `autoremove`, `build-dep`… | "Do you want to continue?" | `-y`, `--yes`, `--assume-yes`, `-qq` (or `-q -q`, `-q=2`), `-s` and the other no-action options |
| `yum`, `dnf`, `microdnf` `install`, `remove`, `erase`, `update`, `upgrade`, `downgrade`, `reinstall`, `autoremove`… | "Is this ok [y/N]" | `-y`, `--assumeyes` |
| `zypper` `install`, `remove`, `update`, `dist-upgrade`, `patch` (`in`, `rm`…) | "Continue?" | `-n`, `--non-interactive` before the subcommand; `-y`, `--no-confirm` after it |
| `pacman -S`, `-R`, `-U` | "Proceed with installation?" | `--noconfirm`; `-S` that only refreshes (`-Sy`) or searches (`-Ss`, `-Si`) |
| `terraform`, `tofu` `apply`, `destroy` | "Enter a value:" | `-auto-approve`, or a saved plan: `terraform apply tfplan` |
| `git commit` | an editor for the message | `-m`, `-F`, `-C`, `--fixup=<commit>`, `--no-edit` |
| `git tag -a`, `-s`, `-u` | an editor for the message | `-m`, `-F` |
| `git rebase -i` | an editor for the todo list | `GIT_SEQUENCE_EDITOR` |
| `docker run`, `docker exec` with `-i` and `-t` (`-it`, `--interactive --tty`) | a terminal on its input | `-d`; `-t` or `-i` alone |

`DEBIAN_FRONTEND=noninteractive` does not answer apt: it is for debconf's
questions, not apt's. Neither does `< /dev/null`: apt reads no answer and
aborts. apt asks when it does more than it was told, when it installs a
dependency or removes a package: `apt-get install curl` on a
machine that has curl's dependencies goes on without asking, so the same
line passes on one image and hangs on the next. Not reported:

- input piped in or read from a file: `yes | apt-get install …`,
  `echo yes | terraform apply`, a function called with `yes | install`;
- an argument that may hold options bashq cannot see: `"$@"`,
  `"${opts[@]}"`, `$APT_OPTS`, `$(…)`. Options assigned in the file
  (`APT_OPTS='-y'`) are read;
- a file that answers some other way: `Assume-Yes` or `APT_CONFIG` for
  apt, `assumeyes` for dnf, `TF_CLI_ARGS`, an editor set with `GIT_EDITOR`,
  `GIT_SEQUENCE_EDITOR`, `EDITOR`, `VISUAL` or `core.editor`;
- a script written for a person: it reads its input itself (`read`,
  `select`) or tests for a terminal (`[ -t 0 ]`, `tty`); and a command
  that runs only after a test for a terminal, for `CI` or for a variable
  like `INTERACTIVE` or `ASSUME_YES`: `[[ -t 0 ]] && docker exec -it app make`;
- `docker -it` that runs the image's command, a shell, a REPL, a database
  client or an editor, for a person: `docker exec -it app bash`,
  `docker exec -it db psql`, `rails console`. With `sh -c`, `psql -c`, a
  script or any other program it is reported; and always when its input
  comes from a pipe or a file, where docker refuses to start:
  `docker exec -it db psql < dump.sql`;
- a function of the file or a bashx `mock` with the command's name, and
  the same words in a string or a heredoc;
- `ssh-keygen` without `-N`: with its input closed, as in CI, it takes an
  empty passphrase without waiting, and in a script for a person the
  question is wanted. `podman -it` only warns. `git merge` opens no editor
  without a terminal.

Settings outside the script (`/etc/apt/apt.conf.d`, `~/.gitconfig`, a
`TF_CLI_ARGS` set by the CI) cannot be seen from it: bashq asks for the
option on the command line, where every run gets it.

**Fix it.** Answer on the command line: `apt-get install -y`,
`dnf install -y`, `zypper --non-interactive install`,
`pacman -S --noconfirm`, `terraform apply -auto-approve` (or apply a saved
plan), `git commit -m`, `git commit --amend --no-edit`, `git tag -a -m`,
`GIT_SEQUENCE_EDITOR=: git rebase -i`. Drop `-t` from `docker run -it`, and
`-i` too when the command reads no input.

```bash
# before
apt-get install curl
docker exec -it db psql -U app -c 'select 1'
# after
apt-get install -y curl
docker exec db psql -U app -c 'select 1'
```
