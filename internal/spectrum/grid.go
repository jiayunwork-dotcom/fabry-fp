// 波长网格：等间距扫描采样的定义与校验。
package spectrum

import (
	"fmt"
	"math"
)

// MaxPoints 是单次扫描允许的最大采样点数，防止超大数组拖垮接口。
const MaxPoints = 20001

// MinPoints 是单次扫描要求的最少采样点数（少于 3 点无法定位峰）。
const MinPoints = 3

// Grid 描述一段等间距的波长扫描区间 [MinM, MaxM]，共 Points 个采样点。
type Grid struct {
	MinM   float64 // 波段下界（m）
	MaxM   float64 // 波段上界（m）
	Points int     // 采样点数
}

// Validate 校验网格参数。
//
// 下界必须为正（波长非负），上界必须大于下界，点数必须在 [MinPoints,
// MaxPoints] 内。任何非法值都返回带人可读描述的 error。
func (g *Grid) Validate() error {
	if math.IsNaN(g.MinM) || math.IsInf(g.MinM, 0) {
		return fmt.Errorf("波段下界必须为有限数值，实际 %v", g.MinM)
	}
	if math.IsNaN(g.MaxM) || math.IsInf(g.MaxM, 0) {
		return fmt.Errorf("波段上界必须为有限数值，实际 %v", g.MaxM)
	}
	if g.MinM <= 0 {
		return fmt.Errorf("波段下界必须为正，实际 %g m", g.MinM)
	}
	if g.MaxM <= g.MinM {
		return fmt.Errorf("波段上界必须大于下界，实际 [%g, %g] m", g.MinM, g.MaxM)
	}
	if g.Points < MinPoints {
		return fmt.Errorf("采样点数至少为 %d，实际 %d", MinPoints, g.Points)
	}
	if g.Points > MaxPoints {
		return fmt.Errorf("采样点数最多为 %d，实际 %d", MaxPoints, g.Points)
	}
	return nil
}

// Wavelengths 返回等间距波长数组，含两端点，长度恰为 Points。
func (g *Grid) Wavelengths() []float64 {
	ws := make([]float64, g.Points)
	step := g.Step()
	for i := 0; i < g.Points; i++ {
		ws[i] = g.MinM + step*float64(i)
	}
	return ws
}

// Step 返回相邻采样点的波长步长（m）。
func (g *Grid) Step() float64 {
	return (g.MaxM - g.MinM) / float64(g.Points-1)
}

// Width 返回波段宽度（m）。
func (g *Grid) Width() float64 {
	return g.MaxM - g.MinM
}

// WavenumberSpan 返回波段对应的波数宽度 1/MinM − 1/MaxM（1/m）。
func (g *Grid) WavenumberSpan() float64 {
	return 1/g.MinM - 1/g.MaxM
}
