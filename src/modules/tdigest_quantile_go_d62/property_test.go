package mod_tdigest_quantile_go_d62

import "testing"

func TestProp_TDigest(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	d1 := NewTDigest(64)
	d2 := NewTDigest(64)
	seed := uint64(0x9e3779b97f4a7c15)
	next := func() uint64 {
		seed = seed*6364136223846793005 + 1442695040888963407
		return seed
	}
	for i := 0; i < 600; i++ {
		v := float64(next()%1000) / 10
		if i%2 == 0 {
			d1.Add(v)
		} else {
			d2.Add(v)
		}
	}
	d1.Merge(d2)
	if d1.Count() != 600 {
		t.Fatalf("merged count %d", d1.Count())
	}
	if d1.Min() > d1.Max() {
		t.Fatalf("bounds inverted: %f > %f", d1.Min(), d1.Max())
	}
	prev := d1.Quantile(0)
	for step := 1; step <= 40; step++ {
		v := d1.Quantile(float64(step) / 40)
		if v < prev {
			t.Fatalf("merged quantiles not monotone at %d", step)
		}
		if v < d1.Min() || v > d1.Max() {
			t.Fatalf("merged quantile outside bounds")
		}
		prev = v
	}
	if d1.Summary().Bins > 4*int(d1.compression)+20 {
		t.Fatalf("centroid count %d exceeded bound", d1.Summary().Bins)
	}
}
