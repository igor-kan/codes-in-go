package mod_gray_code_d69

func GrayEncode(value uint64) uint64 {
    return value ^ (value >> 1)
}

func GrayDecode(code uint64) uint64 {
    result := code
    for shifted := code >> 1; shifted != 0; shifted >>= 1 {
        result ^= shifted
    }
    return result
}

func BuildGraySequence(bits int) GraySequence {
    if bits < 0 || bits > 20 {
        return GraySequence{Bits: bits, Codes: []uint64{}}
    }
    count := 1 << bits
    codes := make([]uint64, count)
    for i := 0; i < count; i++ {
        codes[i] = GrayEncode(uint64(i))
    }
    return GraySequence{Bits: bits, Codes: codes}
}
