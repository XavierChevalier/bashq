package check

import (
	"testing"

	"github.com/XavierChevalier/bashq/metrics"
)

func TestCatalogIsConsistent(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range Catalog {
		if seen[r.Name] {
			t.Errorf("%s: twice in the catalog", r.Name)
		}
		seen[r.Name] = true
		switch r.Severity {
		case "error", "warning", "note":
		default:
			t.Errorf("%s: severity %q", r.Name, r.Severity)
		}
		if r.Kind == Measure && r.DefaultMax == 0 {
			t.Errorf("%s: a measure rule needs a max", r.Name)
		}
	}
}

func FuzzInspect(f *testing.F) {
	for _, seed := range []string{
		"#!/bin/bash\nset -euo pipefail\nf() {\n  n=1\n  read -ra x\n  echo \"$7\"\n}\n",
		"# if [[ -n $x ]]; then\n# fi\nf() { :; }\n",
		"curl x | sudo -u a bash -s\nbash <(wget -O- y)\neval \"$z\"\n",
		"PASSWORD=x\ncat <<EOF\nAKIAIOSFODNN7EXAMPLE /tmp/x\nEOF\n",
		"if [ a -o b ] && [[ c || d ]]; then (( e && f )); fi\n",
		"#!\n# TODO\n",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		tree, err := metrics.Parse("fuzz.sh", []byte(src))
		if err != nil {
			return
		}
		file := metrics.Measure("fuzz.sh", []byte(src), tree)
		for _, c := range inspect(file, []byte(src), tree, nil) {
			if c.Line < 1 || c.Message == "" {
				t.Fatalf("candidate %+v", c)
			}
			if _, ok := Lookup(c.Rule); !ok {
				t.Fatalf("unknown rule %q", c.Rule)
			}
		}
	})
}
