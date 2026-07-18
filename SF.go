package uls

import (
	"database/sql"
	"fmt"
	"strconv"
)

type SFRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNumber          sql.NullString
	EBFNumber              sql.NullString
	Callsign               sql.NullString
	LicFreeformCondType    sql.NullString
	UniqueLicFreeformID    sql.NullInt32
	SequenceNumber         sql.NullInt32
	LicFreeformCondition   sql.NullString
	StatusCode             sql.NullString
	StatusDate             sql.NullString
}

func (r *SFRecord) FromFields(fields []string) error {
	if len(fields) < 11 {
		return fmt.Errorf("expected 11 fields, got %d", len(fields))
	}

	if fields[0] != "SF" {
		return fmt.Errorf("expected record type SF, got %s", fields[0])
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
	r.LicFreeformCondType = fieldToString(fields[5])
	r.UniqueLicFreeformID, err = fieldToInt32(fields[6])
	if err != nil {
		return fmt.Errorf("invalid UniqueLicFreeformID: %v", err)
	}

	r.SequenceNumber, err = fieldToInt32(fields[7])
	if err != nil {
		return fmt.Errorf("invalid SequenceNumber: %v", err)
	}

	r.LicFreeformCondition = fieldToString(fields[8])
	r.StatusCode = fieldToString(fields[9])
	r.StatusDate = fieldToString(fields[10])
	return nil
}
