package mod_range_coder_arith_go_d62

const (
	acTop        = uint64(0xFFFFFFFF)
	acHalf       = uint64(0x80000000)
	acQuarter    = uint64(0x40000000)
	acThreeQuart = uint64(0xC0000000)
	acCodeBits   = 32
	acMaxTotal   = uint32(1 << 15)
)

type acBitWriter struct {
	buf  []byte
	cur  byte
	used uint8
}

func (w *acBitWriter) write(bit uint64) {
	w.cur = (w.cur << 1) | byte(bit&1)
	w.used++
	if w.used == 8 {
		w.buf = append(w.buf, w.cur)
		w.cur = 0
		w.used = 0
	}
}

func (w *acBitWriter) finish() []byte {
	if w.used > 0 {
		w.cur <<= 8 - w.used
		w.buf = append(w.buf, w.cur)
		w.cur = 0
		w.used = 0
	}
	return w.buf
}

type acBitReader struct {
	data []byte
	pos  int
	cur  byte
	left uint8
}

func (r *acBitReader) read() uint64 {
	if r.left == 0 {
		if r.pos >= len(r.data) {
			return 0
		}
		r.cur = r.data[r.pos]
		r.pos++
		r.left = 8
	}
	bit := (r.cur >> 7) & 1
	r.cur <<= 1
	r.left--
	return uint64(bit)
}

type acModel struct {
	freq  [CoderAlphabet]uint32
	total uint32
}

func newACModel() *acModel {
	m := &acModel{total: CoderAlphabet}
	for i := 0; i < CoderAlphabet; i++ {
		m.freq[i] = 1
	}
	return m
}

func (m *acModel) cumulative(sym int) (uint64, uint64, uint64) {
	var cum uint64
	for i := 0; i < sym; i++ {
		cum += uint64(m.freq[i])
	}
	return cum, uint64(m.freq[sym]), uint64(m.total)
}

func (m *acModel) update(sym int) {
	m.freq[sym]++
	m.total++
	if m.total >= acMaxTotal {
		m.total = 0
		for i := 0; i < CoderAlphabet; i++ {
			f := (m.freq[i] + 1) / 2
			if f == 0 {
				f = 1
			}
			m.freq[i] = f
			m.total += f
		}
	}
}

func (m *acModel) lookup(target uint64) (int, uint64, uint64, uint64) {
	var acc uint64
	for i := 0; i < CoderAlphabet; i++ {
		f := uint64(m.freq[i])
		if target >= acc && target < acc+f {
			return i, acc, f, uint64(m.total)
		}
		acc += f
	}
	f := uint64(m.freq[CoderEOF])
	return CoderEOF, uint64(m.total) - f, f, uint64(m.total)
}

type acEncoder struct {
	low     uint64
	high    uint64
	pending int
	out     acBitWriter
}

func (e *acEncoder) emit(bit uint64) {
	e.out.write(bit)
	for e.pending > 0 {
		e.out.write(bit ^ 1)
		e.pending--
	}
}

func (e *acEncoder) encode(cum, freq, total uint64) {
	rng := e.high - e.low + 1
	e.high = e.low + rng*(cum+freq)/total - 1
	e.low = e.low + rng*cum/total
	for {
		if e.high < acHalf {
			e.emit(0)
		} else if e.low >= acHalf {
			e.emit(1)
			e.low -= acHalf
			e.high -= acHalf
		} else if e.low >= acQuarter && e.high < acThreeQuart {
			e.pending++
			e.low -= acQuarter
			e.high -= acQuarter
		} else {
			break
		}
		e.low <<= 1
		e.high = (e.high << 1) | 1
	}
}

func (e *acEncoder) finish() []byte {
	e.pending++
	if e.low < acQuarter {
		e.emit(0)
	} else {
		e.emit(1)
	}
	return e.out.finish()
}

type acDecoder struct {
	low  uint64
	high uint64
	code uint64
	in   acBitReader
}

func newACDecoder(data []byte) *acDecoder {
	d := &acDecoder{high: acTop, in: acBitReader{data: data}}
	for i := 0; i < acCodeBits; i++ {
		d.code = (d.code << 1) | d.in.read()
	}
	return d
}

func (d *acDecoder) target(total uint64) uint64 {
	rng := d.high - d.low + 1
	return ((d.code-d.low+1)*total - 1) / rng
}

func (d *acDecoder) update(cum, freq, total uint64) {
	rng := d.high - d.low + 1
	d.high = d.low + rng*(cum+freq)/total - 1
	d.low = d.low + rng*cum/total
	for {
		if d.high < acHalf {
		} else if d.low >= acHalf {
			d.code -= acHalf
			d.low -= acHalf
			d.high -= acHalf
		} else if d.low >= acQuarter && d.high < acThreeQuart {
			d.code -= acQuarter
			d.low -= acQuarter
			d.high -= acQuarter
		} else {
			break
		}
		d.low <<= 1
		d.high = (d.high << 1) | 1
		d.code = (d.code << 1) | d.in.read()
	}
}

func EncodeRange(data []byte) []byte {
	enc := &acEncoder{high: acTop}
	m := newACModel()
	for _, b := range data {
		sym := int(b)
		cum, f, t := m.cumulative(sym)
		enc.encode(cum, f, t)
		m.update(sym)
	}
	cum, f, t := m.cumulative(CoderEOF)
	enc.encode(cum, f, t)
	return enc.finish()
}

func DecodeRange(data []byte) []byte {
	dec := newACDecoder(data)
	m := newACModel()
	var out []byte
	for steps := 0; steps < 1<<22; steps++ {
		target := dec.target(uint64(m.total))
		sym, cum, f, t := m.lookup(target)
		dec.update(cum, f, t)
		m.update(sym)
		if sym == CoderEOF {
			break
		}
		out = append(out, byte(sym))
	}
	return out
}

func (c *acCodec) Encode(data []byte) []byte { return EncodeRange(data) }

func (c *acCodec) Decode(data []byte) []byte { return DecodeRange(data) }

type acCodec struct{}

var _ ByteCodec = (*acCodec)(nil)
