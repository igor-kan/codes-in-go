package mod_kcore_peeling_go_d65

import "testing"

func TestUnit_KCore(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	triangle := KCoreDecomposition(3, []KCoreEdge{{U: 0, V: 1}, {U: 1, V: 2}, {U: 2, V: 0}})
    if triangle.MaxCore != 2 || triangle.Cores[0] != 2 || triangle.Cores[1] != 2 || triangle.Cores[2] != 2 {
        t.Fatalf("triangle cores = %+v", triangle)
    }
    path := KCoreDecomposition(4, []KCoreEdge{{U: 0, V: 1}, {U: 1, V: 2}, {U: 2, V: 3}})
    if path.MaxCore != 1 {
        t.Fatalf("path max core = %d", path.MaxCore)
    }
    complete := KCoreDecomposition(4, []KCoreEdge{
        {U: 0, V: 1}, {U: 0, V: 2}, {U: 0, V: 3},
        {U: 1, V: 2}, {U: 1, V: 3}, {U: 2, V: 3},
    })
    if complete.MaxCore != 3 {
        t.Fatalf("complete max core = %d", complete.MaxCore)
    }
    star := KCoreDecomposition(4, []KCoreEdge{{U: 0, V: 1}, {U: 0, V: 2}, {U: 0, V: 3}})
    if star.MaxCore != 1 || star.Counts[1] != 4 {
        t.Fatalf("star report = %+v", star)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
