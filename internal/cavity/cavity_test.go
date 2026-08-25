package cavity_test

import (
	"math"
	"testing"

	"fabry-fp/internal/cavity"
)

func TestValidateRejectsInvalidParams(t *testing.T) {
	cases := []struct {
		name                          string
		length, index, refl, abs, ang float64
		wantErr                       bool
	}{
		{"zero length", 0, 1.0, 0.5, 0, 0, true},
		{"negative length", -0.001, 1.0, 0.5, 0, 0, true},
		{"zero index", 0.001, 0, 0.5, 0, 0, true},
		{"negative index", 0.001, -1.0, 0.5, 0, 0, true},
		{"negative reflectivity", 0.001, 1.0, -0.1, 0, 0, true},
		{"unity reflectivity", 0.001, 1.0, 1.0, 0, 0, true},
		{"reflectivity above one", 0.001, 1.0, 1.2, 0, 0, true},
		{"negative absorption", 0.001, 1.0, 0.5, -0.01, 0, true},
		{"absorption at one", 0.001, 1.0, 0.5, 1.0, 0, true},
		{"angle at ninety degrees", 0.001, 1.0, 0.5, 0, math.Pi / 2, true},
		{"angle negative", 0.001, 1.0, 0.5, 0, -0.1, true},
		{"valid cavity", 0.001, 1.0, 0.95, 0.02, 0.1, false},
	}
	for _, tc := range cases {
		c, err := cavity.New(tc.length, tc.index, tc.refl, tc.abs, tc.ang)
		if tc.wantErr && err == nil {
			t.Errorf("New(%s): expected error, got cavity %+v", tc.name, c)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("New(%s): expected no error, got %v", tc.name, err)
		}
	}
}

func TestValidateRejectsNonPositiveWavelength(t *testing.T) {
	c, err := cavity.New(0.001, 1.0, 0.95, 0, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, wl := range []float64{0, -6.33e-7} {
		if _, err := c.Transmission(wl); err == nil {
			t.Errorf("Transmission(%g): expected error for non-positive wavelength", wl)
		}
		if _, err := c.PhaseDelta(wl); err == nil {
			t.Errorf("PhaseDelta(%g): expected error for non-positive wavelength", wl)
		}
		if _, err := c.NearResonance(wl); err == nil {
			t.Errorf("NearResonance(%g): expected error for non-positive wavelength", wl)
		}
	}
}

func TestAiryTransmissionKnownValues(t *testing.T) {
	c, err := cavity.New(0.001, 1.0, 0.9, 0, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := c.TransmissionAtPhase(0); math.Abs(got-1.0) > 1e-12 {
		t.Errorf("TransmissionAtPhase(0) = %.12g, want 1.0", got)
	}
	if got := c.TransmissionAtPhase(2 * math.Pi); math.Abs(got-1.0) > 1e-12 {
		t.Errorf("TransmissionAtPhase(2π) = %.12g, want 1.0", got)
	}
	f := 4 * 0.9 / (0.1 * 0.1)
	want := 1 / (1 + f)
	if got := c.TransmissionAtPhase(math.Pi); math.Abs(got-want) > 1e-12 {
		t.Errorf("TransmissionAtPhase(π) = %.12g, want %.12g", got, want)
	}

	c0, err := cavity.New(0.001, 1.0, 0, 0, 0)
	if err != nil {
		t.Fatalf("New(R=0): %v", err)
	}
	for _, d := range []float64{0, 1, math.Pi, 5.3} {
		if got := c0.TransmissionAtPhase(d); math.Abs(got-1.0) > 1e-12 {
			t.Errorf("R=0 transmission at δ=%g = %.12g, want 1.0", d, got)
		}
	}
}

func TestFinesseIncreasesWithReflectivity(t *testing.T) {
	want := map[float64]float64{
		0.2:  math.Pi * math.Sqrt(0.2) / 0.8,
		0.5:  math.Pi * math.Sqrt(0.5) / 0.5,
		0.8:  math.Pi * math.Sqrt(0.8) / 0.2,
		0.95: math.Pi * math.Sqrt(0.95) / 0.05,
	}
	for r, exp := range want {
		got := cavity.Finesse(r)
		if math.Abs(got-exp) > 1e-9 {
			t.Errorf("Finesse(%g) = %.10g, want %.10g", r, got, exp)
		}
	}
	prev := -1.0
	for _, r := range []float64{0, 0.1, 0.3, 0.5, 0.7, 0.9, 0.99} {
		f := cavity.Finesse(r)
		if f <= prev {
			t.Errorf("Finesse(%g)=%g must exceed previous %g", r, f, prev)
		}
		prev = f
	}
}

func TestFSRInverseLength(t *testing.T) {
	base, err := cavity.New(0.001, 1.0, 0.9, 0, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	double, err := cavity.New(0.002, 1.0, 0.9, 0, 0)
	if err != nil {
		t.Fatalf("New(double): %v", err)
	}
	if got := base.FSRHz() / double.FSRHz(); math.Abs(got-2.0) > 1e-12 {
		t.Errorf("FSR(L)/FSR(2L) = %g, want 2.0", got)
	}

	exp := cavity.SpeedOfLight / (2 * 1.0 * 0.001)
	if got := base.FSRHz(); math.Abs(got-exp)/exp > 1e-12 {
		t.Errorf("FSRHz = %g, want %g", got, exp)
	}

	c2, err := cavity.New(0.002, 0.5, 0.9, 0, 0)
	if err != nil {
		t.Fatalf("New(c2): %v", err)
	}
	if math.Abs(base.FSRHz()-c2.FSRHz()) > 1e-6 {
		t.Errorf("same optical thickness must give same FSR: %g vs %g", base.FSRHz(), c2.FSRHz())
	}
}

func TestAbsorptionLowersPeakTransmission(t *testing.T) {
	ideal, err := cavity.New(0.001, 1.0, 0.9, 0, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := ideal.PeakTransmission(); math.Abs(got-1.0) > 1e-12 {
		t.Errorf("lossless peak transmission = %g, want 1.0", got)
	}

	lossy, err := cavity.New(0.001, 1.0, 0.9, 0.05, 0)
	if err != nil {
		t.Fatalf("New(lossy): %v", err)
	}
	got := lossy.PeakTransmission()
	if got >= 1.0 {
		t.Errorf("lossy peak transmission = %g, want < 1.0", got)
	}

	more, err := cavity.New(0.001, 1.0, 0.9, 0.10, 0)
	if err != nil {
		t.Fatalf("New(more): %v", err)
	}
	if got := more.PeakTransmission(); got >= lossy.PeakTransmission() {
		t.Errorf("peak with A=0.10 (%g) should be below peak with A=0.05 (%g)", got, lossy.PeakTransmission())
	}

	if ef := cavity.EffectiveFinesse(0.9, 0.1); ef >= cavity.Finesse(0.9) {
		t.Errorf("effective finesse %g should be below ideal %g", ef, cavity.Finesse(0.9))
	}
}

func TestNearResonanceAtResonantWavelength(t *testing.T) {
	c, err := cavity.New(0.001, 1.5, 0.9, 0, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	order := 5000
	wl := 2 * 1.5 * 0.001 / float64(order)

	ok, err := c.NearResonance(wl)
	if err != nil {
		t.Fatalf("NearResonance: %v", err)
	}
	if !ok {
		t.Errorf("NearResonance(%g): expected true at resonant wavelength", wl)
	}
	m, err := c.ResonanceOrder(wl)
	if err != nil {
		t.Fatalf("ResonanceOrder: %v", err)
	}
	if m != order {
		t.Errorf("ResonanceOrder(%g) = %d, want %d", wl, m, order)
	}

	detune := wl * wl / (4 * 1.5 * 0.001)
	off := wl + detune
	ok, err = c.NearResonance(off)
	if err != nil {
		t.Fatalf("NearResonance(off): %v", err)
	}
	if ok {
		t.Errorf("NearResonance(%g): expected false at half-FSR detune", off)
	}
}

func TestDetuningWrapping(t *testing.T) {
	for _, delta := range []float64{0, math.Pi, 2 * math.Pi, 7 * math.Pi / 2, -3.1 * math.Pi, 100.7} {
		w := cavity.WrapPhase(delta)
		if math.Abs(w) > math.Pi+1e-9 {
			t.Errorf("WrapPhase(%g) = %g, outside (-π, π]", delta, w)
		}
		if math.Abs(math.Sin(w/2)-math.Sin(delta/2)) > 1e-12 {
			t.Errorf("WrapPhase(%g) altered sin(δ/2): %g vs %g", delta, math.Sin(w/2), math.Sin(delta/2))
		}
	}
}
