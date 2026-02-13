package alephseq

import (
	"io"
	"strings"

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

func getID(rec *marc21.Record) string {
	for _, f := range rec.Controlfields {
		if f.Tag == "001" {
			return f.Text[0:9]
		}
	}
	return ""
}

func getFMT(rec *marc21.Record) string {
	for _, f := range rec.Controlfields {
		if f.Tag == "FMT" {
			return f.Text
		}
	}
	return "BK"
}

func (e *Exporter) toBytes(rec *marc21.Record) []byte {
	id := getID(rec)

	data := make([]byte, 0, 2048)

	data = append(data, []byte(id)...)
	data = append(data, ' ', 'F', 'M', 'T', ' ', ' ', ' ', 'L', ' ')
	data = append(data, []byte(getFMT(rec))...)
	data = append(data, '\n')

	data = append(data, []byte(id)...)
	data = append(data, []byte(" LDR   L ")...)
	data = append(data, []byte(strings.ReplaceAll(rec.Leader.Text, " ", "^"))...)
	data = append(data, '\n')

	for _, cf := range rec.Controlfields {
		if cf.Tag == "FMT" {
			continue
		}
		data = append(data, []byte(id)...)
		data = append(data, ' ')
		data = append(data, []byte(cf.Tag[0:3])...)
		data = append(data, ' ', ' ', ' ', 'L', ' ')
		text := cf.Text
		if cf.Tag == "008" {
			text = strings.ReplaceAll(text, " ", "^")
		}
		data = append(data, []byte(text)...)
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
		data = append(data, []byte(df.Tag[0:3])...)
		data = append(data, []byte(ind1)...)
		data = append(data, []byte(ind2)...)
		data = append(data, ' ', 'L', ' ')

		for _, sf := range df.Subfields {
			data = append(data, '$', '$')
			data = append(data, []byte(sf.Code)...)
			data = append(data, []byte(sf.Text)...)
		}

		data = append(data, '\n')
	}

	return data
}
