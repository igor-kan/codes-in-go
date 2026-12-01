package mod_huffman_prefix_codec_go_d64

type HuffmanEncoder interface {
    Encode(data []byte) (string, error)
    Decode(bits string) ([]byte, error)
}

type TaggedComponent interface {
	ModuleSlug() string
}
