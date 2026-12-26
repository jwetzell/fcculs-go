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

	fields := make([]string, VCFieldCount)

	fields[0] = parts[0]
	fields[1] = parts[1]
	fields[2] = parts[2]
	fields[3] = parts[3]
	fields[4] = parts[4]
	if len(parts) == 7 {
		slog.Debug("broken record encountered", "parts", parts)
		fields[5] = parts[5] + "|" + parts[6]
		slog.Debug("broken record corrected", "fields", fields)
	} else {
		fields[5] = parts[5]
	}
	return r.FromFields(fields)
}

func (r *VCRecord) FromFields(fields []string) error {
	if len(fields) < VCFieldCount {
		return fmt.Errorf("expected %d fields, got %d", VCFieldCount, len(fields))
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
