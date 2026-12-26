package uls

import (
	"database/sql"
	"strconv"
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
