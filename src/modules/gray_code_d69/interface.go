package mod_gray_code_d69

type GrayCodec interface {
    BuildGraySequence(bits int) GraySequence
    GrayEncode(value uint64) uint64
    GrayDecode(code uint64) uint64
}

type TaggedComponent interface {
	ModuleSlug() string
}
