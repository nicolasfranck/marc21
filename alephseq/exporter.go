package alephseq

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
	_, err := e.writer.Write(e.toBytes(rec))
	return err
}

func (*Exporter) Commit() error {
	return nil
}

func determineAlephSeqId(rec *marc21.Record) string {
	for _, f := range rec.Controlfields {
		if f.Tag == "001" {
			return f.Text
		}
	}
	return ""
}

func (e *Exporter) toBytes(rec *marc21.Record) []byte {
	id := determineAlephSeqId(rec)

	data := make([]byte, 0, 2048)

	data = append(data, []byte(id)...)
	data = append(data, []byte(" LDR   L ")...)
	data = append(data, []byte(rec.Leader.Text)...)
	data = append(data, '\n')

	for _, cf := range rec.Controlfields {
		data = append(data, []byte(id)...)
		data = append(data, ' ')
		data = append(data, []byte(cf.Tag)...)
		data = append(data, ' ')
		data = append(data, ' ')
		data = append(data, []byte(" L ")...)
		data = append(data, []byte(cf.Text)...)
		data = append(data, '\n')
	}
	for _, df := range rec.Datafields {
		ind1 := df.Ind1
		ind2 := df.Ind2
		if ind1 == "" {
			ind1 = " "
		}
		if ind2 == "" {
			ind2 = " "
		}

		data = append(data, []byte(id)...)
		data = append(data, ' ')
		data = append(data, []byte(df.Tag)...)
		data = append(data, []byte(ind1)...)
		data = append(data, []byte(ind1)...)
		data = append(data, []byte(" L ")...)

		for _, sf := range df.Subfields {
			data = append(data, '$', '$')
			data = append(data, []byte(sf.Code)...)
			data = append(data, []byte(sf.Text)...)
		}

		data = append(data, '\n')
	}

	return data
}
