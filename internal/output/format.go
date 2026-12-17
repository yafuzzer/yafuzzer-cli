package output

import (
	"encoding/json"
	"fmt"
	"io"
)

type Format struct {
	Writer                   io.Writer
	JSON, Quiet, Full, Plain bool
}

func (f Format) ID(id string) string {
	if !f.Full && len(id) > 8 {
		return id[:8]
	}
	return id
}
func (f Format) List(head []string, rows [][]string, ids []string, data any) error {
	if f.JSON {
		return json.NewEncoder(f.Writer).Encode(data)
	}
	if f.Quiet {
		for _, id := range ids {
			if _, err := fmt.Fprintln(f.Writer, id); err != nil {
				return err
			}
		}
		return nil
	}
	return Table(f.Writer, head, rows, f.Plain)
}
func (f Format) Show(data any) error {
	if f.JSON {
		return json.NewEncoder(f.Writer).Encode(data)
	}
	Detail(f.Writer, data, "")
	return nil
}
