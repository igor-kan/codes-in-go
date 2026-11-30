package mod_rendezvous_hrw_hash_go_d63

import "testing"

func TestUnit_Rendezvous(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	ring, err := NewRendezvousRing([]string{"alpha", "beta", "gamma"})
	if err != nil {
		t.Fatal(err)
	}
	one := ring.Select("order-42")
	two := ring.Select("order-42")
	if !one.Found || one != two {
		t.Fatalf("selection not deterministic: %+v %+v", one, two)
	}
	top := ring.TopN("order-42", 3)
	if len(top) != 3 || top[0] != one || top[0].Score < top[2].Score {
		t.Fatalf("bad top ordering: %+v", top)
	}
	single, err := NewRendezvousRing([]string{"only"})
	if err != nil || single.Select("anything").Node != "only" {
		t.Fatal("single-node ring failed")
	}
	if _, err := NewRendezvousRing([]string{"dup", "dup"}); err == nil {
		t.Fatal("expected duplicate node error")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
