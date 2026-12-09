package mod_dutch_flag_partition_go_d68

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrDutchFlagInvariant
	}
	return nil
}
