package uls

import (
	"fmt"
	"strconv"
)

type AMRecord struct {
	RecordType               string
	UniqueSystemIdentifier   int
	ULSFileNum               string
	EBFNumber                string
	Callsign                 string
	OperatorClass            string
	GroupCode                string
	RegionCode               int
	TrusteeCallsign          string
	TrusteeIndicator         string
	PhysicianCertification   string
	VESignature              string
	SystematicCallsignChange string
	VanityCallsignChange     string
	VanityRelationship       string
	PreviousCallsign         string
	PreviousOperatorClass    string
	TrusteeName              string
}

func (r *AMRecord) FromFields(fields []string) error {
	if len(fields) < AMFieldCount {
		return fmt.Errorf("expected %d fields, got %d", AMFieldCount, len(fields))
	}

	if fields[0] != "AM" {
		return fmt.Errorf("expected record type AM, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNum = fields[2]
	r.EBFNumber = fields[3]
	r.Callsign = fields[4]
	r.OperatorClass = fields[5]
	r.GroupCode = fields[6]

	field7Int, err := strconv.Atoi(fields[7])
	if err != nil {
		return fmt.Errorf("invalid RegionCode: %v", err)
	}
	r.RegionCode = field7Int

	r.TrusteeCallsign = fields[8]
	r.TrusteeIndicator = fields[9]
	r.PhysicianCertification = fields[10]
	r.VESignature = fields[11]
	r.SystematicCallsignChange = fields[12]
	r.VanityCallsignChange = fields[13]
	r.VanityRelationship = fields[14]
	r.PreviousCallsign = fields[15]
	r.PreviousOperatorClass = fields[16]
	r.TrusteeName = fields[17]
	return nil
}
