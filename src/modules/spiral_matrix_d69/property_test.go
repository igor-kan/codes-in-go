package mod_spiral_matrix_d69

import "testing"

func TestProp_Spiral(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seed := uint64(690500)
    for trial := 0; trial < 150; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        rows := int(seed % 6)
        seed = seed*6364136223846793005 + 1442695040888963407
        cols := int(seed % 6)
        matrix := make([][]int64, rows)
        for r := 0; r < rows; r++ {
            matrix[r] = make([]int64, cols)
            for c := 0; c < cols; c++ {
                matrix[r][c] = int64(r*cols + c)
            }
        }
        result := SpiralTraverse(matrix)
        wantCols := cols
        if rows == 0 {
            wantCols = 0
        }
        if result.Rows != rows || result.Cols != wantCols {
            t.Fatalf("trial %d shape = %+v", trial, result)
        }
        if len(result.Order) != rows*cols {
            t.Fatalf("trial %d length %d want %d", trial, len(result.Order), rows*cols)
        }
        seen := make([]bool, rows*cols)
        for _, v := range result.Order {
            if v < 0 || int(v) >= rows*cols || seen[v] {
                t.Fatalf("trial %d duplicate or out-of-range value %d", trial, v)
            }
            seen[v] = true
        }
        for _, ok := range seen {
            if !ok {
                t.Fatalf("trial %d missing a cell", trial)
            }
        }
    }
}
