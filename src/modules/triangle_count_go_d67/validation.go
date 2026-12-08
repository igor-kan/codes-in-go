package mod_triangle_count_go_d67

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrTriangleInvalid
	}
	return nil
}
