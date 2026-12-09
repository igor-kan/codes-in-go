package mod_rabin_karp_roll_go_d68

import "testing"

func TestProp_RabinKarp(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	naive := func(text string, pattern string) []int {
		found := []int{}
		if len(pattern) == 0 || len(pattern) > len(text) {
			return found
		}
		for i := 0; i+len(pattern) <= len(text); i++ {
			if text[i:i+len(pattern)] == pattern {
				found = append(found, i)
			}
		}
		return found
	}
	seed := uint64(680200)
	symbols := []byte{'a', 'b', 'c'}
	for trial := 0; trial < 120; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		n := int(seed % 40)
		text := make([]byte, n)
		for i := range text {
			seed = seed*6364136223846793005 + 1442695040888963407
			text[i] = symbols[seed%uint64(len(symbols))]
		}
		seed = seed*6364136223846793005 + 1442695040888963407
		m := int(seed % 5)
		pattern := make([]byte, m)
		for i := range pattern {
			seed = seed*6364136223846793005 + 1442695040888963407
			pattern[i] = symbols[seed%uint64(len(symbols))]
		}
		got := FindAllOccurrences(string(text), string(pattern)).Positions
		want := naive(string(text), string(pattern))
		if len(got) != len(want) {
			t.Fatalf("trial %d positions %v want %v", trial, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("trial %d position %d = %d want %d", trial, i, got[i], want[i])
			}
		}
	}
}
