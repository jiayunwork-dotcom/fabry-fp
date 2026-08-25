package server

type AiryRequest struct {
	LengthM      float64 `json:"length_m"`
	Index        float64 `json:"index"`
	Reflectivity float64 `json:"reflectivity"`
	Absorption   float64 `json:"absorption"`
	AngleRad     float64 `json:"angle_rad"`
	WavelengthM  float64 `json:"wavelength_m"`
}

type ScanRequest struct {
	LengthM        float64 `json:"length_m"`
	Index          float64 `json:"index"`
	Reflectivity   float64 `json:"reflectivity"`
	Absorption     float64 `json:"absorption"`
	AngleRad       float64 `json:"angle_rad"`
	WavelengthMinM float64 `json:"wavelength_min_m"`
	WavelengthMaxM float64 `json:"wavelength_max_m"`
	Points         int     `json:"points"`
}

type CrossRequest struct {
	LengthM            float64 `json:"length_m"`
	Index              float64 `json:"index"`
	Reflectivity       float64 `json:"reflectivity"`
	Absorption         float64 `json:"absorption"`
	AngleRad           float64 `json:"angle_rad"`
	WavelengthMinM     float64 `json:"wavelength_min_m"`
	WavelengthMaxM     float64 `json:"wavelength_max_m"`
	Points             int     `json:"points"`
	RaisedReflectivity float64 `json:"raised_reflectivity"`
	TiltAngleRad       float64 `json:"tilt_angle_rad"`
}

type CavityJSON struct {
	LengthM              float64 `json:"length_m"`
	Index                float64 `json:"index"`
	Reflectivity         float64 `json:"reflectivity"`
	Absorption           float64 `json:"absorption"`
	AngleRad             float64 `json:"angle_rad"`
	OpticalThicknessM    float64 `json:"optical_thickness_m"`
	EffectiveOpticalPath float64 `json:"effective_optical_path_m"`
}

type AiryResponse struct {
	Cavity             *CavityJSON `json:"cavity"`
	WavelengthM        float64     `json:"wavelength_m"`
	Transmission       float64     `json:"transmission"`
	PhaseDeltaRad      float64     `json:"phase_delta_rad"`
	DetuningRad        float64     `json:"detuning_rad"`
	NearResonance      bool        `json:"near_resonance"`
	ResonanceOrder     int         `json:"resonance_order"`
	PeakTransmission   float64     `json:"peak_transmission"`
	Finesse            float64     `json:"finesse"`
	CoefficientFinesse float64     `json:"coefficient_of_finesse"`
	FSRHz              float64     `json:"fsr_hz"`
	FSRWavelengthM     float64     `json:"fsr_wavelength_m"`
}

type ScanConfigJSON struct {
	Cavity        *CavityJSON `json:"cavity"`
	WavelengthMin float64     `json:"wavelength_min_m"`
	WavelengthMax float64     `json:"wavelength_max_m"`
	Points        int         `json:"points"`
}

type PeakJSON struct {
	WavelengthM  float64 `json:"wavelength_m"`
	Transmission float64 `json:"transmission"`
	Order        int     `json:"order"`
	FWHM         float64 `json:"fwhm_m"`
}

type SpacingJSON struct {
	Count              int     `json:"count"`
	MeanWavelengthM    float64 `json:"mean_wavelength_m"`
	MeanWavenumber     float64 `json:"mean_wavenumber"`
	ExpectedWavenumber float64 `json:"expected_wavenumber"`
	DeviationPercent   float64 `json:"deviation_percent"`
	ConsistentWithFSR  bool    `json:"consistent_with_fsr"`
}

type ScanResponse struct {
	Config            *ScanConfigJSON `json:"config"`
	WavelengthsM      []float64       `json:"wavelengths_m"`
	Transmissions     []float64       `json:"transmissions"`
	FSRHz             float64         `json:"fsr_hz"`
	FSRWavelengthM    float64         `json:"fsr_wavelength_m"`
	Finesse           float64         `json:"finesse"`
	EffectiveFinesse  float64         `json:"effective_finesse"`
	PeakTransmission  float64         `json:"peak_transmission"`
	OffResonanceFloor float64         `json:"off_resonance_floor"`
	Peaks             []PeakJSON      `json:"peaks"`
	Spacing           *SpacingJSON    `json:"spacing"`
	ExpectedPeaks     float64         `json:"expected_peaks"`
}

type CrossMetricJSON struct {
	Name   string  `json:"name"`
	Before float64 `json:"before"`
	After  float64 `json:"after"`
	Ratio  float64 `json:"ratio"`
	Expect string  `json:"expect"`
}

type CrossRuleJSON struct {
	Rule    string            `json:"rule"`
	Pass    bool              `json:"pass"`
	Summary string            `json:"summary"`
	Metrics []CrossMetricJSON `json:"metrics"`
}

type CrossResponse struct {
	AllPass bool            `json:"all_pass"`
	Rules   []CrossRuleJSON `json:"rules"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
