package uls

import (
	"database/sql"
	"strconv"
	"time"
)

func fieldToString(field string) sql.NullString {
	if field == "" {
		return sql.NullString{}
	}
	return sql.NullString{
		String: field,
		Valid:  true,
	}
}

func fieldToTime(field string) (sql.NullTime, error) {
	if field == "" {
		return sql.NullTime{}, nil
	}
	value, err := time.Parse("01/02/2006", field)
	if err != nil {
		return sql.NullTime{}, err
	}
	return sql.NullTime{
		Time:  value,
		Valid: true,
	}, nil
}

func fieldToInt64(field string) (sql.NullInt64, error) {
	if field == "" {
		return sql.NullInt64{}, nil
	}
	value, err := strconv.ParseInt(field, 10, 64)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{
		Int64: value,
		Valid: true,
	}, nil
}
