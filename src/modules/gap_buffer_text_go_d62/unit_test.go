package mod_gap_buffer_text_go_d62

import "testing"

func TestUnit_GapBuffer(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	g := NewGapBuffer(4)
	g.Insert("hello")
	if g.Cursor() != 5 || g.Len() != 5 || g.Text() != "hello" {
		t.Fatalf("initial state %+v", g.Snapshot())
	}
	if moved := g.MoveLeft(2); moved != 2 || g.Cursor() != 3 {
		t.Fatalf("move left: %d cursor %d", moved, g.Cursor())
	}
	g.Insert("LL")
	if g.Text() != "helLLlo" || g.Cursor() != 5 {
		t.Fatalf("insert at cursor produced %q cursor %d", g.Text(), g.Cursor())
	}
	if deleted := g.DeleteBack(3); deleted != 3 || g.Text() != "helo" || g.Cursor() != 2 {
		t.Fatalf("delete produced %q cursor %d", g.Text(), g.Cursor())
	}
	g.MoveRight(1)
	if g.Text() != "helo" || g.Cursor() != 3 {
		t.Fatalf("move right changed text or cursor: %q %d", g.Text(), g.Cursor())
	}
	g.MoveLeft(100)
	if g.Cursor() != 0 || g.Text() != "helo" {
		t.Fatalf("clamped move left: %q %d", g.Text(), g.Cursor())
	}
	g.Insert("AB")
	if g.Text() != "ABhelo" {
		t.Fatalf("insert at start produced %q", g.Text())
	}
	if g.DeleteBack(0) != 0 || g.DeleteBack(100) != 2 {
		t.Fatal("delete clamping failed")
	}
	if g.Text() != "helo" || g.Cursor() != 0 {
		t.Fatalf("over-delete produced %q cursor %d", g.Text(), g.Cursor())
	}
	g.MoveRight(100)
	if g.Cursor() != g.Len() || g.Text() != "helo" {
		t.Fatalf("clamped move right: %q %d", g.Text(), g.Cursor())
	}
	g.Insert("!")
	if g.Text() != "helo!" {
		t.Fatalf("append produced %q", g.Text())
	}
	empty := NewGapBuffer(1)
	if empty.Text() != "" || empty.Len() != 0 || empty.DeleteBack(5) != 0 {
		t.Fatal("empty buffer invariants broken")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
