package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// tsLayout is the Content Server timestamp format (yyyyMMddHHmmss) expressed in
// Go's reference-time style.
const tsLayout = "20060102150405"

// fileRecord is one file queued for import.
type fileRecord struct {
	fullPath string
	location string
	created  time.Time
	modified time.Time
}

// importWriter collects file records and writes them out as one or more
// numbered XML control files, batchMax records per file.
type importWriter struct {
	outfile  string
	batchMax int
	batch    int
	records  []fileRecord
}

func newImportWriter() *importWriter {
	return &importWriter{
		outfile:  "controlfile",
		batchMax: 1000,
	}
}

func (w *importWriter) append(fullPath, location string, created, modified time.Time) {
	w.records = append(w.records, fileRecord{
		fullPath: fullPath,
		location: location,
		created:  created,
		modified: modified,
	})
}

func (w *importWriter) write() error {
	f, err := os.Create(w.outputFile())
	if err != nil {
		return err
	}
	bw := bufio.NewWriter(f)
	writeHeader(bw)

	for i, r := range w.records {
		// Start a new batch file every batchMax records. (The original C#
		// rolled one record early on the first batch; this gives every file
		// exactly batchMax records instead.)
		if i > 0 && i%w.batchMax == 0 {
			fmt.Fprintln(bw, "</import>")
			if err := flushClose(bw, f); err != nil {
				return err
			}
			w.batch++
			f, err = os.Create(w.outputFile())
			if err != nil {
				return err
			}
			bw = bufio.NewWriter(f)
			writeHeader(bw)
		}
		writeNode(bw, r)
	}

	fmt.Fprintln(bw, "</import>")
	return flushClose(bw, f)
}

// outputFile returns the current batch's filename, e.g. controlfile_0.xml. A
// trailing .xml on the configured name is stripped so it isn't doubled.
func (w *importWriter) outputFile() string {
	name := strings.TrimSuffix(w.outfile, ".xml")
	return fmt.Sprintf("%s_%d.xml", name, w.batch)
}

func writeHeader(bw *bufio.Writer) {
	fmt.Fprintln(bw, "<?xml version='1.0' encoding='UTF-8' standalone='no'?>")
	fmt.Fprintln(bw, "<import>")
}

func writeNode(bw *bufio.Writer, r fileRecord) {
	fmt.Fprintln(bw, "\t<node action='create' type='document'>")
	fmt.Fprintf(bw, "\t\t<file>%s</file>\n", strings.ReplaceAll(r.fullPath, "&", "&amp;"))
	fmt.Fprintf(bw, "\t\t<location><![CDATA[%s]]></location>\n", r.location)
	fmt.Fprintf(bw, "\t\t<created><![CDATA[%s]]></created>\n", r.created.Format(tsLayout))
	fmt.Fprintf(bw, "\t\t<modified><![CDATA[%s]]></modified>\n", r.modified.Format(tsLayout))
	fmt.Fprintln(bw, "\t</node>")
}

// flushClose flushes the buffer and closes the file, returning the first error.
func flushClose(bw *bufio.Writer, f *os.File) error {
	if err := bw.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
