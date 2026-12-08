package mod_cycle_sort_go_d67

func CycleSort(values []int64) SortStats {
	stats := SortStats{}
	n := len(values)
	for start := 0; start < n-1; start++ {
		item := values[start]
		pos := start
		for k := start + 1; k < n; k++ {
			if values[k] < item {
				pos++
			}
		}
		if pos == start {
			continue
		}
		for item == values[pos] {
			pos++
		}
		if pos != start {
			values[pos], item = item, values[pos]
			stats.Writes++
		}
		for pos != start {
			pos = start
			for k := start + 1; k < n; k++ {
				if values[k] < item {
					pos++
				}
			}
			for item == values[pos] {
				pos++
			}
			values[pos], item = item, values[pos]
			stats.Writes++
		}
		stats.Cycles++
	}
	return stats
}
