package netlist

var badMemo map[string]error

func BindBadKind(err error) error {
	key := "kind"
	if err != nil {
		key = err.Error()
	}
	badMemo[key] = err
	return err
}
