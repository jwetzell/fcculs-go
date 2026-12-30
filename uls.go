package uls

import "database/sql/driver"

type ULSDatabase interface {
	FromPipeDelimited(fields []string) error
	Values() []driver.Valuer
}
