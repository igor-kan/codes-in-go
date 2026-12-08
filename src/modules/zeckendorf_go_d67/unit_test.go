package mod_zeckendorf_go_d67

import "testing"

func TestUnit_Zeckendorf(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	form := ZeckendorfRepresent(0)
	if len(form.Indices) != 0 || form.Total != 0 {
		t.Fatalf("zero form = %+v", form)
	}
	one := ZeckendorfRepresent(1)
	if len(one.Indices) != 1 || one.Indices[0] != 0 || one.Total != 1 {
		t.Fatalf("one form = %+v", one)
	}
	ten := ZeckendorfRepresent(10)
	if ten.Total != 10 {
		t.Fatalf("ten total = %d", ten.Total)
	}
	if len(ten.Indices) != 2 || ten.Indices[0] != 1 || ten.Indices[1] != 4 {
		t.Fatalf("ten indices = %v", ten.Indices)
	}
	hundred := ZeckendorfRepresent(100)
	if hundred.Total != 100 {
		t.Fatalf("hundred total = %d", hundred.Total)
	}
	fib := FibonacciTable(100)
	var sum int64
	prev := -2
	for _, idx := range hundred.Indices {
		if idx < 0 || idx >= len(fib) {
			t.Fatalf("index %d out of range", idx)
		}
		if idx-prev < 2 {
			t.Fatalf("consecutive indices %d and %d", prev, idx)
		}
		prev = idx
		sum += fib[idx]
	}
	if sum != 100 {
		t.Fatalf("hundred reconstruction = %d want 100", sum)
	}
	if neg := ZeckendorfRepresent(-7); len(neg.Indices) != 0 || neg.Total != 0 {
		t.Fatalf("negative form = %+v", neg)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
