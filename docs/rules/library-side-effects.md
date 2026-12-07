[Documentation](../README.md) › [Rules](README.md) › `library-side-effects`

# library-side-effects

| Reports | Default |
| --- | --- |
| a library runs code, sets options or changes directory when sourced | on |

A library runs code when a script sources it. A library should only define
functions and constants: anything else it runs at load time changes the
script that sources it, often without that script knowing.

```text
lib/log.sh:3:1 warning set runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants [library-side-effects]
```

A library is a file with no shebang that defines at least one function and
does not read the script's arguments outside its functions. A file with
no shebang and no function, or one that runs `main "$@"`, is a script run
as `bash x.sh`, and is not checked.

Allowed at the top level of a library: function definitions, assignments
and declarations (`readonly`, `declare`, `export`), `source` and `.` of
other libraries, defaults (`: "${LEVEL:=info}"`), tests, and an include
guard (`[[ -n ${LOADED:-} ]] && return 0`). Anything else is reported, one
finding per top-level statement: `set`, `shopt`, `cd`, `trap`, `umask` and
`exit` with what they do to the script, other commands as code to move
into a function.

**Fix it.** Move the code into a function the script calls when it wants
it: `log::init() { exec 3>>"${LOG_FILE}"; }`. Leave the shell options to
the script: it sets `set -euo pipefail` itself.
