package mod_euler_partition_go_d66

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrPartInvalid
	}
	return nil
}
