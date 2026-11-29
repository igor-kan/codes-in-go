package mod_gap_buffer_text_go_d62

import "errors"

var (
	ErrGapBufferInvalid   = errors.New("gap_buffer_text_go_d62: invalid argument")
	ErrGapBufferBounds    = errors.New("gap_buffer_text_go_d62: index out of bounds")
	ErrGapBufferEmpty     = errors.New("gap_buffer_text_go_d62: empty input")
	ErrGapBufferInvariant = errors.New("gap_buffer_text_go_d62: invariant violated")
)
