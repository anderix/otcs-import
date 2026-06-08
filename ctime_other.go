//go:build !windows

package main

import (
	"os"
	"time"
)

// creationTime has no portable implementation outside Windows, so callers fall
// back to the modification time.
func creationTime(os.FileInfo) (time.Time, bool) {
	return time.Time{}, false
}
