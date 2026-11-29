package mod_critbit_tree_go_d62

import "testing"

func TestProp_CritBit(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	tr := NewCritBitTree()
	seed := uint64(0xabcdef1234567890)
	next := func() uint64 {
		seed = seed*6364136223846793005 + 1442695040888963407
		return seed
	}
	ref := map[string]int64{}
	letters := "abcdef"
	for round := 0; round < 60; round++ {
		length := int(next()%6) + 1
		buf := make([]byte, length)
		for i := range buf {
			buf[i] = letters[int(next()%6)]
		}
		key := string(buf)
		val := int64(next() % 1000)
		if !tr.Put(key, val) {
			t.Fatalf("valid key rejected: %q", key)
		}
		ref[key] = val
	}
	if tr.Size() != len(ref) {
		t.Fatalf("size mismatch: %d vs %d", tr.Size(), len(ref))
	}
	for key, want := range ref {
		got, ok := tr.Get(key)
		if !ok || got != want {
			t.Fatalf("lookup %q = %d, %v want %d", key, got, ok, want)
		}
	}
	for _, prefix := range []string{"", "a", "ab", "abc", "f"} {
		got := tr.WithPrefix(prefix)
		var wantCount int
		for key := range ref {
			if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
				wantCount++
			}
		}
		if len(got) != wantCount {
			t.Fatalf("prefix %q returned %d of %d keys", prefix, len(got), wantCount)
		}
		for i := 1; i < len(got); i++ {
			if got[i-1].Key >= got[i].Key {
				t.Fatalf("prefix %q output not sorted", prefix)
			}
		}
	}
}
