package uls

import (
	"fmt"
	"strconv"
)

type ATRecord struct {
	RecordType                string
	UniqueSystemIdentifier    int
	ULSFileNum                string
	EBFNumber                 string
	AttachmentCode            string
	AttachmentDescription     string
	AttachmentDate            string
	AttachmentFileName        string
	AttachmentActionPerformed string
}

func (r *ATRecord) FromFields(fields []string) error {
	if len(fields) < ATFieldCount {
		return fmt.Errorf("expected %d fields, got %d", ATFieldCount, len(fields))
	}

	if fields[0] != "AT" {
		return fmt.Errorf("expected record type AT, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNum = fields[2]
	r.EBFNumber = fields[3]
	r.AttachmentCode = fields[4]
	r.AttachmentDescription = fields[5]
	r.AttachmentDate = fields[6]
	r.AttachmentFileName = fields[7]
	r.AttachmentActionPerformed = fields[8]
	return nil
}
