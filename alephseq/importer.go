package alephseq

import (
	"bufio"
	"io"
	"strings"

	"github.com/gsiems/go-marc21/pkg/marc21"
)

type Importer struct {
	reader io.Reader
}

func NewImporter(reader io.Reader) *Importer {
	return &Importer{reader: reader}
}

func indicOK(b byte) bool {
	return b == '-' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func (r *Importer) Each(cb func(*marc21.Record)) error {
	scanner := bufio.NewScanner(r.reader)
	rec := &marc21.Record{}
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 18 {
			continue
		}

		tag := line[10:13]
		ind1 := line[13:14]
		ind2 := line[14:15]
		data := line[18:]

		if !indicOK(ind1[0]) {
			ind1 = " "
		}
		if !indicOK(ind2[0]) {
			ind2 = " "
		}

		if tag == "FMT" && (len(rec.Controlfields) > 0 || len(rec.Datafields) > 0) {
			cb(rec)
			rec = &marc21.Record{}
		}

		if tag == "LDR" || tag == "008" {
			data = strings.ReplaceAll(data, "^", " ")
		}

		// control fields
		if tag == "FMT" || tag == "LDR" || strings.HasPrefix(tag, "00") {
			if tag == "LDR" {
				rec.Leader = marc21.Leader{Text: data}
			} else {
				rec.Controlfields = append(rec.Controlfields, &marc21.Controlfield{
					Tag:  tag,
					Text: data,
				})
			}
		} else {
			dataField := &marc21.Datafield{
				Tag:  tag,
				Ind1: ind1,
				Ind2: ind2,
			}
			for i, f := range strings.Split(data, "$$") {
				if i == 0 {
					continue
				}

				dataField.Subfields = append(dataField.Subfields, &marc21.Subfield{
					Code: f[0:1],
					Text: f[1:],
				})
			}
			rec.Datafields = append(rec.Datafields, dataField)
		}
	}

	if len(rec.Controlfields) > 0 || len(rec.Datafields) > 0 {
		cb(rec)
	}

	return nil
}
