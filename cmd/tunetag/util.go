package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/cabbagekobe/tunetag"
	"github.com/cabbagekobe/tunetag/internal/textnum"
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
// or "n/total" in plain digits up to 65535 (the MP4 field width), so
// a typo cannot silently write 0 or a wrapped number.
func checkSlashedFlag(name, s string) error {
	parts := strings.Split(s, "/")
	ok := len(parts) <= 2
	for _, part := range parts {
		_, err := strconv.ParseUint(part, 10, 16)
		ok = ok && err == nil
	}
	if !ok {
		return fmt.Errorf("set: --%s %q: want N or N/M (0-65535)", name, s)
	}
	return nil
}

// checkYearFlag rejects a --year value that readers would parse as 0.
func checkYearFlag(s string) error {
	if textnum.Year(s) == 0 {
		return fmt.Errorf("set: --year %q: want YYYY or YYYY-MM-DD", s)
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
