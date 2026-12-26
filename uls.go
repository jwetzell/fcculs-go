package uls

import "database/sql/driver"

type ULSDatabase interface {
	FromStrings(fields []string) error
	Fields() []driver.Valuer
}
