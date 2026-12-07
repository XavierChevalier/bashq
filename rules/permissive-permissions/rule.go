package permissivepermissions

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "permissive-permissions",
		Summary:        "a file or directory any user can write: chmod 777, umask 000",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(permissivePermissionsCheck)
}

// permissivePermissionsCheck reports modes that let any user write: chmod 777,
// chmod o+w.
func permissivePermissionsCheck(in *check.Inspector) {
	if !in.On("permissive-permissions") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := check.Command(c)
		switch name {
		case "chmod":
			for _, w := range args {
				v, ok := check.Static(w)
				if !ok || strings.HasPrefix(v, "-") {
					continue
				}
				if permissivePermissionsWorldWritable(v) {
					in.Add("permissive-permissions", c.Pos(), 1, fmt.Sprintf("chmod %s lets any user write: give write to the owner only (755, 644, u+w)", v))
				}
				break
			}
		case "install", "mkdir":
			if v := permissivePermissionsModeOption(args); v != "" && permissivePermissionsWorldWritable(v) {
				in.Add("permissive-permissions", c.Pos(), 1, fmt.Sprintf("%s -m %s lets any user write: give write to the owner only (755, 644, u+w)", name, v))
			}
		case "umask":
			if len(args) == 1 {
				v, ok := check.Static(args[0])
				if n, err := strconv.ParseUint(v, 8, 32); ok && err == nil && n&0o002 == 0 {
					in.Add("permissive-permissions", c.Pos(), 1, fmt.Sprintf("umask %s lets any user write the files the script creates: use umask 022, or 077 for private files", v))
				}
			}
		}
		return true
	})
}

// permissivePermissionsModeOption returns the value of -m MODE, -mMODE, --mode MODE
// or --mode=MODE, or "".
func permissivePermissionsModeOption(args []*syntax.Word) string {
	for i, w := range args {
		v, ok := check.Static(w)
		if !ok {
			continue
		}
		switch {
		case v == "-m" || v == "--mode":
			if i+1 < len(args) {
				next, _ := check.Static(args[i+1])
				return next
			}
		case strings.HasPrefix(v, "--mode="):
			return strings.TrimPrefix(v, "--mode=")
		case strings.HasPrefix(v, "-m") && !strings.HasPrefix(v, "--"):
			return v[2:]
		}
	}
	return ""
}

// permissivePermissionsWorldWritable reports whether a mode gives write to others:
// an octal mode with the write bit of others (777, 0666), or a symbolic
// clause that adds or sets w for o or a (o+w, a=rwx, ugo+w). A clause
// with no who (+w) follows the umask, which usually keeps others out: it
// is not reported. Neither is a sticky directory (1777), the deliberate
// form of a shared directory, where users cannot remove each other's
// files.
func permissivePermissionsWorldWritable(mode string) bool {
	if n, err := strconv.ParseUint(mode, 8, 32); err == nil {
		return n&0o002 != 0 && n&0o1000 == 0
	}
	for _, clause := range strings.Split(mode, ",") {
		i := strings.IndexAny(clause, "+-=")
		if i <= 0 {
			continue
		}
		who := clause[:i]
		if strings.Trim(who, "ugoa") != "" || !strings.ContainsAny(who, "oa") {
			continue
		}
		// One or more operations: o+w-x, a=rw.
		ops := clause[i:]
		for len(ops) > 0 {
			op := ops[0]
			j := strings.IndexAny(ops[1:], "+-=")
			perms := ops[1:]
			if j >= 0 {
				perms = ops[1 : j+1]
			}
			if op != '-' && strings.Contains(perms, "w") {
				return true
			}
			if j < 0 {
				break
			}
			ops = ops[j+1:]
		}
	}
	return false
}
