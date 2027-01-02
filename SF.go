package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type SFRecord struct {
	RecordType             sql.NullString
	UniqueSystemIdentifier sql.NullInt64
	ULSFileNumber          sql.NullString
	EBFNumber              sql.NullString
	Callsign               sql.NullString
	LicFreeformCondType    sql.NullString
	UniqueLicFreeformId    sql.NullInt64
	SequenceNumber         sql.NullInt64
	LicFreeformCondition   sql.NullString
	StatusCode             sql.NullString
	StatusDate             sql.NullTime
}

func (r *SFRecord) FromPipeDelimited(fields []string) error {
	if len(fields) != SFFieldCount {
		return fmt.Errorf("expected %d fields, got %d", SFFieldCount, len(fields))
	}

	if fields[0] != "SF" {
		return fmt.Errorf("expected record type SF, got %s", fields[0])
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
	r.LicFreeformCondType = fieldToString(fields[5])
	r.UniqueLicFreeformId, err = fieldToInt64(fields[6])
	if err != nil {
		return fmt.Errorf("invalid UniqueLicFreeformID: %v", err)
	}
	r.SequenceNumber, err = fieldToInt64(fields[7])
	if err != nil {
		return fmt.Errorf("invalid SequenceNumber: %v", err)
	}

	r.LicFreeformCondition = fieldToString(fields[8])
	r.StatusCode = fieldToString(fields[9])
	r.StatusDate, err = fieldToTime(fields[10])
	if err != nil {
		return fmt.Errorf("invalid StatusDate: %v", err)
	}
	return nil
}

func (r SFRecord) Values() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNumber,
		r.EBFNumber,
		r.Callsign,
		r.LicFreeformCondType,
		r.UniqueLicFreeformId,
		r.SequenceNumber,
		r.LicFreeformCondition,
		r.StatusCode,
		r.StatusDate,
	}
}
