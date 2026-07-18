package uls

import (
	"database/sql"
	"fmt"
	"strconv"
)

type CORecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNum             sql.NullString
	Callsign               sql.NullString
	CommentDate            sql.NullString
	Description            sql.NullString
	StatusCode             sql.NullString
	StatusDate             sql.NullString
}

func (r *CORecord) FromFields(fields []string) error {
	if len(fields) < 8 {
		return fmt.Errorf("expected 8 fields, got %d", len(fields))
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

	r.ULSFileNum = fieldToString(fields[2])
	r.Callsign = fieldToString(fields[3])
	r.CommentDate = fieldToString(fields[4])
	r.Description = fieldToString(fields[5])
	r.StatusCode = fieldToString(fields[6])
	r.StatusDate = fieldToString(fields[7])
	return nil
}
