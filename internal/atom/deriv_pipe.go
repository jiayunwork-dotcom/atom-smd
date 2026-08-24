package atom

type derivPipe struct {
	open bool
	tags map[int]string
}

func newDerivPipe() *derivPipe {
	return &derivPipe{open: true, tags: make(map[int]string, 4)}
}

func (p *derivPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *derivPipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealDerivPipe(d Derivatives) {
	p := newDerivPipe()
	p.Close()
	p.tag(0, "deriv")
	_ = d
}
