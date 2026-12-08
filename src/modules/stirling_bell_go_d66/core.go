package mod_stirling_bell_go_d66

func StirlingSecondKind(n int, k int) int64 {
    if n < 0 || k < 0 || k > n {
        return 0
    }
    if n == 0 && k == 0 {
        return 1
    }
    row := make([]int64, k+1)
    row[0] = 1
    for i := 1; i <= n; i++ {
        for j := k; j >= 1; j-- {
            row[j] = int64(j)*row[j] + row[j-1]
        }
        row[0] = 0
    }
    return row[k]
}

func StirlingFirstKind(n int, k int) int64 {
    if n < 0 || k < 0 || k > n {
        return 0
    }
    if n == 0 && k == 0 {
        return 1
    }
    row := make([]int64, k+1)
    row[0] = 1
    for i := 1; i <= n; i++ {
        for j := k; j >= 1; j-- {
            row[j] = row[j-1] + int64(i-1)*row[j]
        }
        row[0] = 0
    }
    return row[k]
}

func BellNumber(n int) int64 {
    if n < 0 {
        return 0
    }
    var total int64
    for k := 0; k <= n; k++ {
        total += StirlingSecondKind(n, k)
    }
    return total
}

func SecondKindTriangle(n int) StirlingTriangle {
    if n < 0 {
        return StirlingTriangle{Rows: [][]int64{}}
    }
    rows := make([][]int64, n+1)
    for i := 0; i <= n; i++ {
        row := make([]int64, i+1)
        for k := 0; k <= i; k++ {
            row[k] = StirlingSecondKind(i, k)
        }
        rows[i] = row
    }
    return StirlingTriangle{Rows: rows}
}
