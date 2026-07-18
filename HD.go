package uls

import (
	"database/sql"
	"fmt"
	"strconv"
)

type HDRecord struct {
	RecordType                string
	UniqueSystemIdentifier    int
	ULSFileNumber             sql.NullString
	EBFNumber                 sql.NullString
	CallSign                  sql.NullString
	LicenseStatus             sql.NullString
	RadioServiceCode          sql.NullString
	GrantDate                 sql.NullString
	ExpiredDate               sql.NullString
	CancellationDate          sql.NullString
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
	EffectiveDate             sql.NullString
	LastActionDate            sql.NullString
	AuctionID                 sql.NullInt32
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

func (r *HDRecord) FromFields(fields []string) error {
	if len(fields) < 59 {
		return fmt.Errorf("expected 59 fields, got %d", len(fields))
	}

	if fields[0] != "HD" {
		return fmt.Errorf("expected record type HD, got %s", fields[0])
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
	r.LicenseStatus = fieldToString(fields[5])
	r.RadioServiceCode = fieldToString(fields[6])
	r.GrantDate = fieldToString(fields[7])
	r.ExpiredDate = fieldToString(fields[8])
	r.CancellationDate = fieldToString(fields[9])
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
	r.EffectiveDate = fieldToString(fields[42])
	r.LastActionDate = fieldToString(fields[43])
	r.AuctionID, err = fieldToInt32(fields[44])
	if err != nil {
		return fmt.Errorf("invalid AuctionID: %v", err)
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
