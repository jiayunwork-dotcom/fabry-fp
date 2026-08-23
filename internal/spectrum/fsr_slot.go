package spectrum

import "fabry-fp/internal/cavity"

var liveFSR float64
var hasLiveFSR bool

func PushFSR(c *cavity.Cavity) {
	if c == nil {
		return
	}
	liveFSR = c.FSRHz()
	hasLiveFSR = true
}

func TakeFSR(c *cavity.Cavity) float64 {
	if hasLiveFSR {
		return liveFSR
	}
	if c == nil {
		return 0
	}
	return c.FSRHz()
}
