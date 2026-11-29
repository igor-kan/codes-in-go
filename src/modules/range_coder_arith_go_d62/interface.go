package mod_range_coder_arith_go_d62

type ByteCodec interface {
	Encode(data []byte) []byte
	Decode(data []byte) []byte
}

type TaggedComponent interface {
	ModuleSlug() string
}
