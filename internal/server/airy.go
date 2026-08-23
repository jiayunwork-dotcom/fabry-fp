// POST /api/airy：单波长 Airy 核算。
package server

import (
	"net/http"

	"fabry-fp/internal/cavity"
)

// handleAiry 处理单波长核算：腔参数 + 波长 → T、δ、近共振判定等。
func handleAiry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "该接口需要 POST")
		return
	}
	var req AiryRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := cavity.New(req.LengthM, req.Index, req.Reflectivity, req.Absorption, req.AngleRad)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := cavity.EvaluateSingle(c, req.WavelengthM)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toAiryResponse(res))
}

// toAiryResponse 把内核结果转成响应 DTO。
func toAiryResponse(res *cavity.SingleResult) *AiryResponse {
	return &AiryResponse{
		Cavity:             toCavityJSON(res.Cavity),
		WavelengthM:        res.WavelengthM,
		Transmission:       res.Transmission,
		PhaseDeltaRad:      res.PhaseDeltaRad,
		DetuningRad:        res.DetuningRad,
		NearResonance:      res.NearResonance,
		ResonanceOrder:     res.ResonanceOrder,
		PeakTransmission:   res.PeakTransmission,
		Finesse:            res.Finesse,
		CoefficientFinesse: cavity.CoefficientOfFinesse(res.Cavity.Reflect),
		FSRHz:              res.FSRHz,
		FSRWavelengthM:     res.FSRWavelengthM,
	}
}

// toCavityJSON 回显腔参数与派生光学量。
func toCavityJSON(c *cavity.Cavity) *CavityJSON {
	return &CavityJSON{
		LengthM:              c.LengthM,
		Index:                c.Index,
		Reflectivity:         c.Reflect,
		Absorption:           c.Absorption,
		AngleRad:             c.AngleRad,
		OpticalThicknessM:    c.OpticalThickness(),
		EffectiveOpticalPath: c.EffectiveOpticalPath(),
	}
}
