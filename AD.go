package uls

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type ADRecord struct {
	RecordType                   sql.NullString
	UniqueSystemIdentifier       sql.NullInt64
	ULSFileNumber                sql.NullString
	EBFNumber                    sql.NullString
	ApplicationPurpose           sql.NullString
	ApplicationStatus            sql.NullString
	ApplicationFeeExempt         sql.NullString
	RegulatoryFeeExempt          sql.NullString
	Source                       sql.NullString
	RequestedExpirationDateMMDD  sql.NullTime
	ReceiptDate                  sql.NullTime
	NotificationCode             sql.NullString
	NotificationDate             sql.NullTime
	ExpandingAreaOrContour       sql.NullString
	ChangeType                   sql.NullString
	OriginalApplicationPurpose   sql.NullString
	RequestingAWaiver            sql.NullString
	HowManyWaiversRequested      sql.NullInt64
	AnyAttachments               sql.NullString
	NumberOfRequestedSIDs        sql.NullInt64
	FeeControlNum                sql.NullString
	DateEntered                  sql.NullTime
	Reason                       sql.NullString
	FrequencyCoordinationIndicat sql.NullString
	EmergencySta                 sql.NullString
	OverallChangeType            sql.NullString
	SlowGrowthInd                sql.NullString
	PreviousWaiver               sql.NullString
	WaiverDeferralFee            sql.NullString
	HasTermPendingInd            sql.NullString
	UseOfService                 sql.NullString
}

func (r *ADRecord) FromPipeDelimited(fields []string) error {
	if len(fields) != ADFieldCount {
		return fmt.Errorf("expected %d fields, got %d", ADFieldCount, len(fields))
	}

	if fields[0] != "AD" {
		return fmt.Errorf("expected record type AD, got %s", fields[0])
	}

	r.RecordType = fieldToString(fields[0])
	var err error
	r.UniqueSystemIdentifier, err = fieldToInt64(fields[1])
	if err != nil {
		return fmt.Errorf("invalid UniqueSystemIdentifier: %v", err)
	}

	r.ULSFileNumber = fieldToString(fields[2])
	r.EBFNumber = fieldToString(fields[3])
	r.ApplicationPurpose = fieldToString(fields[4])
	r.ApplicationStatus = fieldToString(fields[5])
	r.ApplicationFeeExempt = fieldToString(fields[6])
	r.RegulatoryFeeExempt = fieldToString(fields[7])
	r.Source = fieldToString(fields[8])
	r.RequestedExpirationDateMMDD, err = fieldToTime(fields[9])
	if err != nil {
		return fmt.Errorf("invalid RequestedExpirationDateMMDD: %v", err)
	}
	r.ReceiptDate, err = fieldToTime(fields[10])
	if err != nil {
		return fmt.Errorf("invalid ReceiptDate: %v", err)
	}
	r.NotificationCode = fieldToString(fields[11])
	r.NotificationDate, err = fieldToTime(fields[12])
	if err != nil {
		return fmt.Errorf("invalid NotificationDate: %v", err)
	}
	r.ExpandingAreaOrContour = fieldToString(fields[13])
	r.ChangeType = fieldToString(fields[14])
	r.OriginalApplicationPurpose = fieldToString(fields[15])
	r.RequestingAWaiver = fieldToString(fields[16])
	r.HowManyWaiversRequested, err = fieldToInt64(fields[17])
	if err != nil {
		return fmt.Errorf("invalid HowManyWaiversRequested: %v", err)
	}
	r.AnyAttachments = fieldToString(fields[18])
	r.NumberOfRequestedSIDs, err = fieldToInt64(fields[19])
	if err != nil {
		return fmt.Errorf("invalid NumberOfRequestedSIDs: %v", err)
	}
	r.FeeControlNum = fieldToString(fields[20])
	r.DateEntered, err = fieldToTime(fields[21])
	if err != nil {
		return fmt.Errorf("invalid DateEntered: %v", err)
	}
	r.Reason = fieldToString(fields[22])
	r.FrequencyCoordinationIndicat = fieldToString(fields[23])
	r.EmergencySta = fieldToString(fields[24])
	r.OverallChangeType = fieldToString(fields[25])
	r.SlowGrowthInd = fieldToString(fields[26])
	r.PreviousWaiver = fieldToString(fields[27])
	r.WaiverDeferralFee = fieldToString(fields[28])
	r.HasTermPendingInd = fieldToString(fields[29])
	r.UseOfService = fieldToString(fields[30])
	return nil
}

func (r ADRecord) Values() []driver.Valuer {
	return []driver.Valuer{
		r.RecordType,
		r.UniqueSystemIdentifier,
		r.ULSFileNumber,
		r.EBFNumber,
		r.ApplicationPurpose,
		r.ApplicationStatus,
		r.ApplicationFeeExempt,
		r.RegulatoryFeeExempt,
		r.Source,
		r.RequestedExpirationDateMMDD,
		r.ReceiptDate,
		r.NotificationCode,
		r.NotificationDate,
		r.ExpandingAreaOrContour,
		r.ChangeType,
		r.OriginalApplicationPurpose,
		r.RequestingAWaiver,
		r.HowManyWaiversRequested,
		r.AnyAttachments,
		r.NumberOfRequestedSIDs,
		r.FeeControlNum,
		r.DateEntered,
		r.Reason,
		r.FrequencyCoordinationIndicat,
		r.EmergencySta,
		r.OverallChangeType,
		r.SlowGrowthInd,
		r.PreviousWaiver,
		r.WaiverDeferralFee,
		r.HasTermPendingInd,
		r.UseOfService,
	}
}
