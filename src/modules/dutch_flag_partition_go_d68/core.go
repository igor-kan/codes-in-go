package mod_dutch_flag_partition_go_d68

func DutchPartition(values []int64, pivot int64) PartitionBounds {
	low := 0
	mid := 0
	high := len(values)
	for mid < high {
		switch {
		case values[mid] < pivot:
			values[low], values[mid] = values[mid], values[low]
			low++
			mid++
		case values[mid] > pivot:
			high--
			values[mid], values[high] = values[high], values[mid]
		default:
			mid++
		}
	}
	return PartitionBounds{Low: low, High: high}
}
