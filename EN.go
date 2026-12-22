package uls

import (
	"fmt"
	"strconv"
)

type ENRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNumber          string
	EBFNumber              string
	CallSign               string
	EntityType             string
	LicenseeID             string
	EntityName             string
	FirstName              string
	MI                     string
	LastName               string
	Suffix                 string
	Phone                  string
	Fax                    string
	Email                  string
	StreetAddress          string
	City                   string
	State                  string
	ZipCode                string
	PoBox                  string
	AttentionLine          string
	Sgin                   string
	Frn                    string
	ApplicantTypeCode      string
	ApplicantTypeOther     string
	StatusCode             string
	StatusDate             string
	LicCategoryCode        string
	LinkedLicenseID        int
	LinkedCallsign         string
}

func (r *ENRecord) FromFields(fields []string) error {
	if len(fields) < ENFieldCount {
		return fmt.Errorf("expected %d fields, got %d", ENFieldCount, len(fields))
	}

	if fields[0] != "EN" {
		return fmt.Errorf("expected record type EN, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNumber = fields[2]
	r.EBFNumber = fields[3]
	r.CallSign = fields[4]
	r.EntityType = fields[5]
	r.LicenseeID = fields[6]
	r.EntityName = fields[7]
	r.FirstName = fields[8]
	r.MI = fields[9]
	r.LastName = fields[10]
	r.Suffix = fields[11]
	r.Phone = fields[12]
	r.Fax = fields[13]
	r.Email = fields[14]
	r.StreetAddress = fields[15]
	r.City = fields[16]
	r.State = fields[17]
	r.ZipCode = fields[18]
	r.PoBox = fields[19]
	r.AttentionLine = fields[20]
	r.Sgin = fields[21]
	r.Frn = fields[22]
	r.ApplicantTypeCode = fields[23]
	r.ApplicantTypeOther = fields[24]
	r.StatusCode = fields[25]
	r.StatusDate = fields[26]
	r.LicCategoryCode = fields[27]

	field28Int, err := strconv.Atoi(fields[28])
	if err != nil {
		return fmt.Errorf("invalid LinkedLicenseID: %v", err)
	}
	r.LinkedLicenseID = field28Int

	r.LinkedCallsign = fields[29]
	return nil
}
