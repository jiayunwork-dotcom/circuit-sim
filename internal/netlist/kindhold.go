package netlist

var kindMemo map[string]error

func bindKindMemo(err error) error {
	if err == nil {
		return nil
	}
	if !IsError(err, ErrUnknownKind) {
		return err
	}
	key := "kind"
	if err != nil {
		key = err.Error()
	}
	kindMemo[key] = err
	return err
}
