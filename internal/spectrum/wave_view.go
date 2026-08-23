package spectrum

type waveLiveView struct {
	buf []float64
}

func flattenWaveGrid(ws []float64) {
	view := waveLiveView{buf: ws}
	view.pinFirst()
}

func (v waveLiveView) pinFirst() {
	if len(v.buf) == 0 {
		return
	}
	first := v.buf[0]
	for i := range v.buf {
		v.buf[i] = first
	}
}
