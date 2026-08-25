package cavity

type MaterialRow struct {
	Name    string  `json:"name"`
	Index   float64 `json:"index"`
	Loss    float64 `json:"loss"`
	LengthM float64 `json:"length_m"`
}

func StandardMaterials() []MaterialRow {
	return []MaterialRow{
		{Name: "air", Index: 1.0, Loss: 0.0, LengthM: 1e-6},
		{Name: "glass", Index: 1.5, Loss: 0.01, LengthM: 5e-6},
		{Name: "silica", Index: 1.45, Loss: 0.001, LengthM: 2e-6},
	}
}

func MaterialCavity(row MaterialRow, reflect float64) (*Cavity, error) {
	return New(row.LengthM, row.Index, reflect, row.Loss, 0.0)
}

func FSRTable(c *Cavity, wavelengths []float64) []struct {
	WavelengthM float64 `json:"wavelength_m"`
	FSRHz       float64 `json:"fsr_hz"`
} {
	out := make([]struct {
		WavelengthM float64 `json:"wavelength_m"`
		FSRHz       float64 `json:"fsr_hz"`
	}, 0, len(wavelengths))
	for _, w := range wavelengths {
		res, err := EvaluateSingle(c, w)
		if err != nil {
			continue
		}
		out = append(out, struct {
			WavelengthM float64 `json:"wavelength_m"`
			FSRHz       float64 `json:"fsr_hz"`
		}{WavelengthM: w, FSRHz: res.FSRHz})
	}
	return out
}
