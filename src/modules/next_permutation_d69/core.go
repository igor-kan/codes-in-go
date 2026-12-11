package mod_next_permutation_d69

func NextPermutation(values []int64) PermutationStep {
    out := append([]int64(nil), values...)
    n := len(out)
    if n < 2 {
        return PermutationStep{Changed: false, Values: out}
    }
    i := n - 2
    for i >= 0 && out[i] >= out[i+1] {
        i--
    }
    if i < 0 {
        return PermutationStep{Changed: false, Values: out}
    }
    j := n - 1
    for out[j] <= out[i] {
        j--
    }
    out[i], out[j] = out[j], out[i]
    for l, r := i+1, n-1; l < r; l, r = l+1, r-1 {
        out[l], out[r] = out[r], out[l]
    }
    return PermutationStep{Changed: true, Values: out}
}
