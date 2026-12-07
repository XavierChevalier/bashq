package hardcodedip

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "hardcoded-ip",
		Summary:        "an IP address written in the code",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(hardcodedIPCheck)
}

var (
	hardcodedIPv4 = regexp.MustCompile(`(^|[^0-9.])((\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3}))([^0-9.]|$)`)
	// hardcodedIPv6 matches the full form and the compressed one (::),
	// with at least one digit, so that a::b or dead::beef in a function
	// name is no address.
	hardcodedIPv6          = regexp.MustCompile(`(^|[^\w:.])(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,6}(:[0-9a-fA-F]{1,4}){1,6}|([0-9a-fA-F]{1,4}:){1,7}:)([^\w:.]|$)`)
	hardcodedIPVersionName = regexp.MustCompile(`(?i)version|^v(er)?$`)
)

// hardcodedIPCheck reports IP addresses written in the code, in arguments,
// assignments, URLs and heredoc bodies: when the host moves, every copy
// has to be found. Not reported: addresses that mean the same everywhere
// (0.0.0.0, 127.x, 255.255.255.255, 169.254.169.254, ::, ::1), netmasks
// (255.255.255.0), the documentation ranges (192.0.2.x, 198.51.100.x,
// 203.0.113.x, 2001:db8::), and versions (v1.2.3.4, the value of a
// --version option or of a VERSION variable). One finding per line.
func hardcodedIPCheck(in *check.Inspector) {
	if !in.On("hardcoded-ip") {
		return
	}
	versions := map[*syntax.Word]bool{}
	reported := map[int]bool{}
	scan := func(pos syntax.Pos, text string) {
		ip := hardcodedIPFind(text)
		if ip == "" || reported[int(pos.Line())] {
			return
		}
		reported[int(pos.Line())] = true
		in.Add("hardcoded-ip", pos, 1, fmt.Sprintf("%s is an IP address written in the code: take it from the configuration, or use a DNS name", ip))
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CallExpr:
			for i := 1; i < len(c.Args); i++ {
				if prev, _ := check.Static(c.Args[i-1]); strings.Contains(strings.ToLower(prev), "version") {
					versions[c.Args[i]] = true
				}
			}
		case *syntax.Assign:
			if c.Name != nil && c.Value != nil && hardcodedIPVersionName.MatchString(c.Name.Value) {
				versions[c.Value] = true
			}
		case *syntax.Word:
			return !versions[c]
		case *syntax.Lit:
			scan(c.Pos(), c.Value)
		case *syntax.SglQuoted:
			scan(c.Pos(), c.Value)
		}
		return true
	})
}

// hardcodedIPFind returns the first address of text that is worth
// reporting, or "".
func hardcodedIPFind(text string) string {
	for _, m := range hardcodedIPv4.FindAllStringSubmatchIndex(text, -1) {
		ip := text[m[4]:m[5]]
		if m[2] < m[3] { // the character before: a version or a name, v1.2.3.4, app-1.2.3.4
			if before := text[m[2]]; before == 'v' || before == 'V' || before == '-' || before == '_' ||
				(before >= 'a' && before <= 'z') || (before >= 'A' && before <= 'Z') {
				continue
			}
		}
		if hardcodedIPReportableIPv4(text, m) {
			return ip
		}
	}
	for _, m := range hardcodedIPv6.FindAllStringSubmatch(text, -1) {
		ip := m[2]
		lower := strings.ToLower(ip)
		if strings.ContainsAny(ip, "0123456789") && lower != "::1" && !strings.HasPrefix(lower, "2001:db8:") {
			return ip
		}
	}
	return ""
}

// hardcodedIPReportableIPv4 reports whether a matched IPv4 address is a
// real address of some host: valid octets, not a special one.
func hardcodedIPReportableIPv4(text string, m []int) bool {
	var octets [4]int
	for k := range octets {
		n, err := strconv.Atoi(text[m[6+2*k]:m[7+2*k]])
		if err != nil || n > 255 {
			return false
		}
		octets[k] = n
	}
	switch {
	case octets == [4]int{0, 0, 0, 0}, octets[0] == 127, octets[0] == 255,
		octets == [4]int{169, 254, 169, 254},
		octets[0] == 192 && octets[1] == 0 && octets[2] == 2,
		octets[0] == 198 && octets[1] == 51 && octets[2] == 100,
		octets[0] == 203 && octets[1] == 0 && octets[2] == 113:
		return false
	}
	return true
}
