package mod_spiral_matrix_d69

func SpiralTraverse(matrix [][]int64) SpiralOrder {
    rows := len(matrix)
    if rows == 0 {
        return SpiralOrder{Rows: 0, Cols: 0, Order: []int64{}}
    }
    cols := len(matrix[0])
    for _, row := range matrix {
        if len(row) != cols {
            return SpiralOrder{Rows: rows, Cols: 0, Order: []int64{}}
        }
    }
    order := make([]int64, 0, rows*cols)
    top, bottom := 0, rows-1
    left, right := 0, cols-1
    for top <= bottom && left <= right {
        for c := left; c <= right; c++ {
            order = append(order, matrix[top][c])
        }
        top++
        for r := top; r <= bottom; r++ {
            order = append(order, matrix[r][right])
        }
        right--
        if top <= bottom {
            for c := right; c >= left; c-- {
                order = append(order, matrix[bottom][c])
            }
            bottom--
        }
        if left <= right {
            for r := bottom; r >= top; r-- {
                order = append(order, matrix[r][left])
            }
            left++
        }
    }
    return SpiralOrder{Rows: rows, Cols: cols, Order: order}
}
