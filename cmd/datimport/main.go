package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path"
	"strings"

	uls "github.com/jwetzell/fcculs-go"
	_ "github.com/mattn/go-sqlite3"
)

var datPath string
var dbPath string
var dbTable string
var truncate bool
var vacuum bool

func init() {
	flag.StringVar(&datPath, "dat", "", "path to .dat file")
	flag.StringVar(&dbPath, "db", "", "path to database file")
	flag.StringVar(&dbTable, "table", "", "database table name")
	flag.BoolVar(&truncate, "truncate", false, "truncate table before importing")
	flag.BoolVar(&vacuum, "vacuum", true, "vacuum database after importing")
}

func main() {
	flag.Parse()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if datPath == "" {
		slog.Error("dat path is required")
		flag.Usage()
		return
	}

	if dbPath == "" {
		slog.Error("db path is required")
		flag.Usage()
		return
	}

	if dbTable == "" {
		slog.Error("table name is required")
		flag.Usage()
		return
	}

	tableCode := strings.TrimSuffix(path.Base(datPath), ".dat")

	datFile, err := os.Open(datPath)
	if err != nil {
		slog.Error("failed to open dat file", "err", err)
		return
	}
	defer datFile.Close()

	tableSQLInfo, ok := uls.PubAccTableData[tableCode]
	if !ok {
		slog.Error("unknown table code", "table", tableCode)
		return
	}
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		slog.Error("failed to open database", "err", err)
		return
	}
	defer db.Close()

	createTableDDL := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s %s", dbTable, tableSQLInfo.ColumnDefs)

	_, err = db.ExecContext(ctx, createTableDDL)
	if err != nil {
		slog.Error("failed to create", "table", dbTable, "err", err)
		return
	}
	slog.Info("created if not exists", "table", dbTable)

	if truncate {
		_, err = db.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", dbTable))
		if err != nil {
			slog.Error("failed to truncate", "table", dbTable, "err", err)
			return
		}
		slog.Info("truncated", "table", dbTable)
	}

	tx, err := db.Begin()
	if err != nil {
		slog.Error("failed to begin transaction", "err", err)
		return
	}

	recordCount := 0
	// TODO(jwetzell): do this better
	recordCount, err = insertULSDatabaseFile(ctx, datFile, dbTable, tx, tableCode)
	if err != nil {
		slog.Error("failed to insert DAT file", "err", err)
		return
	}

	err = tx.Commit()
	if err != nil {
		slog.Error("failed to commit transaction", "err", err)
		return
	}
	slog.Info("finished inserting records", "count", recordCount)

	tx, err = db.Begin()
	if err != nil {
		slog.Error("failed to begin transaction for index creation", "err", err)
		return
	}
	for _, index := range tableSQLInfo.Indexes {
		indexName := fmt.Sprintf("idx_%s_%s", dbTable, index)
		createIndexSQL := fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s)", indexName, dbTable, index)
		_, err := tx.ExecContext(ctx, createIndexSQL)
		if err != nil {
			slog.Error("failed to create index", "err", err)
			continue
		}
		slog.Debug("created index", "index", indexName)
	}
	err = tx.Commit()
	if err != nil {
		slog.Error("failed to commit transaction for index creation", "err", err)
		return
	}
	slog.Info("finished creating all indexes")
	if vacuum {
		_, err = db.ExecContext(ctx, "VACUUM")
		if err != nil {
			slog.Error("failed to vacuum database", "err", err)
			return
		}
		slog.Info("vacuumed database")
	}
}

func insertULSDatabaseFile(ctx context.Context, datFile io.ReadSeeker, dbTable string, tx *sql.Tx, tableCode string) (int, error) {
	recordCount := 0
	fieldCount := 0

	var ulsDatabase uls.ULSDatabase

	switch tableCode {
	case "AD":
		ulsDatabase = &uls.ADRecord{}
		fieldCount = uls.ADFieldCount
	case "AM":
		ulsDatabase = &uls.AMRecord{}
		fieldCount = uls.AMFieldCount
	case "AT":
		ulsDatabase = &uls.ATRecord{}
		fieldCount = uls.ATFieldCount
	case "CO":
		ulsDatabase = &uls.CORecord{}
		fieldCount = uls.COFieldCount
	case "EN":
		ulsDatabase = &uls.ENRecord{}
		fieldCount = uls.ENFieldCount
	case "HD":
		ulsDatabase = &uls.HDRecord{}
		fieldCount = uls.HDFieldCount
	case "HS":
		ulsDatabase = &uls.HSRecord{}
		fieldCount = uls.HSFieldCount
	case "LA":
		ulsDatabase = &uls.LARecord{}
		fieldCount = uls.LAFieldCount
	case "SC":
		ulsDatabase = &uls.SCRecord{}
		fieldCount = uls.SCFieldCount
	case "SF":
		ulsDatabase = &uls.SFRecord{}
		fieldCount = uls.SFFieldCount
	case "VC":
		ulsDatabase = &uls.VCRecord{}
		fieldCount = uls.VCFieldCount
	default:
		return 0, fmt.Errorf("unknown table code: %s", tableCode)
	}

	insertSQL := fmt.Sprintf("INSERT INTO %s VALUES (%s)", dbTable, strings.TrimRight(strings.Repeat("?,", fieldCount), ","))
	stmt, err := tx.Prepare(insertSQL)
	if err != nil {
		return 0, fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	recordReader := uls.NewDATRecordReader(tableCode, datFile)

	for {
		rawFields, err := recordReader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return 0, fmt.Errorf("failed to read record #%d: %w", recordCount+1, err)
		}

		err = ulsDatabase.FromPipeDelimited(rawFields)
		if err != nil {
			return 0, fmt.Errorf("failed to parse record #%d: %w", recordCount+1, err)
		}

		values := []interface{}{}
		for _, v := range ulsDatabase.Values() {
			values = append(values, v)
		}

		_, err = stmt.ExecContext(ctx, values...)
		if err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("failed to insert record: %w", err)
		}
		recordCount++
	}

	return recordCount, nil
}
