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

	fieldCount := 0

	switch tableCode {
	case "AD":
		fieldCount = uls.ADFieldCount
	case "AM":
		fieldCount = uls.AMFieldCount
	case "AT":
		slog.Error("AT table parsing requires special handling")
		return
	case "CO":
		fieldCount = uls.COFieldCount
	case "EN":
		fieldCount = uls.ENFieldCount
	case "HD":
		fieldCount = uls.HDFieldCount
	case "HS":
		fieldCount = uls.HSFieldCount
	case "LA":
		fieldCount = uls.LAFieldCount
	case "SC":
		fieldCount = uls.SCFieldCount
	case "SF":
		fieldCount = uls.SFFieldCount
	case "VC":
		fieldCount = uls.VCFieldCount
	default:
		slog.Error("unknown table code", "table", tableCode)
		return
	}

	datFile, err := os.Open(datPath)
	if err != nil {
		slog.Error("failed to open dat file", "err", err)
		return
	}
	defer datFile.Close()

	recordReader := uls.NewDATRecordReader(tableCode, fieldCount, datFile)

	tableSQLInfo, ok := uls.TableData[tableCode]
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

	createTableDDL := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s %s", dbTable, tableSQLInfo.CreateTableDDL)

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

	insertSQL := fmt.Sprintf("INSERT INTO %s VALUES (%s)", dbTable, strings.TrimRight(strings.Repeat("?,", fieldCount), ","))
	stmt, err := tx.Prepare(insertSQL)
	if err != nil {
		slog.Error("failed to prepare statement", "err", err)
		return
	}
	defer stmt.Close()

	recordCount := 0
	for {
		fields, err := recordReader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			slog.Error("failed to read record", "err", err)
			return
		}
		_, err = stmt.ExecContext(ctx, fieldsToArgs(fields)...)
		if err != nil {
			tx.Rollback()
			slog.Error("failed to insert record", "err", err)
			return
		}
		slog.Debug("read record", "fields", fields)
		recordCount++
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
