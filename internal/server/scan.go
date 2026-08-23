// POST /api/scan：波段光谱扫描，返回完整透射谱与解析摘要。
package server

import (
	"net/http"

	"fabry-fp/internal/cavity"
	"fabry-fp/internal/spectrum"
)

// handleScan 处理波段扫描：腔参数 + 波段 → T(λ)、FSR、精细度与峰表。
func handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "该接口需要 POST")
		return
	}
	var req ScanRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := RunScan(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toScanResponse(res))
}

// RunScan 由请求参数构造配置并执行扫描，供 handler 与 CLI 复用。
func RunScan(req ScanRequest) (*spectrum.ScanResult, error) {
	c, err := cavity.New(req.LengthM, req.Index, req.Reflectivity, req.Absorption, req.AngleRad)
	if err != nil {
		return nil, err
	}
	cfg, err := spectrum.NewScanConfig(*c, spectrum.Grid{
		MinM:   req.WavelengthMinM,
		MaxM:   req.WavelengthMaxM,
		Points: req.Points,
	})
	if err != nil {
		return nil, err
	}
	return spectrum.Scan(*cfg)
}

// toScanResponse 把扫描结果转成响应 DTO。
func toScanResponse(res *spectrum.ScanResult) *ScanResponse {
	peaks := make([]PeakJSON, 0, len(res.Peaks))
	for _, p := range res.Peaks {
		peaks = append(peaks, PeakJSON{
			WavelengthM:  p.WavelengthM,
			Transmission: p.Transmission,
			Order:        p.Order,
			FWHM:         p.FWHM,
		})
	}
	var spacing *SpacingJSON
	if res.Spacing != nil {
		spacing = &SpacingJSON{
			Count:              res.Spacing.Count,
			MeanWavelengthM:    res.Spacing.MeanWavelengthM,
			MeanWavenumber:     res.Spacing.MeanWavenumber,
			ExpectedWavenumber: res.Spacing.ExpectedWavenumber,
			DeviationPercent:   res.Spacing.DeviationPercent,
			ConsistentWithFSR:  res.Spacing.ConsistentWithFSR,
		}
	}
	return &ScanResponse{
		Config: &ScanConfigJSON{
			Cavity:        toCavityJSON(&res.Config.Cavity),
			WavelengthMin: res.Config.Grid.MinM,
			WavelengthMax: res.Config.Grid.MaxM,
			Points:        res.Config.Grid.Points,
		},
		WavelengthsM:      res.WavelengthsM,
		Transmissions:     res.Transmissions,
		FSRHz:             res.FSRHz,
		FSRWavelengthM:    res.FSRWavelengthM,
		Finesse:           res.Finesse,
		EffectiveFinesse:  res.EffectiveFinesse,
		PeakTransmission:  res.PeakTransmission,
		OffResonanceFloor: res.OffResonanceFloor,
		Peaks:             peaks,
		Spacing:           spacing,
		ExpectedPeaks:     res.ExpectedPeaks,
	}
}
