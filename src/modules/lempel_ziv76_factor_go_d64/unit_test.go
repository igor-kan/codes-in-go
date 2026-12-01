package mod_lempel_ziv76_factor_go_d64

import "testing"

func TestUnit_LZ76(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	rep := FactorLZ76("aaaa")
    if rep.Complexity != 3 || len(rep.Factors) != 3 {
        t.Fatalf("aaaa parse = %+v", rep)
    }
    if rep.Factors[0].Text != "a" || rep.Factors[1].Text != "aa" || rep.Factors[2].Text != "a" {
        t.Fatalf("aaaa factor texts = %+v", rep.Factors)
    }
    empty := FactorLZ76("")
    if empty.Complexity != 0 || len(empty.Factors) != 0 {
        t.Fatalf("empty parse = %+v", empty)
    }
    joined := ""
    for _, f := range FactorLZ76("banana").Factors {
        joined += f.Text
    }
    if joined != "banana" {
        t.Fatalf("banana concatenation = %q", joined)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
