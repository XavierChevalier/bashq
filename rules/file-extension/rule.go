package fileextension

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "file-extension",
		Summary:        "an executable script ends in .sh or .bash",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsFileExtension)
}

// conventionsFileExtension reports an executable script whose name ends in
// .sh or .bash. Google's shell style guide: executables have no extension
// (the language is a detail of the command, and may change), libraries end
// in .sh and are not executable. Only the file mode tells an executable,
// so a file that cannot be read with os.Stat is skipped.
func conventionsFileExtension(in *check.Inspector) {
	if !in.On("file-extension") {
		return
	}
	info, err := os.Stat(in.File.Path)
	if err != nil || info.Mode()&0o111 == 0 {
		return
	}
	base := filepath.Base(in.File.Path)
	ext := filepath.Ext(base)
	if ext != ".sh" && ext != ".bash" {
		return
	}
	in.AddFile("file-extension", 1, fmt.Sprintf("%s is an executable with an extension: name it %s, and keep %s for libraries", base, strings.TrimSuffix(base, ext), ext))
}
