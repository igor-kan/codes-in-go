package mod_reed_solomon_erasures_go_d66

type ErasureCodec interface {
    Encode(layout RsLayout, message []uint8) []uint8
    Decode(layout RsLayout, received []uint8, erased []bool) ([]uint8, bool)
}

type TaggedComponent interface {
	ModuleSlug() string
}
