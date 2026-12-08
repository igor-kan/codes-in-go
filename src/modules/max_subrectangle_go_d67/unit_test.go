package mod_max_subrectangle_go_d67

import "testing"

func TestUnit_MaxSubrect(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	simple := MaxSumSubrectangle([][]int64{{1, 2}, {3, 4}})
	if simple.Sum != 10 {
		t.Fatalf("full matrix sum = %d want 10", simple.Sum)
	}
	single := MaxSumSubrectangle([][]int64{{7}})
	if single.Sum != 7 || single.Top != 0 || single.Left != 0 || single.Bottom != 0 || single.Right != 0 {
		t.Fatalf("single cell = %+v", single)
	}
	negative := MaxSumSubrectangle([][]int64{{-5, -2}, {-3, -7}})
	if negative.Sum != -2 {
		t.Fatalf("negative matrix best = %d want -2", negative.Sum)
	}
	row := MaxSumSubrectangle([][]int64{{1, -2, 3, 4, -1}})
	if row.Sum != 7 {
		t.Fatalf("row best = %d want 7", row.Sum)
	}
	if empty := MaxSumSubrectangle(nil); empty.Sum != 0 {
		t.Fatalf("empty matrix sum = %d", empty.Sum)
	}
	if ragged := MaxSumSubrectangle([][]int64{{1, 2}, {3}}); ragged.Sum != 0 {
		t.Fatalf("ragged matrix sum = %d", ragged.Sum)
	}
	matrix := [][]int64{{2, -1, 3}, {-4, 5, -2}, {1, -3, 4}}
	best := MaxSumSubrectangle(matrix)
	var total int64
	for r := best.Top; r <= best.Bottom; r++ {
		for c := best.Left; c <= best.Right; c++ {
			total += matrix[r][c]
		}
	}
	if total != best.Sum {
		t.Fatalf("reported sum %d actual %d rect %+v", best.Sum, total, best)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
