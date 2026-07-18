package uls

import (
	"database/sql"
	"fmt"
	"strconv"
)

type SCRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNumber          sql.NullString
	EBFNumber              sql.NullString
	Callsign               sql.NullString
	SpecialConditionType   sql.NullString
	SpecialConditionCode   sql.NullInt32
	StatusCode             sql.NullString
	StatusDate             sql.NullString
}

func (r *SCRecord) FromFields(fields []string) error {
	if len(fields) < 9 {
		return fmt.Errorf("expected 9 fields, got %d", len(fields))
	}

	if fields[0] != "SC" {
		return fmt.Errorf("expected record type SC, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNumber = fieldToString(fields[2])
	r.EBFNumber = fieldToString(fields[3])
	r.Callsign = fieldToString(fields[4])
	r.SpecialConditionType = fieldToString(fields[5])
	r.SpecialConditionCode, err = fieldToInt32(fields[6])
	if err != nil {
		return fmt.Errorf("invalid SpecialConditionCode: %v", err)
	}
	r.StatusCode = fieldToString(fields[7])
	r.StatusDate = fieldToString(fields[8])
	return nil
}
