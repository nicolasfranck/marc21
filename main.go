package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gsiems/go-marc21/pkg/marc21"
	"github.com/nicolasfranck/marc21/alephseq"
	"github.com/nicolasfranck/marc21/iso"
	"github.com/nicolasfranck/marc21/xml"
)

func main() {

	var from string
	var to string
	var verbose bool

	flag.StringVar(&from, "from", "alephseq", "input format (alephseq,iso,xml)")
	flag.StringVar(&to, "to", "alephseq", "output format (alephseq,iso,xml)")
	flag.BoolVar(&verbose, "v", false, "verbose")

	flag.Parse()

	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var n int = 0
	start_t := time.Now()

	var importer Importer
	var exporter Exporter

	switch from {
	case "iso":
		importer = iso.NewImporter(reader)
	case "xml":
		importer = xml.NewImporter(reader)
	case "alephseq":
		importer = alephseq.NewImporter(reader)
	default:
		fmt.Fprint(os.Stderr, "Invalid input format\n")
		os.Exit(1)
	}

	switch to {
	case "alephseq":
		exporter = alephseq.NewExporter(writer)
	case "iso":
		exporter = iso.NewExporter(writer)
	case "xml":
		exporter = xml.NewExporter(writer)
	default:
		fmt.Fprint(os.Stderr, "Invalid output format\n")
		os.Exit(1)
	}

	defer exporter.Commit()

	err := importer.Each(func(rec *marc21.Record) {
		n++
		exporter.Add(rec)
		if verbose && n%100 == 0 {
			avg := float64(n) / time.Since(start_t).Seconds()
			fmt.Fprintf(os.Stderr, "%.02f/s\n", avg)
		}
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	}
}
