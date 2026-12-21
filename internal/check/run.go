package check

import (
	"github.com/XavierChevalier/bashq/dup"
	"github.com/XavierChevalier/bashq/internal/config"
	"github.com/XavierChevalier/bashq/internal/discover"
)

// Options configures a run.
type Options struct {
	Config *config.Config
	// Paths are the files and directories to analyse.
	Paths []string
	// Only runs these rules (all enabled rules when empty).
	Only []string
	// Baseline is the baseline file ("" for none).
	Baseline string
	// Ratchet reports baseline rows that tolerate more than needed, and
	// bashq-disable directives that turn off nothing.
	Ratchet bool
	// ShellCheckCache is the directory that keeps ShellCheck's comments
	// from one run to the next ("" for none).
	ShellCheckCache string
}

// Report is the outcome of a run.
type Report struct {
	Analysis *Analysis
	Settings *Settings
	// All are the findings that no bashq-disable directive turns off,
	// before the baseline.
	All []Finding
	// Disabled counts the findings bashq-disable directives turn off.
	Disabled int
	// New are the findings the baseline does not tolerate: the check fails
	// when there is one.
	New []Finding
	// Baselined counts the findings the baseline tolerates.
	Baselined int
	// ShellCheck tells whether ShellCheck ran.
	ShellCheck bool
}

// Run discovers the scripts, measures them, applies the rules, runs
// ShellCheck and compares the result with the baseline.
func Run(opts Options) (*Report, error) {
	settings, err := Resolve(opts.Config)
	if err != nil {
		return nil, err
	}
	if len(opts.Only) > 0 {
		if err := settings.Only(opts.Only); err != nil {
			return nil, err
		}
	}
	paths, err := discover.Files(opts.Paths, opts.Config.Exclude, opts.Config.Embedded.On())
	if err != nil {
		return nil, err
	}

	var dupOpts *dup.Options
	if settings.Enabled("duplication") {
		dupOpts = &dup.Options{MinUnits: opts.Config.Duplication.MinUnits, MinLines: opts.Config.Duplication.MinLines}
	}
	analysis := Analyze(paths, dupOpts)
	report := &Report{Analysis: analysis, Settings: settings}
	report.All = analysis.Findings(settings)

	if settings.Enabled("shellcheck") {
		ok, err := ShellCheckAvailable(opts.Config.ShellCheck)
		if err != nil {
			return nil, err
		}
		if ok && len(analysis.Files) > 0 {
			found, err := analysis.ShellCheckFindings(opts.Config.ShellCheck, opts.ShellCheckCache)
			if err != nil {
				return nil, err
			}
			report.All = append(report.All, found...)
			Sort(report.All)
			report.ShellCheck = true
		} else {
			// Its baseline rows must not look stale.
			settings.Disable("shellcheck")
		}
	}

	report.All = dropExcluded(report.All, settings)
	directives := ApplyDirectives(report.All, paths, settings, opts.Ratchet)
	report.All, report.Disabled = directives.Kept, directives.Disabled

	baseline := Baseline{}
	if opts.Baseline != "" {
		if baseline, err = ReadBaseline(opts.Baseline); err != nil {
			return nil, err
		}
	}
	analysed := map[string]bool{}
	for _, p := range paths {
		analysed[p] = true
	}
	outcome := baseline.Apply(report.All, settings, analysed, opts.Ratchet)
	report.New, report.Baselined = outcome.New, outcome.Baselined
	return report, nil
}

// dropExcluded removes the findings of a rule on the paths it excludes. A
// duplicated block goes when either copy is excluded.
func dropExcluded(findings []Finding, s *Settings) []Finding {
	kept := findings[:0]
	for _, f := range findings {
		if s.Excluded(f.Rule, f.Path) || (f.Related != nil && s.Excluded(f.Rule, f.Related.Path)) {
			continue
		}
		kept = append(kept, f)
	}
	return kept
}
