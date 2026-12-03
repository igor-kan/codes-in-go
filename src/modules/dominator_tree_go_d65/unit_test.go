package mod_dominator_tree_go_d65

import "testing"

func TestUnit_DomTree(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	info := Dominators(4, []DomEdge{{From: 0, To: 1}, {From: 0, To: 2}, {From: 1, To: 3}, {From: 2, To: 3}})
    if info.Idoms[1] != 0 || info.Idoms[2] != 0 || info.Idoms[3] != 0 {
        t.Fatalf("diamond idoms = %v", info.Idoms)
    }
    chain := Dominators(4, []DomEdge{{From: 0, To: 1}, {From: 1, To: 2}, {From: 2, To: 3}})
    if chain.Idoms[1] != 0 || chain.Idoms[2] != 1 || chain.Idoms[3] != 2 {
        t.Fatalf("chain idoms = %v", chain.Idoms)
    }
    loop := Dominators(4, []DomEdge{{From: 0, To: 1}, {From: 1, To: 2}, {From: 2, To: 1}, {From: 1, To: 3}})
    if loop.Idoms[1] != 0 || loop.Idoms[2] != 1 || loop.Idoms[3] != 1 {
        t.Fatalf("loop idoms = %v", loop.Idoms)
    }
    empty := Dominators(0, nil)
    if empty.Nodes != 0 || len(empty.Idoms) != 0 {
        t.Fatalf("empty graph = %+v", empty)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
