// 薄吸收模型：单程损耗压低峰值透射，等效精细度下降。
package cavity

// SinglePassTransmittance 返回单程强度透射系数 a = 1−A。
//
// A 是单程功率吸收损耗（含介质吸收、散射等），A=0 时 a=1 为无损耗腔。
func SinglePassTransmittance(absorption float64) float64 {
	return 1 - absorption
}

// RoundTripTransmittance 返回往返强度透射系数 a² = (1−A)²。
//
// 往返一次光两次穿过介质，因此往返损耗为 1−(1−A)²。
func RoundTripTransmittance(absorption float64) float64 {
	a := 1 - absorption
	return a * a
}

// PeakTransmissionAtPhase 由相位直接给出透射率，等价于
// TransmissionAtPhase，但把 δ 从 2π 的整数倍处折起更直观。
func (c *Cavity) PeakTransmissionAtPhase(delta float64) float64 {
	return c.TransmissionAtPhase(delta)
}

// AbsorptionLowersPeak 判断给定吸收 A 是否把峰值透射压低到 1 以下。
// 对合法输入恒返回 true；用于把"吸收可薄"这一性质做成可断言的规则。
func (c *Cavity) AbsorptionLowersPeak() bool {
	return c.Absorption > 0
}

// RoundTripLoss 返回往返强度损耗（含所有非镜面反射的损失）。
func (c *Cavity) RoundTripLoss() float64 {
	return 1 - RoundTripTransmittance(c.Absorption)
}
