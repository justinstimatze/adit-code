package output

import (
	"testing"

	"github.com/justinstimatze/adit-code/internal/config"
	"github.com/justinstimatze/adit-code/internal/score"
)

func TestFilterByMinGrade(t *testing.T) {
	files := []score.FileScore{
		{Path: "a.py", SizeGrade: "A", Lines: 100},
		{Path: "b.py", SizeGrade: "B", Lines: 800},
		{Path: "c.py", SizeGrade: "C", Lines: 2000},
		{Path: "d.py", SizeGrade: "D", Lines: 4000},
		{Path: "f.py", SizeGrade: "F", Lines: 6000},
	}

	tests := []struct {
		grade string
		want  int
	}{
		{"A", 5},
		{"B", 4},
		{"C", 3},
		{"D", 2},
		{"F", 1},
		{"X", 5}, // invalid grade returns all
	}

	for _, tt := range tests {
		filtered := FilterByMinGrade(files, tt.grade)
		if len(filtered) != tt.want {
			t.Errorf("FilterByMinGrade(%q): expected %d files, got %d", tt.grade, tt.want, len(filtered))
		}
	}
}

func TestSortFiles(t *testing.T) {
	files := []score.FileScore{
		{Path: "c.py", Lines: 100, BlastRadius: score.BlastRadius{ImportedByCount: 5}},
		{Path: "a.py", Lines: 300, BlastRadius: score.BlastRadius{ImportedByCount: 1}},
		{Path: "b.py", Lines: 200, BlastRadius: score.BlastRadius{ImportedByCount: 10}},
	}

	SortFiles(files, "name")
	if files[0].Path != "a.py" {
		t.Errorf("sort by name: expected a.py first, got %s", files[0].Path)
	}

	SortFiles(files, "size")
	if files[0].Path != "a.py" {
		t.Errorf("sort by size: expected a.py (300) first, got %s (%d)", files[0].Path, files[0].Lines)
	}

	SortFiles(files, "blast")
	if files[0].Path != "b.py" {
		t.Errorf("sort by blast: expected b.py (10) first, got %s", files[0].Path)
	}
}

func TestHasIssues(t *testing.T) {
	cfg := config.Default()
	clean := &score.RepoScore{Summary: score.RepoSummary{}}
	if HasIssues(clean, cfg) {
		t.Error("expected no issues for clean repo")
	}

	withCycles := &score.RepoScore{
		Summary: score.RepoSummary{
			Cycles: []score.ImportCycle{{Files: []string{"a", "b"}, Length: 2}},
		},
	}
	if !HasIssues(withCycles, cfg) {
		t.Error("expected issues when cycles present")
	}

	// Ambiguous names are reported but do not gate by default.
	withAmbig := &score.RepoScore{
		Files: []score.FileScore{{Path: "a.py", Lines: 100, Ambiguity: score.AmbiguityResult{GrepNoise: 9}}},
		Summary: score.RepoSummary{
			AmbiguousNames: []score.AmbiguousName{{Name: "foo", Count: 3}},
		},
	}
	if HasIssues(withAmbig, cfg) {
		t.Error("expected ambiguous names alone not to gate with default thresholds")
	}
	cfg.Thresholds.MaxAmbiguityDefs = 3
	if !HasIssues(withAmbig, cfg) {
		t.Error("expected grep noise to gate once its threshold is set")
	}

	big := &score.RepoScore{Files: []score.FileScore{{Path: "big.py", Lines: 4000}}}
	if !HasIssues(big, config.Default()) {
		t.Error("expected a file over the size threshold to gate")
	}
}

func TestGatingRegressions(t *testing.T) {
	regs := []score.Regression{
		{Metric: "lines", Before: 400, After: 600, Delta: 200}, // A -> B
		{Metric: "grep_noise", Before: 1, After: 4, Delta: 3},
		{Metric: "blast_radius", Before: 2, After: 5, Delta: 3},
	}
	cfg := config.Default()
	got := GatingRegressions("a.py", regs, cfg)
	if len(got) != 1 || got[0].Metric != "lines" {
		t.Errorf("default config: expected only lines to gate, got %v", got)
	}

	cfg.Thresholds.MaxBlastRadius = 20
	got = GatingRegressions("a.py", regs, cfg)
	if len(got) != 2 || got[1].Metric != "blast_radius" {
		t.Errorf("with max_blast_radius set: expected lines and blast_radius, got %v", got)
	}

	cfg = config.Default()
	cfg.PerPath = map[string]config.ThresholdConfig{"core_*.py": {MaxAmbiguityDefs: 2}}
	if got := GatingRegressions("core_x.py", regs, cfg); len(got) != 2 {
		t.Errorf("per-path grep noise threshold: expected 2 gating, got %v", got)
	}
	if got := GatingRegressions("other.py", regs, cfg); len(got) != 1 {
		t.Errorf("per-path threshold should not apply elsewhere, got %v", got)
	}
}

func TestCheckFileThresholds(t *testing.T) {
	cfg := config.Default()
	cfg.Thresholds.MaxFileLines = 500
	cfg.Thresholds.MaxBlastRadius = 5

	f := &score.FileScore{
		Lines:        1000,
		ContextReads: score.ContextReads{Total: 3},
		BlastRadius:  score.BlastRadius{ImportedByCount: 10},
	}

	violations := CheckFileThresholds("big.py", f, cfg)
	if len(violations) != 2 {
		t.Errorf("expected 2 violations (lines + blast), got %d: %v", len(violations), violations)
	}
}

func TestCheckFileThresholds_NoViolations(t *testing.T) {
	cfg := config.Default()
	f := &score.FileScore{
		Lines:        100,
		ContextReads: score.ContextReads{Total: 2},
		BlastRadius:  score.BlastRadius{ImportedByCount: 1},
	}
	violations := CheckFileThresholds("small.py", f, cfg)
	if len(violations) != 0 {
		t.Errorf("expected no violations, got %d: %v", len(violations), violations)
	}
}

func TestCheckThresholds_IncludesCycles(t *testing.T) {
	cfg := config.Default()
	result := &score.RepoScore{
		Files: []score.FileScore{{Path: "a.py", Lines: 100}},
		Summary: score.RepoSummary{
			Cycles: []score.ImportCycle{
				{Files: []string{"a.py", "b.py"}, Length: 2},
			},
		},
	}
	violations := CheckThresholds(result, cfg)
	found := false
	for _, v := range violations {
		if len(v) > 0 {
			found = true
		}
	}
	if !found {
		t.Error("expected cycle violation")
	}
}

func TestGatingRegressions_SizeGrowth(t *testing.T) {
	cfg := config.Default() // max_file_lines 3000
	cases := []struct {
		before, after int
		gates         bool
	}{
		{100, 101, false},   // +1 line, still grade A
		{1600, 2900, false}, // large growth within grade C, under the limit
		{499, 500, true},    // A -> B
		{2999, 3001, true},  // C -> D and over max_file_lines
		{3500, 3600, false}, // already over the limit, same grade (the absolute check reports it)
	}
	for _, c := range cases {
		regs := []score.Regression{{Metric: "lines", Before: c.before, After: c.after, Delta: c.after - c.before}}
		got := len(GatingRegressions("a.py", regs, cfg)) == 1
		if got != c.gates {
			t.Errorf("lines %d->%d: gates=%v, want %v", c.before, c.after, got, c.gates)
		}
	}

	// A per-path limit inside a grade still gates when crossed.
	cfg.PerPath = map[string]config.ThresholdConfig{"small_*.py": {MaxFileLines: 800}}
	regs := []score.Regression{{Metric: "lines", Before: 700, After: 900, Delta: 200}}
	if len(GatingRegressions("small_x.py", regs, cfg)) != 1 {
		t.Error("crossing a per-path max_file_lines should gate")
	}
}
