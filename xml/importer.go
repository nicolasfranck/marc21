package xml

import (
	"encoding/xml"
	"io"

	"github.com/gsiems/go-marc21/pkg/marc21"
)

type Importer struct {
	decoder *xml.Decoder
}

func NewImporter(reader io.Reader) *Importer {
	return &Importer{decoder: xml.NewDecoder(reader)}
}

func (r *Importer) Each(cb func(*marc21.Record)) error {
	for {
		token, err := r.decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		switch se := token.(type) {
		case xml.StartElement:
			if se.Name.Local == "record" {
				var rec marc21.Record
				if err := r.decoder.DecodeElement(&rec, &se); err != nil {
					return err
				}
				cb(&rec)
			}
		}
	}
	return nil
}
