package mod_max_product_subarray_d69

func MaxProductSubarray(values []int64) int64 {
    if len(values) == 0 {
        return 0
    }
    state := ProductState{Max: values[0], Min: values[0]}
    best := values[0]
    for _, v := range values[1:] {
        a := state.Max * v
        b := state.Min * v
        hi := a
        if b > hi {
            hi = b
        }
        if v > hi {
            hi = v
        }
        lo := a
        if b < lo {
            lo = b
        }
        if v < lo {
            lo = v
        }
        state = ProductState{Max: hi, Min: lo}
        if hi > best {
            best = hi
        }
    }
    return best
}
