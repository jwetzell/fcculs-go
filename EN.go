package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type ENRecord struct {
	RecordType             sql.NullString
	UniqueSystemIdentifier sql.NullInt64
	ULSFileNumber          sql.NullString
	EBFNumber              sql.NullString
	CallSign               sql.NullString
	EntityType             sql.NullString
	LicenseeId             sql.NullString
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
	LinkedLicenseId        sql.NullInt64
	LinkedCallsign         sql.NullString
}

func (r *ENRecord) FromStrings(fields []string) error {
	if len(fields) != ENFieldCount {
		return fmt.Errorf("expected %d fields, got %d", ENFieldCount, len(fields))
	}

	if fields[0] != "EN" {
		return fmt.Errorf("expected record type EN, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNumber = fieldToString(fields[2])
	r.EBFNumber = fieldToString(fields[3])
	r.CallSign = fieldToString(fields[4])
	r.EntityType = fieldToString(fields[5])
	r.LicenseeId = fieldToString(fields[6])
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

	r.LinkedLicenseId, err = fieldToInt64(fields[28])
	if err != nil {
		return fmt.Errorf("invalid LinkedLicenseId: %v", err)
	}

	r.LinkedCallsign = fieldToString(fields[29])
	return nil
}

func (r ENRecord) Fields() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNumber,
		r.EBFNumber,
		r.CallSign,
		r.EntityType,
		r.LicenseeId,
		r.EntityName,
		r.FirstName,
		r.MI,
		r.LastName,
		r.Suffix,
		r.Phone,
		r.Fax,
		r.Email,
		r.StreetAddress,
		r.City,
		r.State,
		r.ZipCode,
		r.PoBox,
		r.AttentionLine,
		r.Sgin,
		r.Frn,
		r.ApplicantTypeCode,
		r.ApplicantTypeOther,
		r.StatusCode,
		r.StatusDate,
		r.LicCategoryCode,
		r.LinkedLicenseId,
		r.LinkedCallsign,
	}
}
