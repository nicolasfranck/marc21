package xml

import (
	"fmt"
	"html"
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

	e.writer.Write([]byte(" <marc:record>\n"))
	fmt.Fprintf(e.writer, fmt.Sprintf("  <marc:leader>%s</marc:leader>\n", html.EscapeString(rec.Leader.GetText())))
	for _, cf := range rec.Controlfields {
		fmt.Fprintf(e.writer, "  <marc:controlfield tag=%q>%s</marc:controlfield>\n", cf.GetTag(), html.EscapeString(cf.GetText()))
	}
	for _, df := range rec.Datafields {
		fmt.Fprintf(e.writer, "  <marc:datafield tag=%q ind1=%q ind2=%q>\n", df.GetTag(), df.GetInd1(), df.GetInd2())
		for _, sf := range df.Subfields {
			fmt.Fprintf(e.writer, "   <marc:subfield code=%q>%s</marc:subfield>\n", sf.GetCode(), html.EscapeString(sf.GetText()))
		}
		e.writer.Write([]byte("  </marc:datafield>\n"))
	}
	e.writer.Write([]byte(" </marc:record>\n"))

	e.n++

	return nil
}

func (e *Exporter) Commit() error {
	if e.n > 0 {
		e.writer.Write([]byte(marc21.CollectionXMLFooter))
	}
	return nil
}
