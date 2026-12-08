package mod_triangle_count_go_d67

import "testing"

func TestUnit_Triangle(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	report := CountTriangles(4, []GraphEdge{
		{U: 0, V: 1}, {U: 0, V: 2}, {U: 0, V: 3},
		{U: 1, V: 2}, {U: 1, V: 3}, {U: 2, V: 3},
	})
	if report.Total != 4 {
		t.Fatalf("complete graph K4 triangles = %d want 4", report.Total)
	}
	for i := 0; i < 4; i++ {
		if report.PerNode[i] != 3 {
			t.Fatalf("K4 per node %d = %d want 3", i, report.PerNode[i])
		}
	}
	tri := CountTriangles(3, []GraphEdge{{U: 0, V: 1}, {U: 1, V: 2}, {U: 0, V: 2}})
	if tri.Total != 1 {
		t.Fatalf("single triangle = %d want 1", tri.Total)
	}
	path := CountTriangles(3, []GraphEdge{{U: 0, V: 1}, {U: 1, V: 2}})
	if path.Total != 0 {
		t.Fatalf("path triangles = %d want 0", path.Total)
	}
	noisy := CountTriangles(3, []GraphEdge{
		{U: 0, V: 1}, {U: 1, V: 0}, {U: 1, V: 2}, {U: 2, V: 2}, {U: 2, V: 0},
	})
	if noisy.Total != 1 {
		t.Fatalf("duplicate and self loop triangles = %d want 1", noisy.Total)
	}
	if empty := CountTriangles(0, nil); empty.Total != 0 || len(empty.PerNode) != 0 {
		t.Fatalf("empty graph report = %+v", empty)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
