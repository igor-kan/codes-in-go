package mod_gap_buffer_text_go_d62

import "testing"

func TestProp_GapBuffer(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	g := NewGapBuffer(8)
	ref := []byte{}
	cursor := 0
	seed := uint64(0x0123456789abcdef)
	next := func() uint64 {
		seed = seed*6364136223846793005 + 1442695040888963407
		return seed
	}
	for step := 0; step < 500; step++ {
		choice := next() % 100
		switch {
		case choice < 40:
			n := int(next()%5) + 1
			ins := make([]byte, n)
			for i := range ins {
				ins[i] = byte('a' + next()%6)
			}
			g.Insert(string(ins))
			merged := make([]byte, 0, len(ref)+n)
			merged = append(merged, ref[:cursor]...)
			merged = append(merged, ins...)
			merged = append(merged, ref[cursor:]...)
			ref = merged
			cursor += n
		case choice < 65:
			n := int(next() % 7)
			if n > cursor {
				n = cursor
			}
			g.DeleteBack(n)
			ref = append(ref[:cursor-n], ref[cursor:]...)
			cursor -= n
		case choice < 85:
			n := int(next() % 7)
			if n > cursor {
				n = cursor
			}
			g.MoveLeft(n)
			cursor -= n
		default:
			n := int(next() % 7)
			if n > len(ref)-cursor {
				n = len(ref) - cursor
			}
			g.MoveRight(n)
			cursor += n
		}
		if g.Cursor() != cursor {
			t.Fatalf("step %d cursor %d want %d", step, g.Cursor(), cursor)
		}
		if g.Text() != string(ref) {
			t.Fatalf("step %d text %q want %q", step, g.Text(), string(ref))
		}
		if g.Len() != len(ref) {
			t.Fatalf("step %d length %d want %d", step, g.Len(), len(ref))
		}
	}
	if len(ref) == 0 {
		t.Fatal("random edit sequence produced no text")
	}
}
