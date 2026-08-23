package spectrum

type scanPipe struct {
	open bool
	tags map[int]float64
}

func newScanPipe() *scanPipe {
	return &scanPipe{open: true, tags: make(map[int]float64, 4)}
}

func (p *scanPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *scanPipe) tag(i int, v float64) {
	p.tags[i] = v
}

func sealScanPipe(v float64) {
	p := newScanPipe()
	p.Close()
	p.tag(0, v)
}
