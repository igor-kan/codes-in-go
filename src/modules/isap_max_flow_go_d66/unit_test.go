package mod_isap_max_flow_go_d66

import "testing"

func TestUnit_Isap(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	diamond := []FlowEdge{
        {From: 0, To: 1, Cap: 3},
        {From: 0, To: 2, Cap: 2},
        {From: 1, To: 2, Cap: 1},
        {From: 1, To: 3, Cap: 2},
        {From: 2, To: 3, Cap: 3},
    }
    if got := IsapMaxFlow(4, 0, 3, diamond).MaxFlow; got != 5 {
        t.Fatalf("diamond max flow = %d want 5", got)
    }
    path := []FlowEdge{
        {From: 0, To: 1, Cap: 7},
        {From: 1, To: 2, Cap: 3},
        {From: 2, To: 3, Cap: 5},
    }
    if got := IsapMaxFlow(4, 0, 3, path).MaxFlow; got != 3 {
        t.Fatalf("path max flow = %d want 3", got)
    }
    if got := IsapMaxFlow(3, 0, 2, []FlowEdge{{From: 0, To: 1, Cap: 9}}).MaxFlow; got != 0 {
        t.Fatalf("disconnected flow = %d want 0", got)
    }
    if got := IsapMaxFlow(4, -1, 3, diamond).MaxFlow; got != 0 {
        t.Fatalf("invalid source flow = %d want 0", got)
    }
    if got := IsapMaxFlow(1, 0, 0, nil).MaxFlow; got != 0 {
        t.Fatalf("singleton flow = %d want 0", got)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
