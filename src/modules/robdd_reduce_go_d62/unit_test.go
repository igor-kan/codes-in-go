package mod_robdd_reduce_go_d62

import "testing"

func TestUnit_Robdd(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	r := NewRobdd(3)
	x0 := r.Variable(0)
	x1 := r.Variable(1)
	x2 := r.Variable(2)
	all := r.And(r.And(x0, x1), x2)
	if r.SatCount(all) != 1 {
		t.Fatalf("conjunction count %d", r.SatCount(all))
	}
	if !r.Evaluate(all, []bool{true, true, true}) {
		t.Fatal("conjunction must accept the all-true assignment")
	}
	if r.Evaluate(all, []bool{true, false, true}) {
		t.Fatal("conjunction accepted a false assignment")
	}
	if r.Or(x0, r.Not(x0)) != BddTrue {
		t.Fatal("x or not x must reduce to true")
	}
	if r.And(x0, r.Not(x0)) != BddFalse {
		t.Fatal("x and not x must reduce to false")
	}
	parity := r.Xor(x0, r.Xor(x1, x2))
	if r.SatCount(parity) != 4 {
		t.Fatalf("parity count %d", r.SatCount(parity))
	}
	if r.SatCount(r.Or(x0, x1)) != 6 {
		t.Fatalf("disjunction count %d", r.SatCount(r.Or(x0, x1)))
	}
	lhs := r.And(x0, x1)
	rhs := r.Not(r.Or(r.Not(x0), r.Not(x1)))
	if lhs != rhs {
		t.Fatal("De Morgan forms must share the canonical diagram")
	}
	assign := make([]bool, 3)
	for mask := 0; mask < 8; mask++ {
		for i := 0; i < 3; i++ {
			assign[i] = mask&(1<<i) != 0
		}
		if r.Evaluate(lhs, assign) != r.Evaluate(rhs, assign) {
			t.Fatalf("De Morgan mismatch at mask %d", mask)
		}
	}
	if r.Variable(-1) != BddFalse || r.Variable(9) != BddFalse {
		t.Fatal("out-of-range variable must map to false")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
