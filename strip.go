package tunetag

import (
	"errors"
	"os"

	"github.com/cabbagekobe/tunetag/aac"
	"github.com/cabbagekobe/tunetag/aiff"
	"github.com/cabbagekobe/tunetag/ape"
	"github.com/cabbagekobe/tunetag/asf"
	"github.com/cabbagekobe/tunetag/flac"
	"github.com/cabbagekobe/tunetag/id3v1"
	"github.com/cabbagekobe/tunetag/id3v2"
	"github.com/cabbagekobe/tunetag/mp4"
	"github.com/cabbagekobe/tunetag/ogg"
	"github.com/cabbagekobe/tunetag/wav"
)

// Strip removes the metadata at path, leaving the audio body
// intact. The format is auto-detected. Tag containers that the
// format requires, or that can be emptied in place, are kept with
// no fields: an MP3's leading ID3v2 tag keeps its header and
// padding (any ID3v1 trailer is truncated), FLAC keeps STREAMINFO
// plus padding, MP4 empties ilst, and Ogg keeps the vendor string.
func Strip(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	format, err := Detect(f)
	_ = f.Close()
	if err != nil {
		return err
	}
	switch format {
	case FormatID3v2:
		return stripID3v2(path)
	case FormatID3v1:
		return id3v1.StripFile(path)
	case FormatFLAC:
		return stripFLAC(path)
	case FormatMP4:
		return stripMP4(path)
	case FormatWAV:
		return stripWAV(path)
	case FormatAIFF:
		return stripAIFF(path)
	case FormatOgg:
		return stripOgg(path)
	case FormatAPE:
		return stripAPE(path)
	case FormatAAC:
		return stripAAC(path)
	case FormatASF:
		return stripASF(path)
	}
	return ErrUnknownFormat
}

func stripID3v2(path string) error {
	t, err := id3v2.ReadFile(path)
	if err != nil {
		return err
	}
	t.Frames = nil
	t.Padding = 0
	if err := t.WriteFile(path); err != nil {
		return err
	}
	return id3v1.StripFile(path)
}

func stripFLAC(path string) error {
	src, err := flac.ReadFile(path)
	if err != nil {
		return err
	}
	// Keep STREAMINFO; drop everything else.
	if len(src.Blocks) == 0 {
		return errors.New("tunetag: FLAC file has no blocks to keep")
	}
	src.Blocks = []flac.Block{src.Blocks[0]}
	return src.WriteFile(path)
}

func stripMP4(path string) error {
	src, err := mp4.Read(path)
	if err != nil {
		return err
	}
	src.Tag.Items = nil
	return src.WriteFile(path)
}

func stripWAV(path string) error {
	src, err := wav.ReadFile(path)
	if err != nil {
		return err
	}
	src.Info = nil
	src.ID3 = nil
	return src.WriteFile(path)
}

func stripOgg(path string) error {
	src, err := ogg.ReadFile(path)
	if err != nil {
		return err
	}
	// Empty the Vorbis Comment block while keeping the
	// codec-default vendor string, which is required by the
	// Vorbis / Opus specs.
	src.Comments.Comments = nil
	return src.WriteFile(path)
}

func stripAIFF(path string) error {
	src, err := aiff.ReadFile(path)
	if err != nil {
		return err
	}
	src.Text = nil
	src.Annotations = nil
	src.ID3 = nil
	return src.WriteFile(path)
}

func stripAPE(path string) error {
	src, err := ape.ReadFile(path)
	if err != nil {
		return err
	}
	src.Items = nil
	return src.WriteFile(path)
}

func stripAAC(path string) error {
	src, err := aac.ReadFile(path)
	if err != nil {
		return err
	}
	src.V2 = nil
	src.V1 = nil
	return src.WriteFile(path)
}

func stripASF(path string) error {
	src, err := asf.ReadFile(path)
	if err != nil {
		return err
	}
	src.Title = ""
	src.Author = ""
	src.Copyright = ""
	src.Description = ""
	src.Rating = ""
	src.Extended = nil
	return src.WriteFile(path)
}
