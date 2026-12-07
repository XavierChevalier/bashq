package filelength

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() { check.RegisterFileCheck(fileLength) }

// fileLength reports the length of a file.
func fileLength(in *check.Inspector) {
	if in.On("file-length") {
		in.AddFile("file-length", in.File.Lines, fmt.Sprintf("file is %d lines long", in.File.Lines))
	}
}
