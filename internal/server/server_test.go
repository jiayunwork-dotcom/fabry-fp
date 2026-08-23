package server_test

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fabry-fp/internal/server"
)

// newTestServer boots an in-memory HTTP server with a throwaway static dir.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	handler := server.New(t.TempDir(), "testdata/air-gap.json")
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

// TestAiryEndpointSuccess posts a resonant wavelength and checks the
// transmission reaches the peak while FSR matches c/(2nL).
func TestAiryEndpointSuccess(t *testing.T) {
	srv := newTestServer(t)
	order := 3175
	wl := 2 * 0.001 / float64(order)
	body := fmt.Sprintf(
		`{"length_m":0.001,"index":1.0,"reflectivity":0.9,"wavelength_m":%.17g}`,
		wl)
	resp, err := http.Post(srv.URL+"/api/airy", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST /api/airy: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var out server.AiryResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if math.Abs(out.Transmission-1.0) > 1e-6 {
		t.Errorf("transmission = %.10g, want ~1.0 at resonance", out.Transmission)
	}
	if !out.NearResonance {
		t.Errorf("near_resonance = false, want true at resonance")
	}
	if out.ResonanceOrder != order {
		t.Errorf("resonance_order = %d, want %d", out.ResonanceOrder, order)
	}
	wantFSR := 2.99792458e8 / (2 * 0.001)
	if math.Abs(out.FSRHz-wantFSR)/wantFSR > 1e-9 {
		t.Errorf("fsr_hz = %g, want %g", out.FSRHz, wantFSR)
	}
}

// TestAiryEndpointInvalidParams checks that bad cavity parameters and a
// malformed body all produce a 400 with a backend error JSON body.
func TestAiryEndpointInvalidParams(t *testing.T) {
	srv := newTestServer(t)
	bad := []struct {
		name string
		body string
	}{
		{"reflectivity at one", `{"length_m":0.001,"index":1.0,"reflectivity":1.0,"wavelength_m":6.33e-7}`},
		{"zero length", `{"length_m":0,"index":1.0,"reflectivity":0.9,"wavelength_m":6.33e-7}`},
		{"negative wavelength", `{"length_m":0.001,"index":1.0,"reflectivity":0.9,"wavelength_m":-1e-9}`},
		{"malformed json", `{not json`},
	}
	for _, tc := range bad {
		resp, err := http.Post(srv.URL+"/api/airy", "application/json", strings.NewReader(tc.body))
		if err != nil {
			t.Fatalf("%s: POST: %v", tc.name, err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			resp.Body.Close()
			t.Errorf("%s: status = %d, want 400", tc.name, resp.StatusCode)
			continue
		}
		var er server.ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&er); err != nil {
			resp.Body.Close()
			t.Fatalf("%s: decode error body: %v", tc.name, err)
		}
		resp.Body.Close()
		if strings.TrimSpace(er.Error) == "" {
			t.Errorf("%s: error JSON must carry a non-empty message", tc.name)
		}
	}
}

// TestScanEndpointSuccess posts a band scan and verifies the returned
// spectrum, peak table and FSR all come from the backend computation.
func TestScanEndpointSuccess(t *testing.T) {
	srv := newTestServer(t)
	body := `{"length_m":0.001,"index":1.0,"reflectivity":0.9,"wavelength_min_m":6.30e-7,"wavelength_max_m":6.36e-7,"points":6001}`
	resp, err := http.Post(srv.URL+"/api/scan", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST /api/scan: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var out server.ScanResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(out.WavelengthsM) != 6001 {
		t.Errorf("wavelengths = %d, want 6001", len(out.WavelengthsM))
	}
	if len(out.Transmissions) != 6001 {
		t.Errorf("transmissions = %d, want 6001", len(out.Transmissions))
	}
	if len(out.Peaks) < 10 {
		t.Errorf("peaks = %d, want >= 10", len(out.Peaks))
	}
	if out.Spacing == nil || !out.Spacing.ConsistentWithFSR {
		t.Errorf("spacing should be consistent with FSR: %+v", out.Spacing)
	}
	wantFSR := 2.99792458e8 / (2 * 0.001)
	if math.Abs(out.FSRHz-wantFSR)/wantFSR > 1e-9 {
		t.Errorf("fsr_hz = %g, want %g", out.FSRHz, wantFSR)
	}
	// The spectrum must be physically meaningful: transmission inside (0,1].
	for i, v := range out.Transmissions {
		if v <= 0 || v > 1+1e-9 {
			t.Fatalf("transmission at index %d = %g, outside (0,1]", i, v)
		}
	}
}

// TestCrossEndpointAllPass runs the cross-rule check through the API and
// requires all three rules to pass with their numeric evidence attached.
func TestCrossEndpointAllPass(t *testing.T) {
	srv := newTestServer(t)
	body := `{"length_m":0.001,"index":1.0,"reflectivity":0.9,"wavelength_min_m":6.30e-7,"wavelength_max_m":6.36e-7,"points":6001}`
	resp, err := http.Post(srv.URL+"/api/cross", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST /api/cross: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var out server.CrossResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(out.Rules) != 3 {
		t.Errorf("rules = %d, want 3", len(out.Rules))
	}
	if !out.AllPass {
		for _, r := range out.Rules {
			t.Errorf("rule %s pass=%v summary=%s", r.Rule, r.Pass, r.Summary)
		}
	}
}
