package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type ATRecord struct {
	RecordType                sql.NullString
	UniqueSystemIdentifier    sql.NullInt64
	ULSFileNumber             sql.NullString
	EBFNumber                 sql.NullString
	AttachmentCode            sql.NullString
	AttachmentDescription     sql.NullString
	AttachmentDate            sql.NullTime
	AttachmentFileName        sql.NullString
	AttachmentActionPerformed sql.NullString
}

func (r *ATRecord) FromPipeDelimited(rawFields []string) error {
	if len(rawFields) != ATFieldCount && len(rawFields) != ATFieldCount+1 {
		return fmt.Errorf("expected %d or %d fields, got %d", ATFieldCount, ATFieldCount+1, len(rawFields))
	}

	fields := make([]string, ATFieldCount)

	fields[0] = rawFields[0]
	fields[1] = rawFields[1]
	fields[2] = rawFields[2]
	fields[3] = rawFields[3]
	fields[4] = rawFields[4]
	if len(rawFields) == 10 {
		fields[5] = rawFields[5] + "|" + rawFields[6]
		fields[6] = rawFields[7]
		fields[7] = rawFields[8]
		fields[8] = rawFields[9]
	} else {
		fields[5] = rawFields[5]
		fields[6] = rawFields[6]
		fields[7] = rawFields[7]
		fields[8] = rawFields[8]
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
	r.AttachmentDate, err = fieldToTime(fields[6])
	if err != nil {
		return fmt.Errorf("invalid AttachmentDate: %v", err)
	}
	r.AttachmentFileName = fieldToString(fields[7])
	r.AttachmentActionPerformed = fieldToString(fields[8])
	return nil
}

func (r *ATRecord) Values() []driver.Valuer {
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
