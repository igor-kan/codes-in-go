package mod_burrows_wheeler_codec_go_d64

import "sort"

func BWTTransform(data []byte) BWTPayload {
    n := len(data)
    if n == 0 {
        return BWTPayload{Last: []byte{}, Primary: 0}
    }
    rotation := make([]int, n)
    for i := range rotation {
        rotation[i] = i
    }
    sort.Slice(rotation, func(a, b int) bool {
        i := rotation[a]
        j := rotation[b]
        for k := 0; k < n; k++ {
            ca := data[(i+k)%n]
            cb := data[(j+k)%n]
            if ca != cb {
                return ca < cb
            }
        }
        return false
    })
    last := make([]byte, n)
    primary := 0
    for idx, start := range rotation {
        last[idx] = data[(start+n-1)%n]
        if start == 0 {
            primary = idx
        }
    }
    return BWTPayload{Last: last, Primary: primary}
}

func BWTInverse(payload BWTPayload) ([]byte, error) {
    last := payload.Last
    n := len(last)
    if n == 0 {
        if payload.Primary != 0 {
            return nil, ErrBWTInvalid
        }
        return []byte{}, nil
    }
    if payload.Primary < 0 || payload.Primary >= n {
        return nil, ErrBWTBounds
    }
    var counts [256]int
    for _, c := range last {
        counts[c]++
    }
    var cumulative [257]int
    for c := 0; c < 256; c++ {
        cumulative[c+1] = cumulative[c] + counts[c]
    }
    var occ [256]int
    next := make([]int, n)
    for i, c := range last {
        next[cumulative[c]+occ[c]] = i
        occ[c]++
    }
    first := append([]byte(nil), last...)
    sort.Slice(first, func(i, j int) bool { return first[i] < first[j] })
    out := make([]byte, n)
    row := payload.Primary
    for i := 0; i < n; i++ {
        out[i] = first[row]
        row = next[row]
    }
    return out, nil
}
