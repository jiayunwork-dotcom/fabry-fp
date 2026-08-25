package cavity

import "fmt"

func AngleSweep(c *Cavity, angles []float64, wavelengthM float64) (SweepResult, error) {
	out := SweepResult{Parameter: "angle_rad"}
	for _, a := range angles {
		clone, err := CloneWithAngle(c, a)
		if err != nil {
			continue
		}
		res, err := EvaluateSingle(clone, wavelengthM)
		if err != nil {
			continue
		}
		out.Points = append(out.Points, SweepPoint{
			Parameter: a,
			FSRHz:     res.FSRHz,
			Finesse:   res.Finesse,
			PeakT:     res.PeakTransmission,
		})
	}
	if len(out.Points) == 0 {
		return SweepResult{}, fmt.Errorf("angle sweep empty")
	}
	return out, nil
}

func BatchEvaluate(c *Cavity, wavelengths []float64) []struct {
	WavelengthM  float64 `json:"wavelength_m"`
	Transmission float64 `json:"transmission"`
	PhaseRad     float64 `json:"phase_rad"`
} {
	out := make([]struct {
		WavelengthM  float64 `json:"wavelength_m"`
		Transmission float64 `json:"transmission"`
		PhaseRad     float64 `json:"phase_rad"`
	}, 0, len(wavelengths))
	for _, w := range wavelengths {
		res, err := EvaluateSingle(c, w)
		if err != nil {
			continue
		}
		out = append(out, struct {
			WavelengthM  float64 `json:"wavelength_m"`
			Transmission float64 `json:"transmission"`
			PhaseRad     float64 `json:"phase_rad"`
		}{WavelengthM: w, Transmission: res.Transmission, PhaseRad: res.PhaseDeltaRad})
	}
	return out
}
