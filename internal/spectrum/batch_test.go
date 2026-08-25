package spectrum

import "testing"

func TestDefaultAirGapScan(t *testing.T) {
	cfg, err := DefaultAirGapScan()
	if err != nil {
		t.Fatal(err)
	}
	res, err := Scan(cfg)
	if err != nil || res.FSRHz <= 0 {
		t.Fatalf("%v %v", res, err)
	}
}
