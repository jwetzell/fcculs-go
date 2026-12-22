package uls

import (
	"fmt"
	"strconv"
)

type ADRecord struct {
	RecordType                   string
	UniqueSystemIdentifier       int
	ULSFileNum                   string
	EBFNumber                    string
	ApplicationPurpose           string
	ApplicationStatus            string
	ApplicationFeeExempt         string
	RegulatoryFeeExempt          string
	Source                       string
	RequestedExpirationDateMmdd  string
	ReceiptDate                  string
	NotificationCode             string
	NotificationDate             string
	ExpandingAreaOrContour       string
	ChangeType                   string
	OriginalApplicationPurpose   string
	RequestingAWaiver            string
	HowManyWaiversRequested      int
	AnyAttachments               string
	NumberOfRequestedSIDs        int
	FeeControlNum                string
	DateEntered                  string
	Reason                       string
	FrequencyCoordinationIndicat string
	EmergencySta                 string
	OverallChangeType            string
	SlowGrowthInd                string
	PreviousWaiver               string
	WaiverDeferralFee            string
	HasTermPendingInd            string
	UseOfService                 string
}

func (r *ADRecord) FromFields(fields []string) error {
	if len(fields) < ADFieldCount {
		return fmt.Errorf("expected %d fields, got %d", ADFieldCount, len(fields))
	}

	if fields[0] != "AD" {
		return fmt.Errorf("expected record type AD, got %s", fields[0])
	}

	r.RecordType = fields[0]
	var err error
	r.UniqueSystemIdentifier, err = strconv.Atoi(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNum = fields[2]
	r.EBFNumber = fields[3]
	r.ApplicationPurpose = fields[4]
	r.ApplicationStatus = fields[5]
	r.ApplicationFeeExempt = fields[6]
	r.RegulatoryFeeExempt = fields[7]
	r.Source = fields[8]
	r.RequestedExpirationDateMmdd = fields[9]
	r.ReceiptDate = fields[10]
	r.NotificationCode = fields[11]
	r.NotificationDate = fields[12]
	r.ExpandingAreaOrContour = fields[13]
	r.ChangeType = fields[14]
	r.OriginalApplicationPurpose = fields[15]
	r.RequestingAWaiver = fields[16]
	field17Int, err := strconv.Atoi(fields[17])
	if err != nil {
		return fmt.Errorf("invalid HowManyWaiversRequested: %v", err)
	}
	r.HowManyWaiversRequested = field17Int
	r.AnyAttachments = fields[18]
	field19Int, err := strconv.Atoi(fields[19])
	if err != nil {
		return fmt.Errorf("invalid NumberOfRequestedSIDs: %v", err)
	}
	r.NumberOfRequestedSIDs = field19Int
	r.FeeControlNum = fields[20]
	r.DateEntered = fields[21]
	r.Reason = fields[22]
	r.FrequencyCoordinationIndicat = fields[23]
	r.EmergencySta = fields[24]
	r.OverallChangeType = fields[25]
	r.SlowGrowthInd = fields[26]
	r.PreviousWaiver = fields[27]
	r.WaiverDeferralFee = fields[28]
	r.HasTermPendingInd = fields[29]
	r.UseOfService = fields[30]
	return nil
}
