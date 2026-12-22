package uls

import (
	"fmt"
	"strconv"
)

type HSRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNum             string
	Callsign               string
	LogDate                string
	Code                   string
}

func (r *HSRecord) FromFields(fields []string) error {
	if len(fields) < HSFieldCount {
		return fmt.Errorf("expected %d fields, got %d", HSFieldCount, len(fields))
	}

	if fields[0] != "HS" {
		return fmt.Errorf("expected record type HS, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNum = fields[2]
	r.Callsign = fields[3]
	r.LogDate = fields[4]
	r.Code = fields[5]
	return nil
}
