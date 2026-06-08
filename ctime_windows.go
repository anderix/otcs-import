//go:build windows

package main

import (
	"os"
	"syscall"
	"time"
)

// creationTime returns the file's real creation time on Windows, read from the
// underlying Win32 file attributes.
func creationTime(fi os.FileInfo) (time.Time, bool) {
	if d, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, d.CreationTime.Nanoseconds()), true
	}
	return time.Time{}, false
}
