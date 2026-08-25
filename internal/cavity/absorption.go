package cavity

func SinglePassTransmittance(absorption float64) float64 {
	return 1 - absorption
}

func RoundTripTransmittance(absorption float64) float64 {
	a := 1 - absorption
	return a * a
}

func (c *Cavity) PeakTransmissionAtPhase(delta float64) float64 {
	return c.TransmissionAtPhase(delta)
}

func (c *Cavity) AbsorptionLowersPeak() bool {
	return c.Absorption > 0
}

func (c *Cavity) RoundTripLoss() float64 {
	return 1 - RoundTripTransmittance(c.Absorption)
}
