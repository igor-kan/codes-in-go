package mod_golomb_ruler_branch_go_d64

import "testing"

func TestProp_Golomb(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	known := map[int]int64{1: 0, 2: 1, 3: 3, 4: 6, 5: 11}
    for order := 1; order <= 5; order++ {
        ruler, err := OptimalGolomb(order)
        if err != nil {
            t.Fatalf("order %d: %v", order, err)
        }
        if ruler.Length != known[order] {
            t.Fatalf("order %d not optimal: %d", order, ruler.Length)
        }
        if len(ruler.Marks) != order || ruler.Marks[0] != 0 {
            t.Fatalf("order %d mark shape invalid: %+v", order, ruler.Marks)
        }
        seen := make(map[int64]bool)
        for i := 1; i < len(ruler.Marks); i++ {
            if ruler.Marks[i] <= ruler.Marks[i-1] {
                t.Fatalf("order %d marks not increasing", order)
            }
            for j := 0; j < i; j++ {
                d := ruler.Marks[i] - ruler.Marks[j]
                if seen[d] {
                    t.Fatalf("order %d duplicate difference %d", order, d)
                }
                seen[d] = true
            }
        }
    }
}
