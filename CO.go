package uls

import (
	"fmt"
	"strconv"
)

type CORecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNum             string
	Callsign               string
	CommentDate            string
	Description            string
	StatusCode             string
	StatusDate             string
}

func (r *CORecord) FromFields(fields []string) error {
	if len(fields) < COFieldCount {
		return fmt.Errorf("expected %d fields, got %d", COFieldCount, len(fields))
	}

	if fields[0] != "CO" {
		return fmt.Errorf("expected record type CO, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNum = fields[2]
	r.Callsign = fields[3]
	r.CommentDate = fields[4]
	r.Description = fields[5]
	r.StatusCode = fields[6]
	r.StatusDate = fields[7]
	return nil
}
