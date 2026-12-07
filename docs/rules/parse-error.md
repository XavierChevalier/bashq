[Documentation](../README.md) › [Rules](README.md) › `parse-error`

# parse-error

| Reports | Default |
| --- | --- |
| a file is not valid bash | always |

The file is not valid bash. The finding gives the position of the error.
The file is not measured, and the check fails until it is fixed: neither a
baseline nor a disable comment can tolerate a parse error.

bashq parses every file as bash, including `#!/bin/sh` scripts: bash is a
superset of POSIX sh for parsing purposes. It does not parse zsh.
