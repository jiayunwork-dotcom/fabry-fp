package spectrum_test

import (
	"math"
	"testing"

	"fabry-fp/internal/cavity"
	"fabry-fp/internal/spectrum"
)

func airGapConfig() spectrum.ScanConfig {
	return spectrum.ScanConfig{
		Cavity: cavity.Cavity{LengthM: 0.001, Index: 1.0, Reflect: 0.9},
		Grid:   spectrum.Grid{MinM: 6.30e-7, MaxM: 6.36e-7, Points: 6001},
	}
}

func TestScanPeakSpacingMatchesFSR(t *testing.T) {
	cfg := airGapConfig()
	res, err := spectrum.Scan(cfg)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(res.Peaks) < 10 {
		t.Errorf("peaks = %d, want >= 10", len(res.Peaks))
	}
	if res.Spacing == nil || res.Spacing.Count == 0 {
		t.Fatalf("no peak spacing statistics")
	}
	if !res.Spacing.ConsistentWithFSR {
		t.Errorf("spacing deviation = %.3f%%, want <= %.1f%%",
			res.Spacing.DeviationPercent, spectrum.SpacingTolerancePercent)
	}
	expected := cfg.ExpectedPeakCount()
	if math.Abs(float64(len(res.Peaks))-expected)/expected > 0.15 {
		t.Errorf("peak count %d vs expected %.1f", len(res.Peaks), expected)
	}
	wantFSR := cavity.SpeedOfLight / (2 * 1.0 * 0.001)
	if math.Abs(res.FSRHz-wantFSR)/wantFSR > 1e-9 {
		t.Errorf("FSRHz = %g, want %g", res.FSRHz, wantFSR)
	}
}

func TestR0HasNoPeaks(t *testing.T) {
	cfg := spectrum.ScanConfig{
		Cavity: cavity.Cavity{LengthM: 0.001, Index: 1.0, Reflect: 0.0},
		Grid:   spectrum.Grid{MinM: 6.3e-7, MaxM: 6.4e-7, Points: 101},
	}
	res, err := spectrum.Scan(cfg)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(res.Peaks) != 0 {
		t.Errorf("R=0 should have no peaks, got %d", len(res.Peaks))
	}
	for i, v := range res.Transmissions {
		if math.Abs(v-1.0) > 1e-12 {
			t.Fatalf("R=0 transmission at index %d = %g, want 1.0", i, v)
		}
	}
}

func TestDoubleLengthCrossRule(t *testing.T) {
	cfg := airGapConfig()
	res, err := spectrum.CheckDoubleLength(cfg)
	if err != nil {
		t.Fatalf("CheckDoubleLength: %v", err)
	}
	if !res.Pass {
		t.Errorf("double-length rule failed: %s", res.Summary)
	}
	if got := res.Metrics[0].Ratio; math.Abs(got-0.5) > 1e-6 {
		t.Errorf("FSR ratio = %.6g, want 0.5", got)
	}
	if pc := res.Metrics[1].Ratio; pc < 1.6 || pc > 2.5 {
		t.Errorf("peak count ratio = %.3g, want ~2.0", pc)
	}
}

func TestRaiseReflectivitySharpensPeaks(t *testing.T) {
	cfg := airGapConfig()
	cfg.Cavity.Reflect = 0.8
	res, err := spectrum.CheckRaiseReflectivity(cfg, 0.95)
	if err != nil {
		t.Fatalf("CheckRaiseReflectivity: %v", err)
	}
	if !res.Pass {
		t.Errorf("raise-reflectivity rule failed: %s", res.Summary)
	}
	if r := res.Metrics[0].Ratio; r <= 1.0 {
		t.Errorf("finesse ratio = %.4g, want > 1", r)
	}
	if r := res.Metrics[1].Ratio; r >= 1.0 {
		t.Errorf("FWHM ratio = %.4g, want < 1", r)
	}
}

func TestTiltAngleChangesFSR(t *testing.T) {
	cfg := airGapConfig()
	tilt := 15 * math.Pi / 180
	res, err := spectrum.CheckTiltAngle(cfg, tilt)
	if err != nil {
		t.Fatalf("CheckTiltAngle: %v", err)
	}
	if !res.Pass {
		t.Errorf("tilt-angle rule failed: %s", res.Summary)
	}
	expected := 1 / math.Cos(tilt)
	if r := res.Metrics[0].Ratio; math.Abs(r/expected-1) > 1e-4 {
		t.Errorf("FSR ratio = %.6g, want %.6g", r, expected)
	}
	expectedCount := math.Cos(tilt)
	if r := res.Metrics[1].Ratio; math.Abs(r/expectedCount-1) > 0.25 {
		t.Errorf("peak count ratio = %.4g, want ~%.4g", r, expectedCount)
	}
}

func TestRunCrossChecks(t *testing.T) {
	cfg := airGapConfig()
	summary, err := spectrum.RunCrossChecks(cfg, spectrum.DefaultCrossOptions())
	if err != nil {
		t.Fatalf("RunCrossChecks: %v", err)
	}
	if len(summary.Rules) != 3 {
		t.Errorf("rules = %d, want 3", len(summary.Rules))
	}
	if !summary.AllPass {
		for i := range summary.Rules {
			t.Errorf("rule %s pass=%v summary=%s",
				summary.Rules[i].Rule, summary.Rules[i].Pass, summary.Rules[i].Summary)
		}
	}
}

func TestScanRejectsInvalidConfig(t *testing.T) {
	bad := []struct {
		name string
		cfg  spectrum.ScanConfig
	}{
		{
			"reflectivity at one",
			spectrum.ScanConfig{
				Cavity: cavity.Cavity{LengthM: 0.001, Index: 1.0, Reflect: 1.0},
				Grid:   spectrum.Grid{MinM: 6.3e-7, MaxM: 6.4e-7, Points: 101},
			},
		},
		{
			"zero length",
			spectrum.ScanConfig{
				Cavity: cavity.Cavity{LengthM: 0, Index: 1.0, Reflect: 0.9},
				Grid:   spectrum.Grid{MinM: 6.3e-7, MaxM: 6.4e-7, Points: 101},
			},
		},
		{
			"inverted band",
			spectrum.ScanConfig{
				Cavity: cavity.Cavity{LengthM: 0.001, Index: 1.0, Reflect: 0.9},
				Grid:   spectrum.Grid{MinM: 6.4e-7, MaxM: 6.3e-7, Points: 101},
			},
		},
		{
			"too few points",
			spectrum.ScanConfig{
				Cavity: cavity.Cavity{LengthM: 0.001, Index: 1.0, Reflect: 0.9},
				Grid:   spectrum.Grid{MinM: 6.3e-7, MaxM: 6.4e-7, Points: 2},
			},
		},
		{
			"non-positive band edge",
			spectrum.ScanConfig{
				Cavity: cavity.Cavity{LengthM: 0.001, Index: 1.0, Reflect: 0.9},
				Grid:   spectrum.Grid{MinM: -1, MaxM: 6.4e-7, Points: 101},
			},
		},
	}
	for _, tc := range bad {
		if _, err := spectrum.Scan(tc.cfg); err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
}
