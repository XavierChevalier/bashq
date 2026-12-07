[Documentation](../README.md) › [Rules](README.md) › `shellcheck`

# shellcheck

| Reports | Default |
| --- | --- |
| ShellCheck findings, one rule per SC code | on when installed |

When [ShellCheck](https://www.shellcheck.net) is installed, `bashq check`
runs it on the same files and reports each of its comments as a rule named
after the code: `SC2086`, `SC2164`… Each finding is attributed to the
function it is in, so the baseline can tolerate it per function.

| ShellCheck level | bashq severity |
| --- | --- |
| error | error |
| warning | warning |
| info, style | note |

ShellCheck runs with `--severity=warning` by default (errors and warnings
only), and with the [`shellcheck.args`](../configuration.md#shellcheck) you
give it. Use those to exclude codes (`-e SC1091`) or follow sources (`-x`).
`# shellcheck disable=…` directives work as usual. `--shellcheck never`
turns it off for one run.
