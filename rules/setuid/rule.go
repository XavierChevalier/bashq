package setuid

import (
	"fmt"
	"os"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "setuid",
		Summary:        "a script with the setuid or setgid bit",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsSetuid)
}

// conventionsSetuid reports a script with the setuid or setgid bit. The
// kernel ignores the bit on scripts on most systems (Linux among them), and
// where it does not, the interpreter can be tricked into running other code
// with the owner's rights (Google's shell style guide forbids it).
func conventionsSetuid(in *check.Inspector) {
	if !in.On("setuid") {
		return
	}
	info, err := os.Stat(in.File.Path)
	if err != nil {
		return
	}
	var bits []string
	if info.Mode()&os.ModeSetuid != 0 {
		bits = append(bits, "setuid")
	}
	if info.Mode()&os.ModeSetgid != 0 {
		bits = append(bits, "setgid")
	}
	if len(bits) == 0 {
		return
	}
	bit, it := "bit", "it"
	if len(bits) > 1 {
		bit, it = "bits", "them"
	}
	in.AddFile("setuid", 1, fmt.Sprintf("script has the %s %s: most kernels ignore %s on scripts, and where honoured a script cannot use %s safely; use sudo with a rule for this command", strings.Join(bits, " and "), bit, it, it))
}
