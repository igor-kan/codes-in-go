package mod_max_subrectangle_go_d67

import "testing"

func TestProp_MaxSubrect(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	brute := func(matrix [][]int64) int64 {
		if len(matrix) == 0 || len(matrix[0]) == 0 {
			return 0
		}
		rows := len(matrix)
		cols := len(matrix[0])
		best := int64(-1) << 62
		for top := 0; top < rows; top++ {
			for bottom := top; bottom < rows; bottom++ {
				for left := 0; left < cols; left++ {
					for right := left; right < cols; right++ {
						var total int64
						for r := top; r <= bottom; r++ {
							for c := left; c <= right; c++ {
								total += matrix[r][c]
							}
						}
						if total > best {
							best = total
						}
					}
				}
			}
		}
		return best
	}
	seed := uint64(555111)
	for trial := 0; trial < 120; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		rows := 1 + int(seed%4)
		seed = seed*6364136223846793005 + 1442695040888963407
		cols := 1 + int(seed%4)
		matrix := make([][]int64, rows)
		for r := range matrix {
			matrix[r] = make([]int64, cols)
			for c := range matrix[r] {
				seed = seed*6364136223846793005 + 1442695040888963407
				matrix[r][c] = int64(seed%19) - 9
			}
		}
		best := MaxSumSubrectangle(matrix)
		want := brute(matrix)
		if best.Sum != want {
			t.Fatalf("trial %d sum %d want %d", trial, best.Sum, want)
		}
		if best.Top < 0 || best.Left < 0 || best.Bottom >= rows || best.Right >= cols || best.Top > best.Bottom || best.Left > best.Right {
			t.Fatalf("trial %d invalid rectangle %+v", trial, best)
		}
		var total int64
		for r := best.Top; r <= best.Bottom; r++ {
			for c := best.Left; c <= best.Right; c++ {
				total += matrix[r][c]
			}
		}
		if total != best.Sum {
			t.Fatalf("trial %d reported %d actual %d", trial, best.Sum, total)
		}
	}
}
