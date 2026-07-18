package uls

import (
	"database/sql"
	"fmt"
	"strconv"
)

type HSRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNum             sql.NullString
	Callsign               sql.NullString
	LogDate                sql.NullString
	Code                   sql.NullString
}

func (r *HSRecord) FromFields(fields []string) error {
	if len(fields) < 6 {
		return fmt.Errorf("expected 6 fields, got %d", len(fields))
	}

	if fields[0] != "HS" {
		return fmt.Errorf("expected record type HS, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNum = fieldToString(fields[2])
	r.Callsign = fieldToString(fields[3])
	r.LogDate = fieldToString(fields[4])
	r.Code = fieldToString(fields[5])
	return nil
}
