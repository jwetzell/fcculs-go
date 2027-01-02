package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type HDRecord struct {
	RecordType                sql.NullString
	UniqueSystemIdentifier    sql.NullInt64
	ULSFileNumber             sql.NullString
	EBFNumber                 sql.NullString
	CallSign                  sql.NullString
	LicenseStatus             sql.NullString
	RadioServiceCode          sql.NullString
	GrantDate                 sql.NullTime
	ExpiredDate               sql.NullTime
	CancellationDate          sql.NullTime
	EligibilityRuleNum        sql.NullString
	ApplicantTypeCodeReserved sql.NullString
	Alien                     sql.NullString
	AlienGovernment           sql.NullString
	AlienCorporation          sql.NullString
	AlienOfficer              sql.NullString
	AlienControl              sql.NullString
	Revoked                   sql.NullString
	Convicted                 sql.NullString
	Adjudged                  sql.NullString
	InvolvedReserved          sql.NullString
	CommonCarrier             sql.NullString
	NonCommonCarrier          sql.NullString
	PrivateComm               sql.NullString
	Fixed                     sql.NullString
	Mobile                    sql.NullString
	Radiolocation             sql.NullString
	Satellite                 sql.NullString
	DevelopmentalOrSta        sql.NullString
	InterconnectedService     sql.NullString
	CertifierFirstName        sql.NullString
	CertifierMi               sql.NullString
	CertifierLastName         sql.NullString
	CertifierSuffix           sql.NullString
	CertifierTitle            sql.NullString
	Sex                       sql.NullString
	AfricanAmerican           sql.NullString
	NativeAmerican            sql.NullString
	Hawaiian                  sql.NullString
	Asian                     sql.NullString
	White                     sql.NullString
	Ethnicity                 sql.NullString
	EffectiveDate             sql.NullTime
	LastActionDate            sql.NullTime
	AuctionId                 sql.NullInt64
	RegStatBroadServ          sql.NullString
	BandManager               sql.NullString
	TypeServBroadServ         sql.NullString
	AlienRuling               sql.NullString
	LicenseeNameChange        sql.NullString
	WhitespaceInd             sql.NullString
	AdditionalCertChoice      sql.NullString
	AdditionalCertAnswer      sql.NullString
	DiscontinuationInd        sql.NullString
	RegulatoryComplianceInd   sql.NullString
	EligibilityCert900        sql.NullString
	TransitionPlanCert900     sql.NullString
	ReturnSpectrumCert900     sql.NullString
	PaymentCert900            sql.NullString
}

func (r *HDRecord) FromPipeDelimited(rawFields []string) error {
	if len(rawFields) != HDFieldCount && len(rawFields) != 60 && len(rawFields) != 61 {
		return fmt.Errorf("expected %d or %d or %d fields, got %d", HDFieldCount, 60, 61, len(rawFields))
	}
	fields := make([]string, HDFieldCount)

	if rawFields[0] != "HD" {
		return fmt.Errorf("expected record type HD, got %s", rawFields[0])
	}

	// NOTE(jwetzell): lookup by UniqueSystemIdentifier
	switch rawFields[1] {
	// NOTE(jwetzell): records with a | in the CertifierTitle field
	case "5311353", "13141547", "5194381", "5406201", "13141548", "16360837", "15609934", "16022581", "16027446":
		copy(fields[0:34], rawFields[0:34])
		fields[34] = rawFields[34] + "|" + rawFields[35]
		copy(fields[36:], rawFields[37:])
	// NOTE(jwetzell): records with a | in the CertifierLastName field
	case "5106548":
		copy(fields[0:32], rawFields[0:32])
		fields[32] = rawFields[32] + "|" + rawFields[33] + "|" + rawFields[34]
		copy(fields[33:], rawFields[35:])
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
	r.LicenseStatus = fieldToString(fields[5])
	r.RadioServiceCode = fieldToString(fields[6])
	r.GrantDate, err = fieldToTime(fields[7])
	if err != nil {
		return fmt.Errorf("invalid GrantDate: %v", err)
	}
	r.ExpiredDate, err = fieldToTime(fields[8])
	if err != nil {
		return fmt.Errorf("invalid ExpiredDate: %v", err)
	}
	r.CancellationDate, err = fieldToTime(fields[9])
	if err != nil {
		return fmt.Errorf("invalid CancellationDate: %v", err)
	}
	r.EligibilityRuleNum = fieldToString(fields[10])
	r.ApplicantTypeCodeReserved = fieldToString(fields[11])
	r.Alien = fieldToString(fields[12])
	r.AlienGovernment = fieldToString(fields[13])
	r.AlienCorporation = fieldToString(fields[14])
	r.AlienOfficer = fieldToString(fields[15])
	r.AlienControl = fieldToString(fields[16])
	r.Revoked = fieldToString(fields[17])
	r.Convicted = fieldToString(fields[18])
	r.Adjudged = fieldToString(fields[19])
	r.InvolvedReserved = fieldToString(fields[20])
	r.CommonCarrier = fieldToString(fields[21])
	r.NonCommonCarrier = fieldToString(fields[22])
	r.PrivateComm = fieldToString(fields[23])
	r.Fixed = fieldToString(fields[24])
	r.Mobile = fieldToString(fields[25])
	r.Radiolocation = fieldToString(fields[26])
	r.Satellite = fieldToString(fields[27])
	r.DevelopmentalOrSta = fieldToString(fields[28])
	r.InterconnectedService = fieldToString(fields[29])
	r.CertifierFirstName = fieldToString(fields[30])
	r.CertifierMi = fieldToString(fields[31])
	r.CertifierLastName = fieldToString(fields[32])
	r.CertifierSuffix = fieldToString(fields[33])
	r.CertifierTitle = fieldToString(fields[34])
	r.Sex = fieldToString(fields[35])
	r.AfricanAmerican = fieldToString(fields[36])
	r.NativeAmerican = fieldToString(fields[37])
	r.Hawaiian = fieldToString(fields[38])
	r.Asian = fieldToString(fields[39])
	r.White = fieldToString(fields[40])
	r.Ethnicity = fieldToString(fields[41])
	r.EffectiveDate, err = fieldToTime(fields[42])
	if err != nil {
		return fmt.Errorf("invalid EffectiveDate: %v", err)
	}
	r.LastActionDate, err = fieldToTime(fields[43])
	if err != nil {
		return fmt.Errorf("invalid LastActionDate: %v", err)
	}
	r.AuctionId, err = fieldToInt64(fields[44])
	if err != nil {
		return fmt.Errorf("invalid AuctionId: %v", err)
	}
	r.RegStatBroadServ = fieldToString(fields[45])
	r.BandManager = fieldToString(fields[46])
	r.TypeServBroadServ = fieldToString(fields[47])
	r.AlienRuling = fieldToString(fields[48])
	r.LicenseeNameChange = fieldToString(fields[49])
	r.WhitespaceInd = fieldToString(fields[50])
	r.AdditionalCertChoice = fieldToString(fields[51])
	r.AdditionalCertAnswer = fieldToString(fields[52])
	r.DiscontinuationInd = fieldToString(fields[53])
	r.RegulatoryComplianceInd = fieldToString(fields[54])
	r.EligibilityCert900 = fieldToString(fields[55])
	r.TransitionPlanCert900 = fieldToString(fields[56])
	r.ReturnSpectrumCert900 = fieldToString(fields[57])
	r.PaymentCert900 = fieldToString(fields[58])

	return nil
}

func (r HDRecord) Values() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNumber,
		r.EBFNumber,
		r.CallSign,
		r.LicenseStatus,
		r.RadioServiceCode,
		r.GrantDate,
		r.ExpiredDate,
		r.CancellationDate,
		r.EligibilityRuleNum,
		r.ApplicantTypeCodeReserved,
		r.Alien,
		r.AlienGovernment,
		r.AlienCorporation,
		r.AlienOfficer,
		r.AlienControl,
		r.Revoked,
		r.Convicted,
		r.Adjudged,
		r.InvolvedReserved,
		r.CommonCarrier,
		r.NonCommonCarrier,
		r.PrivateComm,
		r.Fixed,
		r.Mobile,
		r.Radiolocation,
		r.Satellite,
		r.DevelopmentalOrSta,
		r.InterconnectedService,
		r.CertifierFirstName,
		r.CertifierMi,
		r.CertifierLastName,
		r.CertifierSuffix,
		r.CertifierTitle,
		r.Sex,
		r.AfricanAmerican,
		r.NativeAmerican,
		r.Hawaiian,
		r.Asian,
		r.White,
		r.Ethnicity,
		r.EffectiveDate,
		r.LastActionDate,
		r.AuctionId,
		r.RegStatBroadServ,
		r.BandManager,
		r.TypeServBroadServ,
		r.AlienRuling,
		r.LicenseeNameChange,
		r.WhitespaceInd,
		r.AdditionalCertChoice,
		r.AdditionalCertAnswer,
		r.DiscontinuationInd,
		r.RegulatoryComplianceInd,
		r.EligibilityCert900,
		r.TransitionPlanCert900,
		r.ReturnSpectrumCert900,
		r.PaymentCert900,
	}
}
