[Documentation](../README.md) › [Rules](README.md) › `sudo-in-script`

# sudo-in-script

| Reports | Default |
| --- | --- |
| sudo in the middle of a script | on |

The script calls `sudo` along the way. In the middle of a run it asks for a
password: at a terminal the run stops and waits; with none, as in a CI job,
sudo fails at once (`sudo: a terminal is required to read the password`),
after part of the work is done. With credentials still cached, it runs a
command as root without the reader of the script noticing which parts need
it.

```text
setup.sh:22:3 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs [sudo-in-script]
```

Not reported:

- re-running the whole script as root, the recommended form:
  `[[ $EUID -eq 0 ]] || exec sudo "$0" "$@"`, `sudo -E "${BASH_SOURCE[0]}"`,
  `sudo -u app "$0"`;
- the credential checks a script does up front: `sudo -v`, `sudo -n true`,
  `sudo -k`, `sudo -l`;
- a `sudo` that is an argument of another command (`ssh "$host" sudo
  systemctl restart app`): it runs on the other host, whose sudo rules
  decide.

**Fix it.** Check for root at the top and re-run the script with `sudo`
once, or document in the script's comment which commands need which
privilege, and give the CI user a sudoers rule for exactly those.
