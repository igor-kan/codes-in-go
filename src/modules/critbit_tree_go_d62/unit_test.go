package mod_critbit_tree_go_d62

import "testing"

func TestUnit_CritBit(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	tr := NewCritBitTree()
	entries := []struct {
		key string
		val int64
	}{
		{"car", 1}, {"cart", 2}, {"cat", 3}, {"dog", 4}, {"do", 5},
	}
	for _, e := range entries {
		if !tr.Put(e.key, e.val) {
			t.Fatalf("rejected valid key %q", e.key)
		}
	}
	if tr.Size() != 5 {
		t.Fatalf("unexpected size %d", tr.Size())
	}
	if v, ok := tr.Get("cart"); !ok || v != 2 {
		t.Fatalf("lookup cart = %d, %v", v, ok)
	}
	if _, ok := tr.Get("ca"); ok {
		t.Fatal("absent key reported present")
	}
	got := tr.WithPrefix("car")
	if len(got) != 2 || got[0].Key != "car" || got[1].Key != "cart" {
		t.Fatalf("unexpected prefix result %v", got)
	}
	if !tr.Put("car", 11) || tr.Size() != 5 {
		t.Fatalf("duplicate put changed size to %d", tr.Size())
	}
	if v, _ := tr.Get("car"); v != 11 {
		t.Fatalf("duplicate put kept stale value %d", v)
	}
	if len(tr.WithPrefix("ca")) != 3 {
		t.Fatalf("prefix ca must cover three keys, got %d", len(tr.WithPrefix("ca")))
	}
	if len(tr.WithPrefix("")) != 5 {
		t.Fatalf("empty prefix must cover all keys")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
