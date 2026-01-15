package alephseq

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gsiems/go-marc21/pkg/marc21"
)

type Importer struct {
	reader io.Reader
}

func NewImporter(reader io.Reader) *Importer {
	return &Importer{reader: reader}
}

func (r *Importer) Each(cb func(*marc21.Record)) error {
	scanner := bufio.NewScanner(r.reader)
	//rec := marc21.Record{}
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 18 {
			continue
		}
		parts := strings.Split(line, " ")
		id := parts[0]

		line = strings.Join(parts[1:], " ")

		//my ($ind1,$ind2,$s2,$char,$s3,$data) = unpack("A1A1A1A1A1U0A*",$_);
		tag := line[0:3]
		ind1 := line[3:4]
		ind2 := line[4:5]
		data := line[8:]

		if tag == "LDR" || tag == "008" {
			strings.ReplaceAll(data, "^", " ")
		}

		fmt.Fprintf(os.Stderr, "id: '%s', tag: '%s', ind1:'%s', ind2:'%s'\n", id, tag, ind1, ind2)
	}
	return nil
}
