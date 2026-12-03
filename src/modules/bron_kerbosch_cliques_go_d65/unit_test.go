package mod_bron_kerbosch_cliques_go_d65

import "testing"

func TestUnit_BKClique(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	triangle := MaximalCliques(4, []BKEdge{{U: 0, V: 1}, {U: 1, V: 2}, {U: 2, V: 0}})
    if triangle.Count != 2 || triangle.MaxSize != 3 {
        t.Fatalf("triangle report = %+v", triangle)
    }
    square := MaximalCliques(4, []BKEdge{{U: 0, V: 1}, {U: 1, V: 2}, {U: 2, V: 3}, {U: 3, V: 0}})
    if square.Count != 4 || square.MaxSize != 2 {
        t.Fatalf("square report = %+v", square)
    }
    complete := MaximalCliques(4, []BKEdge{
        {U: 0, V: 1}, {U: 0, V: 2}, {U: 0, V: 3},
        {U: 1, V: 2}, {U: 1, V: 3}, {U: 2, V: 3},
    })
    if complete.Count != 1 || complete.MaxSize != 4 {
        t.Fatalf("complete report = %+v", complete)
    }
    empty := MaximalCliques(3, nil)
    if empty.Count != 3 || empty.MaxSize != 1 {
        t.Fatalf("empty report = %+v", empty)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
