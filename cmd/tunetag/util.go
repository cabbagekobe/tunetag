package main

import (
	"fmt"
	"os"
	"strings"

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

// checkSlashedFlag rejects a --track / --disc value that is not "n"
// or "n/total" in plain digits, so a typo cannot silently write 0.
func checkSlashedFlag(name, s string) error {
	parts := strings.Split(s, "/")
	ok := len(parts) <= 2
	for _, part := range parts {
		part = strings.TrimSpace(part)
		ok = ok && part != "" && strings.Trim(part, "0123456789") == ""
	}
	if !ok {
		return fmt.Errorf("set: --%s %q: want N or N/M", name, s)
	}
	return nil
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
