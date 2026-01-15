package xml

import (
	"io"

	"github.com/gsiems/go-marc21/pkg/marc21"
)

type Exporter struct {
	writer io.Writer
	n      int
}

func NewExporter(writer io.Writer) *Exporter {
	return &Exporter{writer: writer, n: 0}
}

func (e *Exporter) Add(rec *marc21.Record) error {
	if e.n == 0 {
		e.writer.Write([]byte(marc21.CollectionXMLHeader))
	}

	data, err := rec.AsXML()
	if err != nil {
		return nil
	}
	_, err = e.writer.Write([]byte(data))

	e.n++

	return err
}

func (e *Exporter) Commit() error {
	if e.n > 0 {
		e.writer.Write([]byte(marc21.CollectionXMLFooter))
	}
	return nil
}
