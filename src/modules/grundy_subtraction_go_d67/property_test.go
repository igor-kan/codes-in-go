package mod_grundy_subtraction_go_d67

import "testing"

func TestProp_Grundy(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seed := uint64(8675309)
	for trial := 0; trial < 80; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		limit := 1 + int(seed%30)
		moveCount := 1 + int(seed%4)
		moves := make([]int, 0, moveCount)
		for k := 0; k < moveCount; k++ {
			seed = seed*6364136223846793005 + 1442695040888963407
			moves = append(moves, 1+int(seed%6))
		}
		table := SubtractionGrundy(limit, moves)
		for p := 0; p <= limit; p++ {
			reachable := make(map[int]bool)
			for _, m := range moves {
				if m <= p {
					reachable[table.Values[p-m]] = true
				}
			}
			mex := 0
			for reachable[mex] {
				mex++
			}
			if table.Values[p] != mex {
				t.Fatalf("trial %d position %d grundy %d want %d", trial, p, table.Values[p], mex)
			}
			if table.Wins[p] != (mex != 0) {
				t.Fatalf("trial %d position %d win flag", trial, p)
			}
		}
	}
}
