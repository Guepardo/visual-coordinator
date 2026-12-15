package output

import (
	"encoding/json"
	"fmt"
	"io"
)

type Writer struct {
	mode string
	out  io.Writer
}

func New(mode string, out io.Writer) *Writer { return &Writer{mode: mode, out: out} }

func (w *Writer) Print(payload []byte) error {
	if len(payload) == 0 {
		return nil
	}
	if w.mode == "json" {
		_, err := fmt.Fprintln(w.out, string(payload))
		return err
	}
	var value any
	if err := json.Unmarshal(payload, &value); err != nil {
		_, err := fmt.Fprintln(w.out, string(payload))
		return err
	}
	pretty, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		_, err := fmt.Fprintln(w.out, string(payload))
		return err
	}
	_, err = fmt.Fprintln(w.out, string(pretty))
	return err
}
