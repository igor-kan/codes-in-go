package mod_huffman_prefix_codec_go_d64

import "errors"

var (
	ErrHuffmanInvalid   = errors.New("huffman_prefix_codec_go_d64: invalid argument")
	ErrHuffmanBounds    = errors.New("huffman_prefix_codec_go_d64: index out of bounds")
	ErrHuffmanEmpty     = errors.New("huffman_prefix_codec_go_d64: empty input")
	ErrHuffmanInvariant = errors.New("huffman_prefix_codec_go_d64: invariant violated")
)
