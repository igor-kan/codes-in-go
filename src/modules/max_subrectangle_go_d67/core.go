package mod_max_subrectangle_go_d67

func MaxSumSubrectangle(matrix [][]int64) MatrixRect {
	rows := len(matrix)
	if rows == 0 {
		return MatrixRect{}
	}
	cols := len(matrix[0])
	if cols == 0 {
		return MatrixRect{}
	}
	for _, row := range matrix {
		if len(row) != cols {
			return MatrixRect{}
		}
	}
	best := int64(-1) << 62
	rect := MatrixRect{}
	for top := 0; top < rows; top++ {
		band := make([]int64, cols)
		for bottom := top; bottom < rows; bottom++ {
			for c := 0; c < cols; c++ {
				band[c] += matrix[bottom][c]
			}
			curSum := int64(0)
			curLeft := 0
			for c := 0; c < cols; c++ {
				if curSum <= 0 {
					curSum = band[c]
					curLeft = c
				} else {
					curSum += band[c]
				}
				if curSum > best {
					best = curSum
					rect = MatrixRect{Top: top, Left: curLeft, Bottom: bottom, Right: c, Sum: curSum}
				}
			}
		}
	}
	return rect
}
