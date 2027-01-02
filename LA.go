package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type LARecord struct {
	RecordType             sql.NullString
	UniqueSystemIdentifier sql.NullInt64
	Callsign               sql.NullString
	AttachmentCode         sql.NullString
	AttachmentDesc         sql.NullString
	AttachmentDate         sql.NullTime
	AttachmentFilename     sql.NullString
	ActionPerformed        sql.NullString
}

func (r *LARecord) FromPipeDelimited(fields []string) error {
	if len(fields) != 8 {
		return fmt.Errorf("expected 8 fields, got %d", len(fields))
	}

	if fields[0] != "LA" {
		return fmt.Errorf("expected record type LA, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}
	r.Callsign = fieldToString(fields[2])
	r.AttachmentCode = fieldToString(fields[3])
	r.AttachmentDesc = fieldToString(fields[4])
	r.AttachmentDate, err = fieldToTime(fields[5])
	if err != nil {
		return fmt.Errorf("invalid AttachmentDate: %v", err)
	}
	r.AttachmentFilename = fieldToString(fields[6])
	r.ActionPerformed = fieldToString(fields[7])
	return nil
}

func (r LARecord) Values() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.Callsign,
		r.AttachmentCode,
		r.AttachmentDesc,
		r.AttachmentDate,
		r.AttachmentFilename,
		r.ActionPerformed,
	}
}
