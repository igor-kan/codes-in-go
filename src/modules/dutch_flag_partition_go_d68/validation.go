package mod_dutch_flag_partition_go_d68

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrDutchFlagInvalid
	}
	return nil
}
