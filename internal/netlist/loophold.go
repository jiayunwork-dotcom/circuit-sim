package netlist

import "fmt"

func bindLoopPlain(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if msg == "" {
		msg = "voltage loop"
	}
	return fmt.Errorf("%s", msg)
}
