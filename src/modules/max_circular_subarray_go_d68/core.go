package mod_max_circular_subarray_go_d68

func MaxCircularSubarray(values []int64) CircularSum {
	if len(values) == 0 {
		return CircularSum{}
	}
	total := values[0]
	bestMax := values[0]
	curMax := values[0]
	bestMin := values[0]
	curMin := values[0]
	for _, v := range values[1:] {
		total += v
		if curMax+v > v {
			curMax += v
		} else {
			curMax = v
		}
		if curMax > bestMax {
			bestMax = curMax
		}
		if curMin+v < v {
			curMin += v
		} else {
			curMin = v
		}
		if curMin < bestMin {
			bestMin = curMin
		}
	}
	if bestMax < 0 {
		return CircularSum{Value: bestMax, Wrapped: false}
	}
	wrapped := total - bestMin
	if wrapped > bestMax {
		return CircularSum{Value: wrapped, Wrapped: true}
	}
	return CircularSum{Value: bestMax, Wrapped: false}
}
