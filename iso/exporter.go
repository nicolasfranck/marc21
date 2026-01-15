package iso

import (
	"io"

	"github.com/gsiems/go-marc21/pkg/marc21"
)

type Exporter struct {
	writer io.Writer
}

func NewExporter(writer io.Writer) *Exporter {
	return &Exporter{writer: writer}
}

func (e *Exporter) Add(rec *marc21.Record) error {
	data, err := rec.RecordAsMARC()
	if err != nil {
		return nil
	}
	_, err = e.writer.Write(data)
	return err
}

func (e *Exporter) Commit() error {
	return nil
}
