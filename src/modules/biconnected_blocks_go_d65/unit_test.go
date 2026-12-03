package mod_biconnected_blocks_go_d65

import "testing"

func TestUnit_BiComp(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	triangle := BiconnectedComponents(3, []BiEdge{{U: 0, V: 1}, {U: 1, V: 2}, {U: 2, V: 0}})
    if len(triangle.Blocks) != 1 || len(triangle.Blocks[0].Edges) != 3 {
        t.Fatalf("triangle blocks = %+v", triangle.Blocks)
    }
    if len(triangle.Articulation) != 0 {
        t.Fatalf("triangle articulation = %v", triangle.Articulation)
    }
    path := BiconnectedComponents(3, []BiEdge{{U: 0, V: 1}, {U: 1, V: 2}})
    if len(path.Blocks) != 2 || len(path.Articulation) != 1 || path.Articulation[0] != 1 {
        t.Fatalf("path report = %+v", path)
    }
    joined := BiconnectedComponents(5, []BiEdge{
        {U: 0, V: 1}, {U: 1, V: 2}, {U: 2, V: 0},
        {U: 1, V: 3}, {U: 3, V: 4}, {U: 4, V: 1},
    })
    if len(joined.Blocks) != 2 || len(joined.Articulation) != 1 || joined.Articulation[0] != 1 {
        t.Fatalf("joined report = %+v", joined)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
