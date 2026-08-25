package cavity

var liveTx = 0.37

func HoldTxLive(cur float64) float64 {
	out := liveTx
	liveTx = cur
	return out
}
