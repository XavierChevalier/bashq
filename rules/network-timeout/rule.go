package networktimeout

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "network-timeout",
		Summary:        "a network command has no timeout",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityNetworkTimeout)
}

// reliabilityTimeout is how a network command takes a timeout: long
// options (--max-time 5, --max-time=5), and short option letters (-m 5,
// -m5, -fsSm 5).
type reliabilityTimeout struct {
	long  []string
	short string
	// ssh: the ConnectTimeout option, -o ConnectTimeout=5, in any case.
	ssh bool
	// listen are short option letters that make the command wait on
	// purpose: nc -l.
	listen string
	// remote: the command only uses the network with a host:path argument
	// (rsync).
	remote bool
	// fix is the option the message suggests.
	fix string
}

// reliabilityTimeouts are the network commands bashq checks, and their
// timeout options. A timeout on the connection alone (curl and wget
// --connect-timeout, wget --dns-timeout, rsync --contimeout) is not one: a
// server that accepts the connection, then does not answer, still hangs
// the command.
var reliabilityTimeouts = map[string]reliabilityTimeout{
	"curl":   {long: []string{"--max-time"}, short: "m", fix: "--max-time"},
	"wget":   {long: []string{"--timeout", "--read-timeout"}, short: "T", fix: "--timeout"},
	"ssh":    {ssh: true, fix: "-o ConnectTimeout=10"},
	"scp":    {ssh: true, fix: "-o ConnectTimeout=10"},
	"sftp":   {ssh: true, fix: "-o ConnectTimeout=10"},
	"rsync":  {long: []string{"--timeout"}, ssh: true, remote: true, fix: "--timeout"},
	"nc":     {short: "w", listen: "l", fix: "-w"},
	"ncat":   {long: []string{"--wait", "--idle-timeout"}, short: "wi", listen: "l", fix: "-w"},
	"netcat": {short: "w", listen: "l", fix: "-w"},
}

// reliabilityNetworkTimeout reports the network commands that have no
// timeout: the day the other end hangs, they hang the script.
func reliabilityNetworkTimeout(in *check.Inspector) {
	if !in.On("network-timeout") {
		return
	}
	values := check.ReliabilityOptionValues(in.Tree)
	replaced := check.ReplacedCommands(in.Tree)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := check.Command(c)
		spec, ok := reliabilityTimeouts[name]
		if !ok || replaced[name] || reliabilityHasTimeout(spec, check.ReliabilityExpand(args, values)) || (spec.remote && !reliabilityRemote(args)) {
			return true
		}
		in.Add("network-timeout", c.Pos(), 1, name+" has no timeout: it hangs the script when the other end does not answer; add "+spec.fix)
		return true
	})
}

// reliabilityHasTimeout reports whether arguments hold a timeout option.
func reliabilityHasTimeout(spec reliabilityTimeout, args []*syntax.Word) bool {
	for _, w := range args {
		v := check.Prefix(w)
		for _, long := range spec.long {
			if v == long || strings.HasPrefix(v, long+"=") {
				return true
			}
		}
		short := len(v) > 1 && v[0] == '-' && v[1] != '-'
		if short && spec.short != "" && strings.ContainsAny(v[1:], spec.short) {
			return true
		}
		if short && spec.listen != "" && strings.ContainsAny(v[1:], spec.listen) {
			return true // waits on purpose
		}
		if spec.ssh && strings.Contains(strings.ToLower(v), "connecttimeout") {
			return true
		}
	}
	return false
}

// reliabilityRemote reports whether an argument names a remote path:
// host:path, host::module, rsync://host/module.
func reliabilityRemote(args []*syntax.Word) bool {
	for _, w := range args {
		v := check.Prefix(w)
		if strings.HasPrefix(v, "-") {
			continue
		}
		if strings.Contains(v, "://") || strings.Contains(v, ":") {
			return true
		}
	}
	return false
}
