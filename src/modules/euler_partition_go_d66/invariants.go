package mod_euler_partition_go_d66

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrPartInvariant
	}
	return nil
}
