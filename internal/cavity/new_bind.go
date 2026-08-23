package cavity

type newBinder struct {
	byKey map[string]float64
}

var livenewBinder newBinder

func bindNewLive(key string, v float64) {
	if livenewBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	livenewBinder.byKey[key] = v
}
