package main

import "github.com/gsiems/go-marc21/pkg/marc21"

type Exporter interface {
	Add(*marc21.Record) error
	Commit() error
}
