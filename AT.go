package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"log/slog"
	"strings"
)

type ATRecord struct {
	RecordType                sql.NullString
	UniqueSystemIdentifier    sql.NullInt64
	ULSFileNumber             sql.NullString
	EBFNumber                 sql.NullString
	AttachmentCode            sql.NullString
	AttachmentDescription     sql.NullString
	AttachmentDate            sql.NullString
	AttachmentFileName        sql.NullString
	AttachmentActionPerformed sql.NullString
}

func (r *ATRecord) FromLine(line string) error {
	parts := strings.Split(line, "|")

	fields := make([]string, ATFieldCount)

	fields[0] = parts[0]
	fields[1] = parts[1]
	fields[2] = parts[2]
	fields[3] = parts[3]
	fields[4] = parts[4]
	if len(parts) == 10 {
		slog.Debug("broken record encountered", "parts", parts)
		fields[5] = parts[5] + "|" + parts[6]
		fields[6] = parts[7]
		fields[7] = parts[8]
		fields[8] = parts[9]
		slog.Debug("broken record corrected", "fields", fields)
	} else {
		fields[5] = parts[5]
		fields[6] = parts[6]
		fields[7] = parts[7]
		fields[8] = parts[8]
	}
	return r.FromFields(fields)
}

func (r *ATRecord) FromFields(fields []string) error {
	if len(fields) < ATFieldCount {
		return fmt.Errorf("expected %d fields, got %d", ATFieldCount, len(fields))
	}

	if fields[0] != "AT" {
		return fmt.Errorf("expected record type AT, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNumber = fieldToString(fields[2])
	r.EBFNumber = fieldToString(fields[3])
	r.AttachmentCode = fieldToString(fields[4])
	r.AttachmentDescription = fieldToString(fields[5])
	r.AttachmentDate = fieldToString(fields[6])
	r.AttachmentFileName = fieldToString(fields[7])
	r.AttachmentActionPerformed = fieldToString(fields[8])
	return nil
}

func (r *ATRecord) Fields() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNumber,
		r.EBFNumber,
		r.AttachmentCode,
		r.AttachmentDescription,
		r.AttachmentDate,
		r.AttachmentFileName,
		r.AttachmentActionPerformed,
	}
}
