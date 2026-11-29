package mod_tdigest_quantile_go_d62

import "testing"

func TestUnit_TDigest(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	d := NewTDigest(100)
	for i := 1; i <= 1000; i++ {
		d.Add(float64(i))
	}
	if d.Count() != 1000 || d.Min() != 1 || d.Max() != 1000 {
		t.Fatalf("unexpected digest summary %+v", d.Summary())
	}
	median := d.Quantile(0.5)
	if median < 475 || median > 526 {
		t.Fatalf("median %f outside tolerance", median)
	}
	prev := d.Quantile(0)
	for step := 1; step <= 20; step++ {
		v := d.Quantile(float64(step) / 20)
		if v < prev {
			t.Fatalf("quantiles not monotone at step %d: %f < %f", step, v, prev)
		}
		if v < d.Min() || v > d.Max() {
			t.Fatalf("quantile %f escaped [%f, %f]", v, d.Min(), d.Max())
		}
		prev = v
	}
	if d.Quantile(0) != 1 || d.Quantile(1) != 1000 {
		t.Fatal("extreme quantiles must equal observed extremes")
	}
	if empty := NewTDigest(50).Quantile(0.5); empty == empty {
		t.Fatal("empty digest quantile must be NaN")
	}
	single := NewTDigest(50)
	for i := 0; i < 25; i++ {
		single.Add(7)
	}
	for step := 1; step < 10; step++ {
		if single.Quantile(float64(step)/10) != 7 {
			t.Fatalf("constant digest quantile drifted")
		}
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
