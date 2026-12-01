package mod_huffman_prefix_codec_go_d64

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrHuffmanInvalid
	}
	return nil
}
