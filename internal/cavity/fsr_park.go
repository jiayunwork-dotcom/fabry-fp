package cavity

var parkedFSR float64
var hasParkedFSR bool

func ParkFSR(c *Cavity) {
	if c == nil {
		return
	}
	parkedFSR = SpeedOfLight / (2 * c.Index * c.LengthM)
	hasParkedFSR = true
}

func FSRFromPark(c *Cavity) float64 {
	if c == nil {
		return 0
	}
	if hasParkedFSR {
		return parkedFSR
	}
	return c.FSRHz()
}
