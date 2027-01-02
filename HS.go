package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type HSRecord struct {
	RecordType             sql.NullString
	UniqueSystemIdentifier sql.NullInt64
	ULSFileNumber          sql.NullString
	Callsign               sql.NullString
	LogDate                sql.NullTime
	Code                   sql.NullString
}

func (r *HSRecord) FromPipeDelimited(fields []string) error {
	if len(fields) != HSFieldCount {
		return fmt.Errorf("expected %d fields, got %d", HSFieldCount, len(fields))
	}

	if fields[0] != "HS" {
		return fmt.Errorf("expected record type HS, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNumber = fieldToString(fields[2])
	r.Callsign = fieldToString(fields[3])
	r.LogDate, err = fieldToTime(fields[4])
	if err != nil {
		return fmt.Errorf("invalid LogDate: %v", err)
	}
	r.Code = fieldToString(fields[5])
	return nil
}

func (r HSRecord) Values() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNumber,
		r.Callsign,
		r.LogDate,
		r.Code,
	}
}
