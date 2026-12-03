package mod_persistent_segtree_go_d65

import "testing"

func TestUnit_PSTSeg(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	pst := NewPersistentSegTree([]int64{1, 2, 3, 4, 5})
    if got := pst.Query(0, 0, 4); got != 15 {
        t.Fatalf("base total = %d", got)
    }
    v1 := pst.Update(0, 2, 10)
    if v1 != 1 || pst.Query(1, 0, 4) != 22 {
        t.Fatalf("version one total = %d", pst.Query(1, 0, 4))
    }
    if pst.Query(0, 0, 4) != 15 || pst.Query(0, 2, 2) != 3 {
        t.Fatalf("old version mutated")
    }
    v2 := pst.Update(v1, 0, 100)
    if v2 != 2 || pst.Query(2, 0, 4) != 121 {
        t.Fatalf("version two total = %d", pst.Query(2, 0, 4))
    }
    if pst.Query(1, 0, 4) != 22 || len(pst.Roots) != 3 {
        t.Fatalf("version chain broken")
    }
    if pst.Update(0, -1, 4) != -1 || pst.Query(9, 0, 0) != 0 {
        t.Fatalf("invalid version or index must fail softly")
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
