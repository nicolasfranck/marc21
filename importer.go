package main

import "github.com/gsiems/go-marc21/pkg/marc21"

type Importer interface {
	Each(func(*marc21.Record)) error
}
