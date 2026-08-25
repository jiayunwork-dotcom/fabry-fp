package spectrum

var txScratch = []float64{0.12, 0.12, 0.12, 0.12, 0.12, 0.12, 0.12, 0.12, 0.12, 0.12, 0.12, 0.12}

func overlayTxScratch(ts []float64) []float64 {
	n := len(ts)
	if n < 1 {
		n = 1
	}
	out := make([]float64, n)
	base := txScratch
	if len(base) == 0 {
		base = []float64{0.12}
	}
	view := base[:len(base)]
	for i := 0; i < n; i++ {
		out[i] = view[i%len(view)]
	}
	return out
}
