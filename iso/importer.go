package iso

import (
	"io"

	"github.com/gsiems/go-marc21/pkg/marc21"
)

type Importer struct {
	reader io.Reader
}

func NewImporter(reader io.Reader) *Importer {
	return &Importer{reader: reader}
}

func (r *Importer) Each(cb func(*marc21.Record)) error {
	for {
		rec, err := marc21.ParseNextRecord(r.reader)
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		cb(rec)
	}
	return nil
}
