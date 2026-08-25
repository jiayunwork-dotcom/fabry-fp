package cavity

import "testing"

func TestPresetAirGap(t *testing.T) {
	c, err := PresetAirGap()
	if err != nil || c.LengthM <= 0 {
		t.Fatal(err)
	}
}

func TestSweepLength(t *testing.T) {
	c, err := PresetAirGap()
	if err != nil {
		t.Fatal(err)
	}
	out, err := SweepLength(c, []float64{1e-6, 2e-6}, 6e-7)
	if err != nil || len(out.Points) < 2 {
		t.Fatalf("%v %v", out, err)
	}
}
