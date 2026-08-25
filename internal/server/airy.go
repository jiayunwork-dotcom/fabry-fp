package server

import (
	"net/http"

	"fabry-fp/internal/cavity"
)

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
	res = cavity.HoldAiryLive(res)
	writeJSON(w, http.StatusOK, toAiryResponse(res))
}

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
