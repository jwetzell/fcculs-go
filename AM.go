package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type AMRecord struct {
	RecordType               sql.NullString
	UniqueSystemIdentifier   sql.NullInt64
	ULSFileNum               sql.NullString
	EBFNumber                sql.NullString
	Callsign                 sql.NullString
	OperatorClass            sql.NullString
	GroupCode                sql.NullString
	RegionCode               sql.NullInt64
	TrusteeCallsign          sql.NullString
	TrusteeIndicator         sql.NullString
	PhysicianCertification   sql.NullString
	VESignature              sql.NullString
	SystematicCallsignChange sql.NullString
	VanityCallsignChange     sql.NullString
	VanityRelationship       sql.NullString
	PreviousCallsign         sql.NullString
	PreviousOperatorClass    sql.NullString
	TrusteeName              sql.NullString
}

func (r *AMRecord) FromPipeDelimited(fields []string) error {
	if len(fields) != AMFieldCount {
		return fmt.Errorf("expected %d fields, got %d", AMFieldCount, len(fields))
	}

	if fields[0] != "AM" {
		return fmt.Errorf("expected record type AM, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNum = fieldToString(fields[2])
	r.EBFNumber = fieldToString(fields[3])
	r.Callsign = fieldToString(fields[4])
	r.OperatorClass = fieldToString(fields[5])
	r.GroupCode = fieldToString(fields[6])

	r.RegionCode, err = fieldToInt64(fields[7])
	if err != nil {
		return fmt.Errorf("invalid RegionCode: %v", err)
	}

	r.TrusteeCallsign = fieldToString(fields[8])
	r.TrusteeIndicator = fieldToString(fields[9])
	r.PhysicianCertification = fieldToString(fields[10])
	r.VESignature = fieldToString(fields[11])
	r.SystematicCallsignChange = fieldToString(fields[12])
	r.VanityCallsignChange = fieldToString(fields[13])
	r.VanityRelationship = fieldToString(fields[14])
	r.PreviousCallsign = fieldToString(fields[15])
	r.PreviousOperatorClass = fieldToString(fields[16])
	r.TrusteeName = fieldToString(fields[17])
	return nil
}

func (r AMRecord) Values() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNum,
		r.EBFNumber,
		r.Callsign,
		r.OperatorClass,
		r.GroupCode,
		r.RegionCode,
		r.TrusteeCallsign,
		r.TrusteeIndicator,
		r.PhysicianCertification,
		r.VESignature,
		r.SystematicCallsignChange,
		r.VanityCallsignChange,
		r.VanityRelationship,
		r.PreviousCallsign,
		r.PreviousOperatorClass,
		r.TrusteeName,
	}
}
