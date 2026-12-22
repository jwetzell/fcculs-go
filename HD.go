package uls

import (
	"fmt"
	"strconv"
)

type HDRecord struct {
	RecordType                string
	UniqueSystemIdentifier    int
	ULSFileNumber             string
	EBFNumber                 string
	CallSign                  string
	LicenseStatus             string
	RadioServiceCode          string
	GrantDate                 string
	ExpiredDate               string
	CancellationDate          string
	EligibilityRuleNum        string
	ApplicantTypeCodeReserved string
	Alien                     string
	AlienGovernment           string
	AlienCorporation          string
	AlienOfficer              string
	AlienControl              string
	Revoked                   string
	Convicted                 string
	Adjudged                  string
	InvolvedReserved          string
	CommonCarrier             string
	NonCommonCarrier          string
	PrivateComm               string
	Fixed                     string
	Mobile                    string
	Radiolocation             string
	Satellite                 string
	DevelopmentalOrSta        string
	InterconnectedService     string
	CertifierFirstName        string
	CertifierMi               string
	CertifierLastName         string
	CertifierSuffix           string
	CertifierTitle            string
	Sex                       string
	AfricanAmerican           string
	NativeAmerican            string
	Hawaiian                  string
	Asian                     string
	White                     string
	Ethnicity                 string
	EffectiveDate             string
	LastActionDate            string
	AuctionID                 int
	RegStatBroadServ          string
	BandManager               string
	TypeServBroadServ         string
	AlienRuling               string
	LicenseeNameChange        string
	WhitespaceInd             string
	AdditionalCertChoice      string
	AdditionalCertAnswer      string
	DiscontinuationInd        string
	RegulatoryComplianceInd   string
	EligibilityCert900        string
	TransitionPlanCert900     string
	ReturnSpectrumCert900     string
	PaymentCert900            string
}

func (r *HDRecord) FromFields(fields []string) error {
	if len(fields) < HDFieldCount {
		return fmt.Errorf("expected %d fields, got %d", HDFieldCount, len(fields))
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

	r.ULSFileNumber = fields[2]
	r.EBFNumber = fields[3]
	r.CallSign = fields[4]
	r.LicenseStatus = fields[5]
	r.RadioServiceCode = fields[6]
	r.GrantDate = fields[7]
	r.ExpiredDate = fields[8]
	r.CancellationDate = fields[9]
	r.EligibilityRuleNum = fields[10]
	r.ApplicantTypeCodeReserved = fields[11]
	r.Alien = fields[12]
	r.AlienGovernment = fields[13]
	r.AlienCorporation = fields[14]
	r.AlienOfficer = fields[15]
	r.AlienControl = fields[16]
	r.Revoked = fields[17]
	r.Convicted = fields[18]
	r.Adjudged = fields[19]
	r.InvolvedReserved = fields[20]
	r.CommonCarrier = fields[21]
	r.NonCommonCarrier = fields[22]
	r.PrivateComm = fields[23]
	r.Fixed = fields[24]
	r.Mobile = fields[25]
	r.Radiolocation = fields[26]
	r.Satellite = fields[27]
	r.DevelopmentalOrSta = fields[28]
	r.InterconnectedService = fields[29]
	r.CertifierFirstName = fields[30]
	r.CertifierMi = fields[31]
	r.CertifierLastName = fields[32]
	r.CertifierSuffix = fields[33]
	r.CertifierTitle = fields[34]
	r.Sex = fields[35]
	r.AfricanAmerican = fields[36]
	r.NativeAmerican = fields[37]
	r.Hawaiian = fields[38]
	r.Asian = fields[39]
	r.White = fields[40]
	r.Ethnicity = fields[41]
	r.EffectiveDate = fields[42]
	r.LastActionDate = fields[43]
	field44Int, err := strconv.Atoi(fields[44])
	if err != nil {
		return fmt.Errorf("invalid AuctionID: %v", err)
	}
	r.AuctionID = field44Int
	r.RegStatBroadServ = fields[45]
	r.BandManager = fields[46]
	r.TypeServBroadServ = fields[47]
	r.AlienRuling = fields[48]
	r.LicenseeNameChange = fields[49]
	r.WhitespaceInd = fields[50]
	r.AdditionalCertChoice = fields[51]
	r.AdditionalCertAnswer = fields[52]
	r.DiscontinuationInd = fields[53]
	r.RegulatoryComplianceInd = fields[54]
	r.EligibilityCert900 = fields[55]
	r.TransitionPlanCert900 = fields[56]
	r.ReturnSpectrumCert900 = fields[57]
	r.PaymentCert900 = fields[58]

	return nil
}
