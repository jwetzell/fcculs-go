package uls

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func NewDATRecordReader(recordType string, fieldCount int, f io.ReadSeeker) *datRecordReader {
	return &datRecordReader{
		recordType: recordType,
		fieldCount: fieldCount,
		file:       f,
	}
}

type datRecordReader struct {
	fieldCount int
	file       io.ReadSeeker
	reader     *bufio.Reader
	recordType string
	eof        bool
}

func (r *datRecordReader) Read() ([]string, error) {
	if r.eof {
		return nil, io.EOF
	}
	if r.file == nil {
		return nil, fmt.Errorf("file is nil")
	}

	if r.reader == nil {
		r.reader = bufio.NewReader(r.file)
	}
	fields := make([]string, r.fieldCount)
	for i := 0; i < r.fieldCount; i++ {
		fieldBytes, err := r.reader.ReadBytes('|')
		if err != nil {
			if err == io.EOF {
				if i < r.fieldCount-1 {
					return nil, fmt.Errorf("unexpected EOF")
				} else {
					r.eof = true
				}
			} else {
				return nil, err
			}
		}
		fieldStr := string(fieldBytes[:len(fieldBytes)-1])

		if i == 0 && fieldStr != r.recordType {
			return nil, fmt.Errorf("unexpected record type: %s", fieldStr)
		}

		if i == len(fields)-1 {
			fieldStr = strings.TrimSuffix(fieldStr, r.recordType)
			fieldStr = strings.TrimSuffix(fieldStr, "\r\n")

			if !r.eof {
				bufferedOffset, err := r.file.Seek(0, io.SeekCurrent)
				if err != nil {
					return nil, err
				}

				offset := bufferedOffset - int64(r.reader.Buffered())
				_, err = r.file.Seek(offset-1-2, io.SeekStart)
				if err != nil {
					return nil, err
				}
				r.reader.Reset(r.file)
			}
		}

		fields[i] = fieldStr
		// fmt.Printf("Read field %d: %s (len %d)\n", i, fields[i], len(fields[i]))
	}

	return fields, nil
}
