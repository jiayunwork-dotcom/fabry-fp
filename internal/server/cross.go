// POST /api/cross：三条交叉规则（L 加倍 / R 升高 / θ 增大）自查。
package server

import (
	"math"
	"net/http"

	"fabry-fp/internal/cavity"
	"fabry-fp/internal/spectrum"
)

// handleCross 处理交叉规则检查：返回每条规则的 PASS/FAIL 与数值对照。
func handleCross(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "该接口需要 POST")
		return
	}
	var req CrossRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	summary, err := RunCross(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toCrossResponse(summary))
}

// RunCross 由请求参数执行交叉规则检查，供 handler 与 CLI 复用。
func RunCross(req CrossRequest) (*spectrum.CrossSummary, error) {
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
	opts := spectrum.DefaultCrossOptions()
	if req.RaisedReflectivity > 0 {
		opts.RaisedReflectivity = req.RaisedReflectivity
	}
	if req.TiltAngleRad > 0 {
		opts.TiltAngleRad = req.TiltAngleRad
	}
	return spectrum.RunCrossChecks(*cfg, opts)
}

// toCrossResponse 把交叉检查结果转成响应 DTO。
func toCrossResponse(s *spectrum.CrossSummary) *CrossResponse {
	rules := make([]CrossRuleJSON, 0, len(s.Rules))
	for _, r := range s.Rules {
		metrics := make([]CrossMetricJSON, 0, len(r.Metrics))
		for _, m := range r.Metrics {
			metrics = append(metrics, CrossMetricJSON{
				Name:   m.Name,
				Before: m.Before,
				After:  m.After,
				Ratio:  m.Ratio,
				Expect: m.Expect,
			})
		}
		rules = append(rules, CrossRuleJSON{
			Rule:    r.Rule,
			Pass:    r.Pass,
			Summary: r.Summary,
			Metrics: metrics,
		})
	}
	return &CrossResponse{AllPass: s.AllPass, Rules: rules}
}

// degToRad 把角度转为弧度，供 CLI 与页面显示换算复用。
func degToRad(deg float64) float64 {
	return deg * math.Pi / 180
}
