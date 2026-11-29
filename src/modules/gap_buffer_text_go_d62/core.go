package mod_gap_buffer_text_go_d62

type GapBuffer struct {
	buf      []byte
	gapStart int
	gapEnd   int
}

func NewGapBuffer(capacity int) *GapBuffer {
	if capacity < 8 {
		capacity = 8
	}
	return &GapBuffer{buf: make([]byte, capacity), gapStart: 0, gapEnd: capacity}
}

func (g *GapBuffer) reserve(extra int) {
	if g.gapEnd-g.gapStart >= extra {
		return
	}
	textLen := g.gapStart + (len(g.buf) - g.gapEnd)
	newCap := len(g.buf) * 2
	if newCap < textLen+extra+8 {
		newCap = textLen + extra + 8
	}
	nb := make([]byte, newCap)
	copy(nb, g.buf[:g.gapStart])
	suffix := len(g.buf) - g.gapEnd
	copy(nb[newCap-suffix:], g.buf[g.gapEnd:])
	g.buf = nb
	g.gapEnd = newCap - suffix
}

func (g *GapBuffer) Insert(text string) {
	if len(text) == 0 {
		return
	}
	g.reserve(len(text))
	copy(g.buf[g.gapStart:], text)
	g.gapStart += len(text)
}

func (g *GapBuffer) DeleteBack(n int) int {
	if n < 0 {
		n = 0
	}
	if n > g.gapStart {
		n = g.gapStart
	}
	for i := g.gapStart - n; i < g.gapStart; i++ {
		g.buf[i] = 0
	}
	g.gapStart -= n
	return n
}

func (g *GapBuffer) MoveLeft(n int) int {
	if n < 0 {
		n = 0
	}
	if n > g.gapStart {
		n = g.gapStart
	}
	for i := 0; i < n; i++ {
		g.gapStart--
		g.gapEnd--
		g.buf[g.gapEnd] = g.buf[g.gapStart]
	}
	return n
}

func (g *GapBuffer) MoveRight(n int) int {
	if n < 0 {
		n = 0
	}
	after := len(g.buf) - g.gapEnd
	if n > after {
		n = after
	}
	for i := 0; i < n; i++ {
		g.buf[g.gapStart] = g.buf[g.gapEnd]
		g.gapStart++
		g.gapEnd++
	}
	return n
}

func (g *GapBuffer) Cursor() int { return g.gapStart }

func (g *GapBuffer) Len() int { return g.gapStart + (len(g.buf) - g.gapEnd) }

func (g *GapBuffer) Text() string {
	out := make([]byte, 0, g.Len())
	out = append(out, g.buf[:g.gapStart]...)
	out = append(out, g.buf[g.gapEnd:]...)
	return string(out)
}

func (g *GapBuffer) Snapshot() GapSnapshot {
	return GapSnapshot{Text: g.Text(), Cursor: g.Cursor(), Length: g.Len()}
}

var _ EditableText = (*GapBuffer)(nil)
