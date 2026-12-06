package main

import (
	"os"

	"github.com/cabbagekobe/tunetag"
)

// detect opens path and returns the auto-detected container format.
func detect(path string) (tunetag.Format, error) {
	f, err := os.Open(path)
	if err != nil {
		return tunetag.FormatUnknown, err
	}
	defer func() { _ = f.Close() }()
	return tunetag.Detect(f)
}

// guessMIME sniffs the image MIME type from common magic bytes,
// falling back to a generic octet-stream string when the bytes
// don't match any recognised image format. Delegates to
// [tunetag.SniffImageMIME] for the actual detection so the CLI
// and the library stay in lockstep.
func guessMIME(data []byte) string {
	if mime := tunetag.SniffImageMIME(data); mime != "" {
		return mime
	}
	return "application/octet-stream"
}
