package uls

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func NewDATRecordReader(recordType string, f io.ReadSeeker) *datRecordReader {
	return &datRecordReader{
		recordType: recordType,
		file:       f,
	}
}

type datRecordReader struct {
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
	fields := make([]string, 0)

	// TOOO(jwetzell): probably some duplicate logic here but this needs to be generic enough to handle even broken records
	for {
		fieldBytes, err := r.reader.ReadBytes('|')
		if err != nil {
			if err == io.EOF {
				r.eof = true
			} else {
				return nil, err
			}
		}
		if r.eof {
			fields = append(fields, strings.TrimSuffix(string(fieldBytes), "\r\n"))
			break
		}

		fieldStr := string(fieldBytes[:len(fieldBytes)-1])

		if len(fields) == 0 && fieldStr != r.recordType {
			return nil, fmt.Errorf("unexpected record type: %s", fieldStr)
		}

		if strings.HasSuffix(fieldStr, fmt.Sprintf("\r\n%s", r.recordType)) {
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
			fieldStr = strings.TrimSuffix(fieldStr, r.recordType)
			fieldStr = strings.TrimSuffix(fieldStr, "\r\n")
			fields = append(fields, fieldStr)
			break
		}
		fields = append(fields, fieldStr)
	}

	return fields, nil
}
