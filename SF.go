package uls

import (
	"fmt"
	"strconv"
)

type SFRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNumber          string
	EBFNumber              string
	Callsign               string
	LicFreeformCondType    string
	UniqueLicFreeformID    int
	SequenceNumber         int
	LicFreeformCondition   string
	StatusCode             string
	StatusDate             string
}

func (r *SFRecord) FromFields(fields []string) error {
	if len(fields) < SFFieldCount {
		return fmt.Errorf("expected %d fields, got %d", SFFieldCount, len(fields))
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

	r.ULSFileNumber = fields[2]
	r.EBFNumber = fields[3]
	r.Callsign = fields[4]
	r.LicFreeformCondType = fields[5]
	field6Int, err := strconv.Atoi(fields[6])
	if err != nil {
		return fmt.Errorf("invalid UniqueLicFreeformID: %v", err)
	}
	r.UniqueLicFreeformID = field6Int
	field7Int, err := strconv.Atoi(fields[7])
	if err != nil {
		return fmt.Errorf("invalid SequenceNumber: %v", err)
	}
	r.SequenceNumber = field7Int

	r.LicFreeformCondition = fields[8]
	r.StatusCode = fields[9]
	r.StatusDate = fields[10]
	return nil
}
