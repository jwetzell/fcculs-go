package main

import (
	"bufio"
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

func init() {
	flag.StringVar(&datPath, "dat", "", "path to .dat file")
	flag.StringVar(&dbPath, "db", "", "path to database file")
	flag.StringVar(&dbTable, "table", "", "database table name")
	flag.BoolVar(&truncate, "truncate", false, "truncate table before importing")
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
	switch tableCode {
	case "AT":
		recordCount, err = insertLineBasedFile(ctx, datFile, dbTable, tx, &uls.ATRecord{})
		if err != nil {
			slog.Error("failed to insert AT file", "err", err)
			return
		}
	case "HD":
		recordCount, err = insertLineBasedFile(ctx, datFile, dbTable, tx, &uls.HDRecord{})
		if err != nil {
			slog.Error("failed to insert HD file", "err", err)
			return
		}
	case "VC":
		recordCount, err = insertLineBasedFile(ctx, datFile, dbTable, tx, &uls.VCRecord{})
		if err != nil {
			slog.Error("failed to insert VC file", "err", err)
			return
		}
	default:
		recordCount, err = insertStandardDATFile(ctx, datFile, dbTable, tx, tableCode)
		if err != nil {
			slog.Error("failed to insert DAT file", "err", err)
			return
		}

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
}

func fieldsToArgs(record []string) []interface{} {
	args := make([]interface{}, len(record))
	for i, v := range record {
		args[i] = v
	}
	return args
}

func insertStandardDATFile(ctx context.Context, datFile io.ReadSeeker, dbTable string, tx *sql.Tx, tableCode string) (int, error) {
	recordCount := 0
	fieldCount := 0

	switch tableCode {
	case "AD":
		fieldCount = uls.ADFieldCount
	case "AM":
		fieldCount = uls.AMFieldCount
	case "CO":
		fieldCount = uls.COFieldCount
	case "EN":
		fieldCount = uls.ENFieldCount
	case "HS":
		fieldCount = uls.HSFieldCount
	case "LA":
		fieldCount = uls.LAFieldCount
	case "SC":
		fieldCount = uls.SCFieldCount
	case "SF":
		fieldCount = uls.SFFieldCount
	default:
		return 0, fmt.Errorf("unknown table code: %s", tableCode)
	}

	insertSQL := fmt.Sprintf("INSERT INTO %s VALUES (%s)", dbTable, strings.TrimRight(strings.Repeat("?,", fieldCount), ","))
	stmt, err := tx.Prepare(insertSQL)
	if err != nil {
		return 0, fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	recordReader := uls.NewDATRecordReader(tableCode, fieldCount, datFile)

	for {
		fields, err := recordReader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return 0, fmt.Errorf("failed to read record #%d: %w", recordCount+1, err)
		}
		_, err = stmt.ExecContext(ctx, fieldsToArgs(fields)...)
		if err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("failed to insert record: %w", err)
		}
		recordCount++
	}

	return recordCount, nil
}

func insertLineBasedFile(ctx context.Context, datFile io.ReadSeeker, dbTable string, tx *sql.Tx, ulsDatabase uls.ULSDatabase) (int, error) {
	recordCount := 0
	reader := bufio.NewReader(datFile)
	insertSQL := fmt.Sprintf("INSERT INTO %s VALUES (%s)", dbTable, strings.TrimRight(strings.Repeat("?,", len(ulsDatabase.Fields())), ","))
	stmt, err := tx.Prepare(insertSQL)
	if err != nil {
		return 0, fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return recordCount, fmt.Errorf("failed to read line: %w", err)
		}
		err = ulsDatabase.FromLine(strings.TrimSuffix(line, "\r"))
		if err != nil {
			return recordCount, fmt.Errorf("failed to parse line: %w", err)
		}

		values := []interface{}{}
		for _, v := range ulsDatabase.Fields() {
			values = append(values, v)
		}
		_, err = stmt.ExecContext(ctx, values...)
		if err != nil {
			tx.Rollback()
			return recordCount, fmt.Errorf("failed to insert record: %w", err)
		}
		recordCount++
	}
	return recordCount, nil
}
