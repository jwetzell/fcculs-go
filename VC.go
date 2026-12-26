package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"log/slog"
	"strings"
)

type VCRecord struct {
	RecordType             sql.NullString
	UniqueSystemIdentifier sql.NullInt64
	ULSFileNumber          sql.NullString
	EBFNumber              sql.NullString
	RequestSequence        sql.NullInt64
	CallsignRequested      sql.NullString
}

func (r *VCRecord) FromLine(line string) error {
	parts := strings.Split(strings.TrimSpace(line), "|")

	return r.FromStrings(parts)
}

func (r *VCRecord) FromStrings(rawFields []string) error {
	if len(rawFields) != VCFieldCount && len(rawFields) != VCFieldCount+1 {
		return fmt.Errorf("expected %d or %d fields, got %d", VCFieldCount, VCFieldCount+1, len(rawFields))
	}

	fields := make([]string, VCFieldCount)

	fields[0] = rawFields[0]
	fields[1] = rawFields[1]
	fields[2] = rawFields[2]
	fields[3] = rawFields[3]
	fields[4] = rawFields[4]
	if len(rawFields) == 7 {
		slog.Debug("broken record encountered", "rawFields", rawFields)
		fields[5] = rawFields[5] + "|" + rawFields[6]
		slog.Debug("broken record corrected", "fields", fields)
	} else {
		fields[5] = rawFields[5]
	}

	if fields[0] != "VC" {
		return fmt.Errorf("expected record type VC, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNumber = fieldToString(fields[2])
	r.EBFNumber = fieldToString(fields[3])
	r.RequestSequence, err = fieldToInt64(fields[4])
	if err != nil {
		return fmt.Errorf("invalid RequestSequence: %v", err)
	}

	r.CallsignRequested = fieldToString(fields[5])
	return nil
}

func (r *VCRecord) Fields() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNumber,
		r.EBFNumber,
		r.RequestSequence,
		r.CallsignRequested,
	}
}
