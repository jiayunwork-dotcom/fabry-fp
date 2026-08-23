// 扫描配置：腔参数 + 波长网格的合法组合。
package spectrum

import (
	"fabry-fp/internal/cavity"
)

// ScanConfig 是完整的一次光谱扫描配置：一个合法腔加一段合法波长网格。
type ScanConfig struct {
	Cavity cavity.Cavity // 腔参数
	Grid   Grid          // 波长网格
}

// NewScanConfig 构造并校验扫描配置，非法组合返回 error。
func NewScanConfig(c cavity.Cavity, g Grid) (*ScanConfig, error) {
	cfg := &ScanConfig{Cavity: c, Grid: g}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate 校验配置：腔与网格都必须各自合法。
func (cfg *ScanConfig) Validate() error {
	if err := cfg.Cavity.Validate(); err != nil {
		return err
	}
	return cfg.Grid.Validate()
}

// ExpectedPeakCount 返回波段内预期共振峰数（浮点，非整数）。
//
// 峰在波数域等间距排布，间距为 1/(2nLcosθ)，因此波段内峰数约等于
// 波数宽度除以峰间隔。用于与实际检出峰数对照。
func (cfg *ScanConfig) ExpectedPeakCount() float64 {
	return cfg.Grid.WavenumberSpan() / cfg.Cavity.FSRWavenumber()
}
