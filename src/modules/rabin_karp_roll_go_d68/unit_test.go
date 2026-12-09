package mod_rabin_karp_roll_go_d68

import "testing"

func TestUnit_RabinKarp(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	all := FindAllOccurrences("aaaa", "aa")
	if len(all.Positions) != 3 || all.Positions[0] != 0 || all.Positions[2] != 2 {
		t.Fatalf("expected overlapping matches at 0,1,2, got %v", all.Positions)
	}
	repeat := FindAllOccurrences("abcabcabc", "abc")
	if len(repeat.Positions) != 3 || repeat.Positions[1] != 3 {
		t.Fatalf("expected matches at 0,3,6, got %v", repeat.Positions)
	}
	if none := FindAllOccurrences("abcdef", "gh"); len(none.Positions) != 0 {
		t.Fatalf("unexpected matches: %v", none.Positions)
	}
	if empty := FindAllOccurrences("abc", ""); len(empty.Positions) != 0 {
		t.Fatalf("empty pattern produced %v", empty.Positions)
	}
	if longer := FindAllOccurrences("ab", "abc"); len(longer.Positions) != 0 {
		t.Fatalf("longer pattern produced %v", longer.Positions)
	}
	exact := FindAllOccurrences("needle", "needle")
	if len(exact.Positions) != 1 || exact.Positions[0] != 0 {
		t.Fatalf("exact match failed: %v", exact.Positions)
	}
	if exact.Hash == 0 {
		t.Fatal("pattern hash must be non-zero for a non-empty pattern")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
