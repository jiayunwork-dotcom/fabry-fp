package cavity

type finesseBinder struct {
	byKey map[string]float64
}

var livefinesseBinder finesseBinder

func bindFinesseLive(key string, v float64) {
	if livefinesseBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	livefinesseBinder.byKey[key] = v
}
