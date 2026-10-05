package main

import (
	"archive/zip"
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	uls "github.com/jwetzell/fcculs-go"
	"github.com/urfave/cli/v3"
	_ "modernc.org/sqlite"
)

func main() {

	cmd := &cli.Command{
		Name:  "uls2sqlite",
		Usage: "process ULS data from FCC into SQLite database",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "uls",
				Value:    "",
				Usage:    "ULS data file path",
				Required: true,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			ulsFile := cmd.String("uls")
			if ulsFile == "" {
				return fmt.Errorf("uls file path is required")
			}

			if !strings.HasSuffix(ulsFile, ".zip") {
				return fmt.Errorf("uls file must end in .zip")
			}

			err := processULS(ctx, ulsFile)
			if err != nil {
				return err
			}
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		panic(err)
	}
}

func processULS(ctx context.Context, ulsFile string) error {
	databaseName := strings.TrimSuffix(ulsFile, ".zip") + ".db"
	db, err := sql.Open("sqlite", databaseName)
	if err != nil {
		return fmt.Errorf("db.sqlite error opening database: %w", err)
	}
	defer db.Close()

	r, err := zip.OpenReader(ulsFile)
	if err != nil {
		return fmt.Errorf("zip.OpenReader error: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		if strings.HasSuffix(f.Name, ".dat") {
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				return fmt.Errorf("begin tx error: %w", err)
			}

			rc, err := f.Open()
			if err != nil {
				return fmt.Errorf("file open error: %w", err)
			}

			records, err := uls.ProcessDAT(rc)
			if err != nil {
				return fmt.Errorf("process DAT error: %w", err)
			}
			rc.Close()
			table := strings.TrimSuffix(f.Name, ".dat")
			fmt.Printf("Found %d records for table %s\n", len(records), table)
			switch table {
			case "AM":
				if len(records) > 0 {
					err := ensureTable(ctx, tx, table)
					if err != nil {
						return err
					}
					for recordIndex, record := range records {
						var amRecord uls.AMRecord
						err := amRecord.FromFields(record)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error processing AM record #%d: %w", recordIndex, err)
						}
						err = insertAMRecord(ctx, tx, &amRecord)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error inserting AM record #%d: %w", recordIndex, err)
						}
					}
				}
			case "CO":
				if len(records) > 0 {
					err := ensureTable(ctx, tx, table)
					if err != nil {
						return err
					}
					for recordIndex, record := range records {
						var coRecord uls.CORecord
						err := coRecord.FromFields(record)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error processing CO record #%d: %w", recordIndex, err)
						}
						err = insertCORecord(ctx, tx, &coRecord)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error inserting CO record #%d: %w", recordIndex, err)
						}
					}
				}
			case "EN":
				if len(records) > 0 {
					err := ensureTable(ctx, tx, table)
					if err != nil {
						return err
					}
					for recordIndex, record := range records {
						var enRecord uls.ENRecord
						err := enRecord.FromFields(record)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error processing EN record #%d: %w", recordIndex, err)
						}
						err = insertENRecord(ctx, tx, &enRecord)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error inserting EN record #%d: %w", recordIndex, err)
						}
					}
				}
			case "HD":
				if len(records) > 0 {
					err := ensureTable(ctx, tx, table)
					if err != nil {
						return err
					}
					for recordIndex, record := range records {
						var hdRecord uls.HDRecord
						err := hdRecord.FromFields(record)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error processing HD record #%d - %s: %w", recordIndex, record, err)
						}
						err = insertHDRecord(ctx, tx, &hdRecord)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error inserting HD record #%d: %w", recordIndex, err)
						}
					}
				}
			case "HS":
				if len(records) > 0 {
					err := ensureTable(ctx, tx, table)
					if err != nil {
						return err
					}
					for recordIndex, record := range records {
						var hsRecord uls.HSRecord
						err := hsRecord.FromFields(record)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error processing HS record #%d: %w", recordIndex, err)
						}
						err = insertHSRecord(ctx, tx, &hsRecord)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error inserting HS record #%d: %w", recordIndex, err)
						}
					}
				}
			case "LA":
				if len(records) > 0 {
					err := ensureTable(ctx, tx, table)
					if err != nil {
						return err
					}
					for recordIndex, record := range records {
						var laRecord uls.LARecord
						err := laRecord.FromFields(record)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error processing LA record #%d: %w", recordIndex, err)
						}
						err = insertLARecord(ctx, tx, &laRecord)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error inserting LA record #%d: %w", recordIndex, err)
						}
					}
				}
			case "SC":
				if len(records) > 0 {
					err := ensureTable(ctx, tx, table)
					if err != nil {
						return err
					}
					for recordIndex, record := range records {
						var scRecord uls.SCRecord
						err := scRecord.FromFields(record)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error processing SC record #%d: %w", recordIndex, err)
						}
						err = insertSCRecord(ctx, tx, &scRecord)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error inserting SC record #%d: %w", recordIndex, err)
						}
					}
				}
			case "SF":
				if len(records) > 0 {
					err := ensureTable(ctx, tx, table)
					if err != nil {
						return err
					}
					for recordIndex, record := range records {
						var sfRecord uls.SFRecord
						err := sfRecord.FromFields(record)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error processing SF record #%d: %w", recordIndex, err)
						}
						err = insertSFRecord(ctx, tx, &sfRecord)
						if err != nil {
							tx.Rollback()
							return fmt.Errorf("error inserting SF record #%d: %w", recordIndex, err)
						}
					}
				}
			default:
				fmt.Printf("No processing implemented for table %s\n", table)
			}
			err = createIndexes(ctx, tx, table)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("error creating indexes for table %s: %w", table, err)
			}
			err = tx.Commit()
			if err != nil {
				return fmt.Errorf("commit tx error: %w", err)
			}
		}
	}
	return nil
}

func ensureTable(ctx context.Context, tx *sql.Tx, table string) error {
	tableData, ok := uls.TableData[table]
	if !ok {
		return fmt.Errorf("no DDL found for table: %s", table)
	}
	_, err := tx.ExecContext(ctx, tableData.CreateTableDDL)
	if err != nil {
		return fmt.Errorf("error creating: %w", err)
	}
	return nil
}

func createIndexes(ctx context.Context, tx *sql.Tx, table string) error {
	tableData, ok := uls.TableData[table]
	if !ok {
		return nil
	}
	for _, index := range tableData.Indexes {
		indexName := fmt.Sprintf("idx_%s_%s", table, index)
		createIndexSQL := fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s)", indexName, tableData.TableName, index)
		_, err := tx.ExecContext(ctx, createIndexSQL)
		if err != nil {
			return fmt.Errorf("error creating index: %w", err)
		}
	}
	return nil
}

func insertAMRecord(ctx context.Context, tx *sql.Tx, record *uls.AMRecord) error {

	_, err := tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO PUBACC_AM (
			record_type,
			unique_system_identifier,  
			uls_file_num,
			ebf_number,                
			callsign,               
			operator_class,            
			group_code,                
			region_code,               
			trustee_callsign,          
			trustee_indicator,         
			physician_certification,   
			ve_signature,              
			systematic_callsign_change, 
			vanity_callsign_change,    
			vanity_relationship,       
			previous_callsign,         
			previous_operator_class,   
			trustee_name   
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		record.RecordType,
		record.UniqueSystemIdentifier,
		record.ULSFileNum,
		record.EBFNumber,
		record.Callsign,
		record.OperatorClass,
		record.GroupCode,
		record.RegionCode,
		record.TrusteeCallsign,
		record.TrusteeIndicator,
		record.PhysicianCertification,
		record.VESignature,
		record.SystematicCallsignChange,
		record.VanityCallsignChange,
		record.VanityRelationship,
		record.PreviousCallsign,
		record.PreviousOperatorClass,
		record.TrusteeName,
	)
	if err != nil {
		return fmt.Errorf("error inserting AM record: %w", err)
	}
	return nil
}

func insertCORecord(ctx context.Context, tx *sql.Tx, record *uls.CORecord) error {
	_, err := tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO PUBACC_CO (
			record_type,
			unique_system_identifier,  
			uls_file_num,
			callsign,               
			comment_date,            
			description,                
			status_code,               
			status_date
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		record.RecordType,
		record.UniqueSystemIdentifier,
		record.ULSFileNum,
		record.Callsign,
		record.CommentDate,
		record.Description,
		record.StatusCode,
		record.StatusDate,
	)
	if err != nil {
		return fmt.Errorf("error inserting CO record: %w", err)
	}
	return nil
}

func insertENRecord(ctx context.Context, tx *sql.Tx, record *uls.ENRecord) error {
	_, err := tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO PUBACC_EN (
			record_type,
			unique_system_identifier,
			uls_file_number,
			ebf_number,
			call_sign,
			entity_type,
			licensee_id,
			entity_name,
			first_name,
			mi,
			last_name,
			suffix,
			phone,
			fax,
			email,
			street_address,
			city,
			state,
			zip_code,
			po_box,
			attention_line,
			sgin,
			frn,
			applicant_type_code,
			applicant_type_other,
			status_code,
			status_date,
			lic_category_code,
			linked_license_id,
			linked_callsign
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		record.RecordType,
		record.UniqueSystemIdentifier,
		record.ULSFileNumber,
		record.EBFNumber,
		record.CallSign,
		record.EntityType,
		record.LicenseeID,
		record.EntityName,
		record.FirstName,
		record.MI,
		record.LastName,
		record.Suffix,
		record.Phone,
		record.Fax,
		record.Email,
		record.StreetAddress,
		record.City,
		record.State,
		record.ZipCode,
		record.PoBox,
		record.AttentionLine,
		record.Sgin,
		record.Frn,
		record.ApplicantTypeCode,
		record.ApplicantTypeOther,
		record.StatusCode,
		record.StatusDate,
		record.LicCategoryCode,
		record.LinkedLicenseID,
		record.LinkedCallsign,
	)
	if err != nil {
		return fmt.Errorf("error inserting EN record: %w", err)
	}
	return nil
}

func insertHDRecord(ctx context.Context, tx *sql.Tx, record *uls.HDRecord) error {
	_, err := tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO PUBACC_HD (
			record_type,
			unique_system_identifier,
			uls_file_number,
			ebf_number,
			call_sign,
			license_status,
			radio_service_code,
			grant_date,
			expired_date,
			cancellation_date,
			eligibility_rule_num,
			applicant_type_code_reserved,
			alien,
			alien_government,
			alien_corporation,
			alien_officer,
			alien_control,
			revoked,
			convicted,
			adjudged,
			involved_reserved,
			common_carrier,
			non_common_carrier,
			private_comm,
			fixed,
			mobile,
			radiolocation,
			satellite,
			developmental_or_sta,
			interconnected_service,
			certifier_first_name,
			certifier_mi,
			certifier_last_name,
			certifier_suffix,
			certifier_title,
			sex,
			african_american,
			native_american,
			hawaiian,
			asian,
			white,
			ethnicity,
			effective_date,
			last_action_date,
			auction_id,
			reg_stat_broad_serv,
			band_manager,
			type_serv_broad_serv,
			alien_ruling,
			licensee_name_change,
			whitespace_ind,
			additional_cert_choice,
			additional_cert_answer,
			discontinuation_ind,
			regulatory_compliance_ind,
			eligibility_cert_900,
			transition_plan_cert_900,
			return_spectrum_cert_900,
			payment_cert_900
		) VALUES (?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?, ?,?)`,
		record.RecordType,
		record.UniqueSystemIdentifier,
		record.ULSFileNumber,
		record.EBFNumber,
		record.CallSign,
		record.LicenseStatus,
		record.RadioServiceCode,
		record.GrantDate,
		record.ExpiredDate,
		record.CancellationDate,
		record.EligibilityRuleNum,
		record.ApplicantTypeCodeReserved,
		record.Alien,
		record.AlienGovernment,
		record.AlienCorporation,
		record.AlienOfficer,
		record.AlienControl,
		record.Revoked,
		record.Convicted,
		record.Adjudged,
		record.InvolvedReserved,
		record.CommonCarrier,
		record.NonCommonCarrier,
		record.PrivateComm,
		record.Fixed,
		record.Mobile,
		record.Radiolocation,
		record.Satellite,
		record.DevelopmentalOrSta,
		record.InterconnectedService,
		record.CertifierFirstName,
		record.CertifierMi,
		record.CertifierLastName,
		record.CertifierSuffix,
		record.CertifierTitle,
		record.Sex,
		record.AfricanAmerican,
		record.NativeAmerican,
		record.Hawaiian,
		record.Asian,
		record.White,
		record.Ethnicity,
		record.EffectiveDate,
		record.LastActionDate,
		record.AuctionID,
		record.RegStatBroadServ,
		record.BandManager,
		record.TypeServBroadServ,
		record.AlienRuling,
		record.LicenseeNameChange,
		record.WhitespaceInd,
		record.AdditionalCertChoice,
		record.AdditionalCertAnswer,
		record.DiscontinuationInd,
		record.RegulatoryComplianceInd,
		record.EligibilityCert900,
		record.TransitionPlanCert900,
		record.ReturnSpectrumCert900,
		record.PaymentCert900,
	)
	if err != nil {
		return fmt.Errorf("error inserting HD record: %w", err)
	}
	return nil
}

func insertHSRecord(ctx context.Context, tx *sql.Tx, record *uls.HSRecord) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO PUBACC_HS (
			record_type,
			unique_system_identifier,  
			uls_file_number,
      		callsign,
      		log_date,
      		code
		) VALUES (?, ?, ?, ?, ?, ?)`,
		record.RecordType,
		record.UniqueSystemIdentifier,
		record.ULSFileNum,
		record.Callsign,
		record.LogDate,
		record.Code,
	)
	if err != nil {
		return fmt.Errorf("error inserting HS record: %w", err)
	}
	return nil
}

func insertLARecord(ctx context.Context, tx *sql.Tx, record *uls.LARecord) error {
	_, err := tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO PUBACC_LA (
			record_type,
			unique_system_identifier,
			callsign,
			attachment_code,
			attachment_desc,
			attachment_date,
			attachment_filename,
			action_performed
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		record.RecordType,
		record.UniqueSystemIdentifier,
		record.Callsign,
		record.AttachmentCode,
		record.AttachmentDesc,
		record.AttachmentDate,
		record.AttachmentFilename,
		record.ActionPerformed,
	)
	if err != nil {
		return fmt.Errorf("error inserting LA record: %w", err)
	}
	return nil
}

func insertSCRecord(ctx context.Context, tx *sql.Tx, record *uls.SCRecord) error {
	_, err := tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO PUBACC_SC (
			record_type,
			unique_system_identifier,
			uls_file_number,
			ebf_number,
			callsign,
			special_condition_type,
			special_condition_code,
			status_code,
			status_date
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		record.RecordType,
		record.UniqueSystemIdentifier,
		record.ULSFileNumber,
		record.EBFNumber,
		record.Callsign,
		record.SpecialConditionType,
		record.SpecialConditionCode,
		record.StatusCode,
		record.StatusDate,
	)
	if err != nil {
		return fmt.Errorf("error inserting SC record: %w", err)
	}
	return nil
}

func insertSFRecord(ctx context.Context, tx *sql.Tx, record *uls.SFRecord) error {
	_, err := tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO PUBACC_SF (
			record_type,
			unique_system_identifier,
			uls_file_number,
			ebf_number,
			callsign,
			lic_freeform_cond_type,
			unique_lic_freeform_id,
			sequence_number,
			lic_freeform_condition,
			status_code,
			status_date
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		record.RecordType,
		record.UniqueSystemIdentifier,
		record.ULSFileNumber,
		record.EBFNumber,
		record.Callsign,
		record.LicFreeformCondType,
		record.UniqueLicFreeformID,
		record.SequenceNumber,
		record.LicFreeformCondition,
		record.StatusCode,
		record.StatusDate,
	)
	if err != nil {
		return fmt.Errorf("error inserting SF record: %w", err)
	}
	return nil
}
