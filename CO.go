package uls

import (
	"database/sql"
	"fmt"
)

type CORecord struct {
	RecordType             sql.NullString
	UniqueSystemIdentifier sql.NullInt64
	ULSFileNum             sql.NullString
	Callsign               sql.NullString
	CommentDate            sql.NullString
	Description            sql.NullString
	StatusCode             sql.NullString
	StatusDate             sql.NullString
}

func (r *CORecord) FromFields(fields []string) error {
	if len(fields) < COFieldCount {
		return fmt.Errorf("expected %d fields, got %d", COFieldCount, len(fields))
	}

	if fields[0] != "CO" {
		return fmt.Errorf("expected record type CO, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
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
