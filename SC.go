package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type SCRecord struct {
	RecordType             sql.NullString
	UniqueSystemIdentifier sql.NullInt64
	ULSFileNumber          sql.NullString
	EBFNumber              sql.NullString
	Callsign               sql.NullString
	SpecialConditionType   sql.NullString
	SpecialConditionCode   sql.NullInt64
	StatusCode             sql.NullString
	StatusDate             sql.NullTime
}

func (r *SCRecord) FromPipeDelimited(fields []string) error {
	if len(fields) != SCFieldCount {
		return fmt.Errorf("expected %d fields, got %d", SCFieldCount, len(fields))
	}

	if fields[0] != "SC" {
		return fmt.Errorf("expected record type SC, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNumber = fieldToString(fields[2])
	r.EBFNumber = fieldToString(fields[3])
	r.Callsign = fieldToString(fields[4])
	r.SpecialConditionType = fieldToString(fields[5])
	r.SpecialConditionCode, err = fieldToInt64(fields[6])
	if err != nil {
		return fmt.Errorf("invalid SpecialConditionCode: %v", err)
	}
	r.StatusCode = fieldToString(fields[7])
	r.StatusDate, err = fieldToTime(fields[8])
	if err != nil {
		return fmt.Errorf("invalid StatusDate: %v", err)
	}
	return nil
}

func (r SCRecord) Values() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNumber,
		r.EBFNumber,
		r.Callsign,
		r.SpecialConditionType,
		r.SpecialConditionCode,
		r.StatusCode,
		r.StatusDate,
	}
}
