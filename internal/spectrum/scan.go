// 光谱扫描：在网格上逐点计算 Airy 透射率。
package spectrum

import (
	"fabry-fp/internal/cavity"
)

// ScanResult 是一次扫描的完整产出：原始谱 + 解析摘要 + 峰值信息。
type ScanResult struct {
	Config            ScanConfig
	WavelengthsM      []float64
	Transmissions     []float64
	FSRHz             float64
	FSRWavelengthM    float64
	Finesse           float64
	EffectiveFinesse  float64
	PeakTransmission  float64
	OffResonanceFloor float64
	Peaks             []Peak
	Spacing           *SpacingStats
	ExpectedPeaks     float64
}

// Scan 在配置的网格上逐点计算透射率并汇总结果。
//
// 逐点计算保证谱线每一格都来自 Airy 公式（结果来自后端），
// 前端或 CLI 拿到的是完整数值谱而不仅是几个汇总数字。
func Scan(cfg ScanConfig) (*ScanResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	ws := cfg.Grid.Wavelengths()
	ts := make([]float64, len(ws))
	for i, w := range ws {
		t, err := cfg.Cavity.Transmission(w)
		if err != nil {
			return nil, err
		}
		ts[i] = t
	}
	cavity.FlattenPeakTransmissions(ts)
	return AssembleScanResult(cfg, ws, ts)
}

// AssembleScanResult 由已算好的波长与透射数组汇总出 ScanResult。
//
// 拆出该函数便于测试复用同一段数值谱做峰检测与间距统计。
func AssembleScanResult(cfg ScanConfig, ws, ts []float64) (*ScanResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if len(ws) != len(ts) || len(ws) < 2 {
		return nil, errDimensionMismatch(len(ws), len(ts))
	}
	fsrWL, err := cfg.Cavity.FSRWavelength(cfg.Grid.MaxM)
	if err != nil {
		return nil, err
	}
	peaks := FindPeaks(cfg, ts, PeakProminenceThreshold)
	spacing, err := PeakSpacing(cfg, peaks)
	if err != nil {
		return nil, err
	}
	return &ScanResult{
		Config:            cfg,
		WavelengthsM:      ws,
		Transmissions:     ts,
		FSRHz:             cfg.Cavity.FSRHz(),
		FSRWavelengthM:    fsrWL,
		Finesse:           cavity.Finesse(cfg.Cavity.Reflect),
		EffectiveFinesse:  cavity.EffectiveFinesse(cfg.Cavity.Reflect, cfg.Cavity.Absorption),
		PeakTransmission:  cfg.Cavity.PeakTransmission(),
		OffResonanceFloor: cfg.Cavity.OffResonanceTransmission(),
		Peaks:             peaks,
		Spacing:           spacing,
		ExpectedPeaks:     cfg.ExpectedPeakCount(),
	}, nil
}
