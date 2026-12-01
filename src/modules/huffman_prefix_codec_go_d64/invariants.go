package mod_huffman_prefix_codec_go_d64

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrHuffmanInvariant
	}
	return nil
}
