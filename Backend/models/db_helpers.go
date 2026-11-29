package models

type rowScanner interface {
	Scan(dest ...interface{}) error
}
