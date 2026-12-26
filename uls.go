package uls

import "database/sql/driver"

type ULSDatabase interface {
	FromLine(line string) error
	Fields() []driver.Valuer
}
