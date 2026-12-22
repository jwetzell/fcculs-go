package uls

import (
	"fmt"
	"strconv"
)

type VCRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNum             string
	EBFNumber              string
	OrderOfPreference      int
	RequestedCallsign      string
}

func (r *VCRecord) FromFields(fields []string) error {
	if len(fields) < VCFieldCount {
		return fmt.Errorf("expected %d fields, got %d", VCFieldCount, len(fields))
	}

	if fields[0] != "VC" {
		return fmt.Errorf("expected record type VC, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNum = fields[2]
	r.EBFNumber = fields[3]
	field4Int, err := strconv.Atoi(fields[4])
	if err != nil {
		return fmt.Errorf("invalid OrderOfPreference: %v", err)
	}
	r.OrderOfPreference = field4Int

	r.RequestedCallsign = fields[5]
	return nil
}
