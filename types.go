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

func fieldToInt32(field string) (sql.NullInt32, error) {
	if field == "" {
		return sql.NullInt32{}, nil
	}
	value, err := strconv.Atoi(field)
	if err != nil {
		return sql.NullInt32{}, err
	}
	return sql.NullInt32{
		Int32: int32(value),
		Valid: true,
	}, nil
}
