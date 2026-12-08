package mod_triangle_count_go_d67

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrTriangleInvariant
	}
	return nil
}
