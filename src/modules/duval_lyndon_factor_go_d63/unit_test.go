package mod_duval_lyndon_factor_go_d63

import "testing"

func TestUnit_Duval(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	cases := map[string][]string{
		"banana": {"b", "an", "an", "a"},
		"abab":   {"ab", "ab"},
		"aaaa":   {"a", "a", "a", "a"},
		"cba":    {"c", "b", "a"},
	}
	for input, want := range cases {
		factors := LyndonFactorize(input)
		if len(factors) != len(want) {
			t.Fatalf("%q factors = %v", input, factors)
		}
		for i := range want {
			if factors[i].Word != want[i] {
				t.Fatalf("%q factor %d = %q want %q", input, i, factors[i].Word, want[i])
			}
		}
	}
	if got := LyndonFactorize(""); len(got) != 0 {
		t.Fatalf("empty input produced %v", got)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
