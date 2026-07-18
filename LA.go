package uls

import (
	"fmt"
	"strconv"
)

type LARecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	Callsign               *string
	AttachmentCode         *string
	AttachmentDesc         *string
	AttachmentDate         *string
	AttachmentFilename     *string
	ActionPerformed        *string
}

func (r *LARecord) FromFields(fields []string) error {
	if len(fields) < 8 {
		return fmt.Errorf("expected 8 fields, got %d", len(fields))
	}

	if fields[0] != "LA" {
		return fmt.Errorf("expected record type LA, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}
	r.Callsign = &fields[2]
	r.AttachmentCode = &fields[3]
	r.AttachmentDesc = &fields[4]
	r.AttachmentDate = &fields[5]
	r.AttachmentFilename = &fields[6]
	r.ActionPerformed = &fields[7]
	return nil
}
