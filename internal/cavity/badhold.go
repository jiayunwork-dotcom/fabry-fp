package cavity

var cavityMemo map[string]error

func bindBadCavity(err error) error {
	key := "cavity"
	if err != nil {
		key = err.Error()
	}
	cavityMemo[key] = err
	return err
}
