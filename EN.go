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
	StatusDate             sql.NullTime
	LicCategoryCode        sql.NullString
	LinkedLicenseId        sql.NullInt64
	LinkedCallsign         sql.NullString
}

func (r *ENRecord) FromPipeDelimited(rawFields []string) error {
	if len(rawFields) != ENFieldCount && len(rawFields) != 31 && len(rawFields) != 32 && len(rawFields) != 36 {
		return fmt.Errorf("expected %d or %d or %d or %d fields, got %d", ENFieldCount, 31, 32, 36, len(rawFields))
	}

	if rawFields[0] != "EN" {
		return fmt.Errorf("expected record type EN, got %s", rawFields[0])
	}

	fields := make([]string, len(rawFields))

	switch rawFields[1] {
	case "5106548":
		copy(fields[0:7], rawFields[0:7])
		fields[7] = rawFields[7] + "|" + rawFields[8] + "|" + rawFields[9]
		copy(fields[8:10], rawFields[10:12])
		fields[10] = rawFields[12] + "|" + rawFields[13] + "|" + rawFields[14]
		copy(fields[11:20], rawFields[15:24])
		fields[20] = rawFields[24] + "|" + rawFields[25] + "|" + rawFields[26]
		copy(fields[21:], rawFields[27:])
	case "5199189":
		copy(fields[0:20], rawFields[0:20])
		fields[20] = rawFields[20] + "|" + rawFields[21]
		copy(fields[21:], rawFields[22:])
	case "5280832":
		copy(fields[0:7], rawFields[0:7])
		fields[7] = rawFields[7] + "|" + rawFields[8]
		copy(fields[8:10], rawFields[9:11])
		fields[10] = rawFields[11] + "|" + rawFields[12]
		copy(fields[11:], rawFields[13:])
	default:
		copy(fields, rawFields)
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
	r.StatusDate, err = fieldToTime(fields[26])
	if err != nil {
		return fmt.Errorf("invalid StatusDate: %v", err)
	}
	r.LicCategoryCode = fieldToString(fields[27])

	r.LinkedLicenseId, err = fieldToInt64(fields[28])
	if err != nil {
		return fmt.Errorf("invalid LinkedLicenseId: %v", err)
	}

	r.LinkedCallsign = fieldToString(fields[29])

	return nil
}

func (r ENRecord) Values() []driver.Valuer {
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
