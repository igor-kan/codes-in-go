package mod_spiral_matrix_d69

import "testing"

func TestUnit_Spiral(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	matrix := [][]int64{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
    result := SpiralTraverse(matrix)
    want := []int64{1, 2, 3, 6, 9, 8, 7, 4, 5}
    if result.Rows != 3 || result.Cols != 3 || len(result.Order) != 9 {
        t.Fatalf("square shape = %+v", result)
    }
    for i := range want {
        if result.Order[i] != want[i] {
            t.Fatalf("square index %d = %d want %d", i, result.Order[i], want[i])
        }
    }
    wide := [][]int64{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}
    wantWide := []int64{1, 2, 3, 4, 8, 12, 11, 10, 9, 5, 6, 7}
    wideResult := SpiralTraverse(wide)
    for i := range wantWide {
        if wideResult.Order[i] != wantWide[i] {
            t.Fatalf("wide index %d = %d want %d", i, wideResult.Order[i], wantWide[i])
        }
    }
    row := SpiralTraverse([][]int64{{4, 5, 6}})
    if len(row.Order) != 3 || row.Order[0] != 4 || row.Order[2] != 6 {
        t.Fatalf("single row = %+v", row)
    }
    column := SpiralTraverse([][]int64{{4}, {5}, {6}})
    if len(column.Order) != 3 || column.Order[0] != 4 || column.Order[2] != 6 {
        t.Fatalf("single column = %+v", column)
    }
    if empty := SpiralTraverse(nil); empty.Rows != 0 || len(empty.Order) != 0 {
        t.Fatalf("empty matrix = %+v", empty)
    }
    ragged := SpiralTraverse([][]int64{{1, 2}, {3}})
    if len(ragged.Order) != 0 {
        t.Fatalf("ragged matrix accepted: %+v", ragged)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
