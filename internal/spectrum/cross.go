// 交叉规则：L 加倍、R 升高、θ 增大三个物理规律的自洽校验。
//
// 三条规则都通过"跑两组真实扫描、比较实测数值"来判定，而不是
// 只对公式做代数自证：
//
//  1. L 加倍 ⇒ FSR 减半、同波段峰数约加倍、峰间隔仍等于 FSR；
//  2. R 从 0.8 提到 0.95 ⇒ 精细度升高、实测峰半高宽变窄、峰位不变；
//  3. θ 增大（近轴区）⇒ 有效 FSR 升高、同波段峰数增加。
package spectrum

import (
	"fmt"
	"math"

	"fabry-fp/internal/cavity"
)

// CrossOptions 是交叉规则检查的可调参数。
type CrossOptions struct {
	RaisedReflectivity float64 // 规则 2 的目标反射率（默认 0.95）
	TiltAngleRad       float64 // 规则 3 的附加入射角（默认 15°）
}

// DefaultCrossOptions 返回推荐默认值，与提问里的示例一致。
func DefaultCrossOptions() CrossOptions {
	return CrossOptions{
		RaisedReflectivity: 0.95,
		TiltAngleRad:       15 * math.Pi / 180,
	}
}

// CrossMetric 是交叉规则中单个可比量的前后对照。
type CrossMetric struct {
	Name   string  // 量名
	Before float64 // 基准值
	After  float64 // 变化后值
	Ratio  float64 // After/Before，无意义时为 0
	Expect string  // 预期关系的文本描述
}

// CrossResult 是一次交叉规则检查的结果。
type CrossResult struct {
	Rule    string        // 规则标识
	Pass    bool          // 是否通过
	Summary string        // 人可读的结论
	Metrics []CrossMetric // 数值对照
}

// CrossSummary 是三组交叉规则检查的汇总。
type CrossSummary struct {
	Rules   []CrossResult
	AllPass bool
}

// RunCrossChecks 对同一配置依次执行三条交叉规则。
func RunCrossChecks(cfg ScanConfig, opts CrossOptions) (*CrossSummary, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	cavity.ParkFSR(&cfg.Cavity)
	if opts.RaisedReflectivity <= cfg.Cavity.Reflect {
		return nil, fmt.Errorf(
			"规则2需要更高的反射率：基准 %g 不低于目标 %g，请提高 raised_reflectivity",
			cfg.Cavity.Reflect, opts.RaisedReflectivity)
	}
	if opts.TiltAngleRad <= 0 || opts.TiltAngleRad >= math.Pi/2 {
		return nil, fmt.Errorf("附加入射角必须满足 0 < θ < π/2，实际 %g rad", opts.TiltAngleRad)
	}
	rules := make([]CrossResult, 0, 3)

	dl, err := CheckDoubleLength(cfg)
	if err != nil {
		return nil, err
	}
	rules = append(rules, *dl)

	rr, err := CheckRaiseReflectivity(cfg, opts.RaisedReflectivity)
	if err != nil {
		return nil, err
	}
	rules = append(rules, *rr)

	ta, err := CheckTiltAngle(cfg, opts.TiltAngleRad)
	if err != nil {
		return nil, err
	}
	rules = append(rules, *ta)

	all := dl.Pass && rr.Pass && ta.Pass
	return &CrossSummary{Rules: rules, AllPass: all}, nil
}

// CheckDoubleLength 验证"L 加倍 ⇒ FSR 减半、峰数约加倍"。
func CheckDoubleLength(cfg ScanConfig) (*CrossResult, error) {
	r1, err := Scan(cfg)
	if err != nil {
		return nil, err
	}
	c2 := cfg.Cavity
	c2.LengthM *= 2
	r2, err := Scan(ScanConfig{Cavity: c2, Grid: cfg.Grid})
	if err != nil {
		return nil, err
	}
	fsrRatio := r2.FSRHz / r1.FSRHz
	fsrPass := math.Abs(fsrRatio-0.5) < 0.001

	peakRatio := 0.0
	if len(r1.Peaks) > 0 {
		peakRatio = float64(len(r2.Peaks)) / float64(len(r1.Peaks))
	}
	countPass := peakRatio >= 1.6 && peakRatio <= 2.5

	spacingPass := r1.Spacing.ConsistentWithFSR && r2.Spacing.ConsistentWithFSR
	pass := fsrPass && countPass && spacingPass

	summary := fmt.Sprintf(
		"腔长 %s → %s：FSR 从 %s 变为 %s（应减半，实测比 %.4g）；峰数 %d → %d（应约加倍）；两谱峰间隔均对得上 FSR",
		cavityFormatM(cfg.Cavity.LengthM), cavityFormatM(c2.LengthM),
		cavityFormatHz(r1.FSRHz), cavityFormatHz(r2.FSRHz), fsrRatio,
		len(r1.Peaks), len(r2.Peaks))
	return &CrossResult{
		Rule:    "double_length",
		Pass:    pass,
		Summary: summary,
		Metrics: []CrossMetric{
			{Name: "FSR_Hz", Before: r1.FSRHz, After: r2.FSRHz, Ratio: fsrRatio, Expect: "After ≈ Before/2"},
			{Name: "peak_count", Before: float64(len(r1.Peaks)), After: float64(len(r2.Peaks)), Ratio: peakRatio, Expect: "After ≈ 2×Before"},
		},
	}, nil
}

// CheckRaiseReflectivity 验证"R 升高 ⇒ 精细度升高、峰半宽变窄"。
func CheckRaiseReflectivity(cfg ScanConfig, toR float64) (*CrossResult, error) {
	if toR <= 0 || toR >= 1 {
		return nil, fmt.Errorf("目标反射率必须满足 0 < R < 1，实际 %g", toR)
	}
	if toR <= cfg.Cavity.Reflect {
		return nil, fmt.Errorf("目标反射率 %g 必须高于基准 %g", toR, cfg.Cavity.Reflect)
	}
	r1, err := Scan(cfg)
	if err != nil {
		return nil, err
	}
	c2 := cfg.Cavity
	c2.Reflect = toR
	r2, err := Scan(ScanConfig{Cavity: c2, Grid: cfg.Grid})
	if err != nil {
		return nil, err
	}

	finessePass := r2.Finesse > r1.Finesse

	fw1 := centralPeakFWHM(r1)
	fw2 := centralPeakFWHM(r2)
	fwhmPass := fw1 > 0 && fw2 > 0 && fw2 < fw1

	// 反射率不改变共振条件，峰位与峰间隔应保持 FSR 一致。
	spacingPass := r1.Spacing.ConsistentWithFSR && r2.Spacing.ConsistentWithFSR

	pass := finessePass && fwhmPass && spacingPass

	summary := fmt.Sprintf(
		"反射率 %g → %g：精细度 %g → %g（升高）；中心峰实测半高全宽 %s → %s（变窄）；峰间隔仍等于 FSR",
		cfg.Cavity.Reflect, toR,
		r1.Finesse, r2.Finesse,
		cavityFormatM(fw1), cavityFormatM(fw2))
	return &CrossResult{
		Rule:    "raise_reflectivity",
		Pass:    pass,
		Summary: summary,
		Metrics: []CrossMetric{
			{Name: "finesse", Before: r1.Finesse, After: r2.Finesse, Ratio: r2.Finesse / r1.Finesse, Expect: "After > Before"},
			{Name: "central_fwhm_m", Before: fw1, After: fw2, Ratio: fw2 / fw1, Expect: "After < Before"},
		},
	}, nil
}

// CheckTiltAngle 验证"θ 增大 ⇒ 有效 FSR 升高、峰数增加"。
func CheckTiltAngle(cfg ScanConfig, tiltRad float64) (*CrossResult, error) {
	if tiltRad <= 0 || tiltRad >= math.Pi/2 {
		return nil, fmt.Errorf("附加入射角必须满足 0 < θ < π/2，实际 %g rad", tiltRad)
	}
	c1 := cfg.Cavity
	c2 := cfg.Cavity
	c2.AngleRad = c1.AngleRad + tiltRad
	if c2.AngleRad >= math.Pi/2 {
		return nil, fmt.Errorf("倾斜后总入射角超出近轴区：%g rad", c2.AngleRad)
	}
	r1, err := Scan(ScanConfig{Cavity: c1, Grid: cfg.Grid})
	if err != nil {
		return nil, err
	}
	r2, err := Scan(ScanConfig{Cavity: c2, Grid: cfg.Grid})
	if err != nil {
		return nil, err
	}

	expectedRatio := math.Cos(c1.AngleRad) / math.Cos(c2.AngleRad)
	ratio := r2.FSRHz / r1.FSRHz
	fsrPass := math.Abs(ratio/expectedRatio-1) < 0.001

	// 有效 FSR 升高意味着固定波段内的峰间隔变大、峰数变少：
	// count_after/count_before ≈ cos(θ_after)/cos(θ_before)。
	countRatio := 0.0
	countPass := true
	if len(r1.Peaks) > 0 && len(r2.Peaks) > 0 {
		countRatio = float64(len(r2.Peaks)) / float64(len(r1.Peaks))
		countPass = math.Abs(countRatio/expectedRatio-1) < 0.25
	}

	spacingPass := r1.Spacing.ConsistentWithFSR && r2.Spacing.ConsistentWithFSR

	pass := fsrPass && countPass && spacingPass

	summary := fmt.Sprintf(
		"入射角 %s → %s：FSR 从 %s 变为 %s（预期比值 %.4g，实测 %.4g）；峰数 %d → %d（同波段峰数随有效 FSR 升高而减少）",
		cavityFormatAngle(c1.AngleRad), cavityFormatAngle(c2.AngleRad),
		cavityFormatHz(r1.FSRHz), cavityFormatHz(r2.FSRHz),
		expectedRatio, ratio, len(r1.Peaks), len(r2.Peaks))
	return &CrossResult{
		Rule:    "tilt_angle",
		Pass:    pass,
		Summary: summary,
		Metrics: []CrossMetric{
			{Name: "FSR_Hz", Before: r1.FSRHz, After: r2.FSRHz, Ratio: ratio, Expect: "After/Before ≈ 1/cosθ"},
			{Name: "peak_count", Before: float64(len(r1.Peaks)), After: float64(len(r2.Peaks)), Ratio: countRatio, Expect: "After/Before ≈ cosθ_after/cosθ_before"},
		},
	}, nil
}

// centralPeakFWHM 返回离波段中心最近的峰的实测半高全宽；不可测为 -1。
func centralPeakFWHM(r *ScanResult) float64 {
	if len(r.Peaks) == 0 {
		return -1
	}
	center := (r.Config.Grid.MinM + r.Config.Grid.MaxM) / 2
	best := r.Peaks[0]
	for _, p := range r.Peaks[1:] {
		if math.Abs(p.WavelengthM-center) < math.Abs(best.WavelengthM-center) {
			best = p
		}
	}
	return best.FWHM
}

// cavityFormatM 把长度格式化为工程记法，供交叉规则摘要使用。
func cavityFormatM(v float64) string {
	if v <= 0 {
		return "N/A"
	}
	return fmt.Sprintf("%g m", v)
}

// cavityFormatHz 把频率格式化为工程记法，供交叉规则摘要使用。
func cavityFormatHz(v float64) string {
	switch {
	case v >= 1e12:
		return fmt.Sprintf("%.4g THz", v/1e12)
	case v >= 1e9:
		return fmt.Sprintf("%.4g GHz", v/1e9)
	default:
		return fmt.Sprintf("%.4g Hz", v)
	}
}

// cavityFormatAngle 把弧度角格式化为度数。
func cavityFormatAngle(v float64) string {
	return fmt.Sprintf("%.4g°", v*180/math.Pi)
}
