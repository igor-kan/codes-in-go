package mod_euler_partition_go_d66

func PartitionTableUpTo(n int) PartitionTable {
    if n < 0 {
        return PartitionTable{Values: []int64{}}
    }
    values := make([]int64, n+1)
    values[0] = 1
    for i := 1; i <= n; i++ {
        var total int64
        for k := 1; ; k++ {
            generalized := k * (3*k - 1) / 2
            if generalized > i {
                break
            }
            sign := int64(1)
            if k%2 == 0 {
                sign = -1
            }
            total += sign * values[i-generalized]
            second := k * (3*k + 1) / 2
            if second <= i {
                total += sign * values[i-second]
            }
        }
        values[i] = total
    }
    return PartitionTable{Values: values}
}

func PartitionCount(n int) int64 {
    if n < 0 {
        return 0
    }
    return PartitionTableUpTo(n).Values[n]
}

func DistinctPartitionCount(n int) int64 {
    if n < 0 {
        return 0
    }
    counts := make([]int64, n+1)
    counts[0] = 1
    for part := 1; part <= n; part++ {
        for sum := n; sum >= part; sum-- {
            counts[sum] += counts[sum-part]
        }
    }
    return counts[n]
}

func DistinctPartitionTable(n int) PartitionTable {
    if n < 0 {
        return PartitionTable{Values: []int64{}}
    }
    values := make([]int64, n+1)
    values[0] = 1
    for part := 1; part <= n; part++ {
        for sum := n; sum >= part; sum-- {
            values[sum] += values[sum-part]
        }
    }
    return PartitionTable{Values: values}
}
