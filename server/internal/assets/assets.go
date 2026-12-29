// Package assets holds the embedded production web client built into the
// single deaddrop binary.
package assets

import (
	"embed"
	"io/fs"
)

//go:embed all:embed
var files embed.FS

// Client returns the embedded built web client, or false if none was embedded.
func Client() (fs.FS, bool) {
	sub, err := fs.Sub(files, "embed/dist")
	if err != nil {
		return nil, false
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil, false
	}
	return sub, true
}
