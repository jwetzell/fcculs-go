package uls

import (
	"database/sql"
	"fmt"
	"strconv"
)

type ENRecord struct {
	RecordType             string
	UniqueSystemIdentifier int
	ULSFileNumber          sql.NullString
	EBFNumber              sql.NullString
	CallSign               sql.NullString
	EntityType             sql.NullString
	LicenseeID             sql.NullString
	EntityName             sql.NullString
	FirstName              sql.NullString
	MI                     sql.NullString
	LastName               sql.NullString
	Suffix                 sql.NullString
	Phone                  sql.NullString
	Fax                    sql.NullString
	Email                  sql.NullString
	StreetAddress          sql.NullString
	City                   sql.NullString
	State                  sql.NullString
	ZipCode                sql.NullString
	PoBox                  sql.NullString
	AttentionLine          sql.NullString
	Sgin                   sql.NullString
	Frn                    sql.NullString
	ApplicantTypeCode      sql.NullString
	ApplicantTypeOther     sql.NullString
	StatusCode             sql.NullString
	StatusDate             sql.NullString
	LicCategoryCode        sql.NullString
	LinkedLicenseID        sql.NullInt32
	LinkedCallsign         sql.NullString
}

func (r *ENRecord) FromFields(fields []string) error {
	if len(fields) < 30 {
		return fmt.Errorf("expected 30 fields, got %d", len(fields))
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

	r.ULSFileNumber = fieldToString(fields[2])
	r.EBFNumber = fieldToString(fields[3])
	r.CallSign = fieldToString(fields[4])
	r.EntityType = fieldToString(fields[5])
	r.LicenseeID = fieldToString(fields[6])
	r.EntityName = fieldToString(fields[7])
	r.FirstName = fieldToString(fields[8])
	r.MI = fieldToString(fields[9])
	r.LastName = fieldToString(fields[10])
	r.Suffix = fieldToString(fields[11])
	r.Phone = fieldToString(fields[12])
	r.Fax = fieldToString(fields[13])
	r.Email = fieldToString(fields[14])
	r.StreetAddress = fieldToString(fields[15])
	r.City = fieldToString(fields[16])
	r.State = fieldToString(fields[17])
	r.ZipCode = fieldToString(fields[18])
	r.PoBox = fieldToString(fields[19])
	r.AttentionLine = fieldToString(fields[20])
	r.Sgin = fieldToString(fields[21])
	r.Frn = fieldToString(fields[22])
	r.ApplicantTypeCode = fieldToString(fields[23])
	r.ApplicantTypeOther = fieldToString(fields[24])
	r.StatusCode = fieldToString(fields[25])
	r.StatusDate = fieldToString(fields[26])
	r.LicCategoryCode = fieldToString(fields[27])

	r.LinkedLicenseID, err = fieldToInt32(fields[28])
	if err != nil {
		return fmt.Errorf("invalid LinkedLicenseID: %v", err)
	}

	r.LinkedCallsign = fieldToString(fields[29])
	return nil
}
