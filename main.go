// Command otcs-import walks a directory tree and produces OpenText Content
// Server XML import control files, batched into a fixed number of records each.
//
// It is a Go port of the original C# ImportDirectory/ImportWriter utility.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) < 2 {
		usage()
		os.Exit(1)
	}

	rootPath := args[0]
	contentServerPath := args[1]

	w := newImportWriter()
	if len(args) >= 3 {
		w.outfile = args[2]
	}
	if len(args) >= 4 {
		n, err := strconv.Atoi(args[3])
		if err != nil {
			fmt.Fprintf(os.Stderr, "files-per-batch must be a number: %v\n", err)
			os.Exit(1)
		}
		w.batchMax = n
	}

	if err := walk(w, rootPath, contentServerPath); err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", rootPath, err)
		os.Exit(1)
	}

	if err := w.write(); err != nil {
		fmt.Fprintf(os.Stderr, "error writing control file: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Println("Arguments:")
	fmt.Println("  1. Path to root (source files are read from here).")
	fmt.Println("  2. Content Server path that replaces the root path in the output.")
	fmt.Println("  3. [optional] Output file (default: controlfile).")
	fmt.Println("  4. [optional] Number of files per batch (default: 1000).")
}

// walk visits every file under rootPath and records it on the writer. The
// Content Server location is the file's directory with the source root swapped
// for contentServerPath and path separators turned into colons.
func walk(w *importWriter, rootPath, contentServerPath string) error {
	locReplacer := strings.NewReplacer("\\", ":", "/", ":")

	return filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		fi, err := d.Info()
		if err != nil {
			return err
		}

		modified := fi.ModTime()
		created := modified
		if ct, ok := creationTime(fi); ok && ct.Before(created) {
			created = ct
		}

		dir := filepath.Dir(path)
		location := locReplacer.Replace(strings.ReplaceAll(dir, rootPath, contentServerPath))
		w.append(path, location, created, modified)
		return nil
	})
}
