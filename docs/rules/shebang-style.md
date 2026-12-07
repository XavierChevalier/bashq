[Documentation](../README.md) › [Rules](README.md) › `shebang-style`

# shebang-style

| Reports | Default |
| --- | --- |
| the scripts of a project mix shebangs | on, note |

The scripts of the project run the same shell in different ways:
`#!/bin/bash` in some, `#!/usr/bin/env bash` in others. The way most
scripts running that shell use is the convention; on a tie, the first
script's, in path order.

```text
tools/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (12 of 13): use one [shebang-style]
```

Options do not count (`#!/bin/bash -e` is `#!/bin/bash`), and different
shells are compared apart: `#!/bin/sh` is not a variant of
`#!/usr/bin/env bash`. `env -S` and `env VAR=x` forms are read as `env`.
Libraries have no shebang and are not checked.

**Fix it.** Use the project's shebang.
