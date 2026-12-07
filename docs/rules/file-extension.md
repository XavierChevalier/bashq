[Documentation](../README.md) › [Rules](README.md) › `file-extension`

# file-extension

| Reports | Default |
| --- | --- |
| an executable script ends in .sh or .bash | on, note |

An executable script ends in `.sh` or `.bash`.
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#file-extensions):
executables have no extension, since the language is a detail of the
command and may change; libraries end in `.sh` and are not executable.
bashq reads the file mode, so a file it cannot `stat` is skipped.

```text
tools/release.sh:1 note release.sh is an executable with an extension: name it release, and keep .sh for libraries [file-extension]
```

**Fix it.** Rename the file without its extension, or remove its
executable bit if it is a library that scripts source.
