package uls

import (
	"fmt"
	"strconv"
)

type SCRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNumber          string
	EBFNumber              string
	Callsign               string
	SpecialConditionType   string
	SpecialConditionCode   int
	StatusCode             string
	StatusDate             string
}

func (r *SCRecord) FromFields(fields []string) error {
	if len(fields) < SCFieldCount {
		return fmt.Errorf("expected %d fields, got %d", SCFieldCount, len(fields))
	}

	if fields[0] != "SC" {
		return fmt.Errorf("expected record type SC, got %s", fields[0])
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
	r.SpecialConditionType = fields[5]
	field6Int, err := strconv.Atoi(fields[6])
	if err != nil {
		return fmt.Errorf("invalid SpecialConditionCode: %v", err)
	}
	r.SpecialConditionCode = field6Int
	r.StatusCode = fields[7]
	r.StatusDate = fields[8]
	return nil
}
