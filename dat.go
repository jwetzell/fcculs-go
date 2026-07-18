package uls

import (
	"bytes"
	"io"
)

func ProcessDAT(reader io.Reader) ([][]string, error) {

	var records [][]string

	buf := new(bytes.Buffer)
	_, err := buf.ReadFrom(reader)
	if err != nil {
		return nil, err
	}

	data := buf.Bytes()
	lines := bytes.Split(data, []byte{'\r', '\n'})
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		fields := bytes.Split(line, []byte{'|'})
		record := make([]string, len(fields))
		for i, field := range fields {
			record[i] = string(field)
		}
		records = append(records, record)

	}
	return records, nil
}
