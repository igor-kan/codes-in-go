package mod_sparse_table_min_go_d68

func BuildSparseTable(values []int64) SparseTable {
	n := len(values)
	logs := make([]int, n+1)
	for i := 2; i <= n; i++ {
		logs[i] = logs[i/2] + 1
	}
	levels := make([][]int64, 0)
	if n > 0 {
		levels = append(levels, append([]int64(nil), values...))
		for k := 1; (1 << k) <= n; k++ {
			size := n - (1 << k) + 1
			cur := make([]int64, size)
			prev := levels[k-1]
			half := 1 << (k - 1)
			for i := 0; i < size; i++ {
				a := prev[i]
				b := prev[i+half]
				if a < b {
					cur[i] = a
				} else {
					cur[i] = b
				}
			}
			levels = append(levels, cur)
		}
	}
	return SparseTable{Log: logs, Levels: levels}
}

func (st SparseTable) Min(lo int, hi int) int64 {
	if len(st.Levels) == 0 || lo > hi || lo < 0 || hi >= len(st.Log)-1 {
		return 0
	}
	k := st.Log[hi-lo+1]
	span := 1 << k
	a := st.Levels[k][lo]
	b := st.Levels[k][hi-span+1]
	if a < b {
		return a
	}
	return b
}
