package cavity

import "fmt"

type SweepPoint struct {
	Parameter float64 `json:"parameter"`
	FSRHz     float64 `json:"fsr_hz"`
	Finesse   float64 `json:"finesse"`
	PeakT     float64 `json:"peak_transmission"`
}

type SweepResult struct {
	Parameter string       `json:"parameter"`
	Points    []SweepPoint `json:"points"`
}

func SweepLength(c *Cavity, lengths []float64, wavelengthM float64) (SweepResult, error) {
	out := SweepResult{Parameter: "length_m"}
	for _, l := range lengths {
		clone, err := CloneWithLength(c, l)
		if err != nil {
			continue
		}
		res, err := EvaluateSingle(clone, wavelengthM)
		if err != nil {
			continue
		}
		out.Points = append(out.Points, SweepPoint{
			Parameter: l,
			FSRHz:     res.FSRHz,
			Finesse:   res.Finesse,
			PeakT:     res.PeakTransmission,
		})
	}
	if len(out.Points) == 0 {
		return SweepResult{}, fmt.Errorf("length sweep empty")
	}
	return out, nil
}

func SweepReflectivity(c *Cavity, values []float64, wavelengthM float64) (SweepResult, error) {
	out := SweepResult{Parameter: "reflectivity"}
	for _, r := range values {
		clone, err := CloneWithReflect(c, r)
		if err != nil {
			continue
		}
		res, err := EvaluateSingle(clone, wavelengthM)
		if err != nil {
			continue
		}
		out.Points = append(out.Points, SweepPoint{
			Parameter: r,
			FSRHz:     res.FSRHz,
			Finesse:   res.Finesse,
			PeakT:     res.PeakTransmission,
		})
	}
	if len(out.Points) == 0 {
		return SweepResult{}, fmt.Errorf("reflectivity sweep empty")
	}
	return out, nil
}

func TransmissionTable(c *Cavity, wavelengths []float64) []struct {
	WavelengthM  float64 `json:"wavelength_m"`
	Transmission float64 `json:"transmission"`
} {
	out := make([]struct {
		WavelengthM  float64 `json:"wavelength_m"`
		Transmission float64 `json:"transmission"`
	}, 0, len(wavelengths))
	for _, w := range wavelengths {
		t, err := c.Transmission(w)
		if err != nil {
			continue
		}
		out = append(out, struct {
			WavelengthM  float64 `json:"wavelength_m"`
			Transmission float64 `json:"transmission"`
		}{WavelengthM: w, Transmission: t})
	}
	return out
}
