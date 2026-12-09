# Changelog

All notable changes to this project are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- **`Strip` now removes an MP3's ID3v1 trailer too.** It used to empty
  only the leading ID3v2 tag and leave the trailer in place.
- **Writes keep the file's permission bits.** Every writer that rewrites
  through a temporary file replaced the original with a 0600 file. The
  original permission bits are now carried over (new files get 0644).
  Setuid, setgid and sticky are dropped, since the rewritten file
  belongs to the writing user.
- **Writes through a symlink update the link's target.** The rewrite
  used to replace the link itself with a regular file, leaving the
  target untouched. Hard links are still split and the owner still
  becomes the writing user, since the file is replaced by a rename.
- **Audio that happens to contain `TAG` 128 bytes before the end is no
  longer taken for an ID3v1 trailer.** `Strip` could cut those 128
  bytes off and an ID3v1 write could overwrite them; an APE tag
  containing `TAG` at that spot made the APE writer copy the old tag as
  audio and append junk. The trailer's year slot must now hold printable
  ASCII or NULs as well, and every ID3v1 check (ID3v1, APE, `Detect`)
  uses that one rule. `Detect` now reports an I/O error hit while
  probing for the trailer instead of `ErrUnknownFormat`.
- **ogg: `TRACKNUMBER=3/12` now reads as (3, 12).** It returned n=0.
- **FLAC via `Open`: `TRACKNUMBER=3/12` now reports total 12,** matching
  Ogg.
- **`Open` on an MP3 with both tags falls back to ID3v1 per field.** It
  read only one of the two tags, so an ID3v2 tag missing a field hid the
  ID3v1 value.

### Changed

- Track, disc and year text fields are parsed by one shared set of rules
  across all formats: surrounding spaces are ignored, and anything other
  than plain digits (for example `12abc` or `-1`) reads as 0. ID3v2
  previously rejected surrounding spaces and accepted negative numbers;
  the FLAC wrapper previously read `12abc` as 12.
- `tunetag set --track` / `--disc` now rejects a value that is not `N`
  or `N/M` in plain digits from 0 to 65535, instead of writing a
  misparsed number (`12abc` used to write 12, `70000` wrapped to 4464
  in MP4, and spaces were stored verbatim).
- `tunetag set --year` now rejects a value that does not start with
  four digits, since readers would parse it as 0. ASF no longer falls
  back to storing such a value as text.
- Years must now start with four digits (`2004` or `2004-05-06`).
  ID3v2 `TYER` and ID3v1 years shorter than four digits (for example
  `99`) used to be read as-is and now read as 0; FLAC `DATE=20a1` used
  to read as 20 and now reads as 0.

## [0.2.3] - 2026-09-24

### Fixed

- **mp4: `Read` no longer fails on iTunes padding that contains a stray
  `free` header.** Some iTunes-written files end `meta` with raw zeros,
  then a `free` box header, then more raw zeros. `splitChild` accepted
  only an all-zero tail as padding and rejected this shape as a
  mid-stream zero-size box, so the whole tag read failed. A tail that
  opens with a zero size field and holds nothing but zeros and
  `free`/`skip` boxes is now treated as padding; a zero size followed by
  a real box is still an error.

## [0.2.2] - 2026-09-24

### Fixed

- **mp4: `WriteFile` no longer corrupts files whose `free` atom is not
  directly after `ilst`.** `parseMeta` recorded any `free`/`skip` inside
  `meta`, so the Tier 1 absorb path rewrote the bytes right after the new
  `ilst` even when other boxes sat there — the `hdlr ilst uuid… free`
  layout of iTunes Store purchases, or `hdlr free ilst`. That clobbered
  the intervening boxes and left a stale tail (the old `free` body) that
  strict readers reject as a malformed box. Only a `free`/`skip` that
  immediately follows `ilst` is now eligible for absorption; every other
  layout falls through to the full rewrite, which preserves the sibling
  boxes byte-for-byte. The "trailing zero padding" tolerated since 0.2.1
  was this bug's own leftover, not something iTunes writes.

## [0.2.1] - 2026-07-22

### Fixed

- **mp4: robust handling of the trailing zero padding iTunes /
  Apple Music.app leave inside over-declared `meta`/`udta` boxes.**
  The child walker now treats any all-zero tail as a clean
  end-of-children, including tails shorter than an 8-byte box header
  that previously failed the read as a truncated header. A zero size
  field followed by non-zero bytes is now rejected as malformed
  instead of silently ending the walk and dropping the sibling boxes
  that follow, so a full rewrite can no longer lose data on such
  input.

## [0.2.0] - 2026-07-21

### Added

- Fuzz targets `FuzzReadWAV` and `FuzzReadAIFF` covering the
  rewritten seek-based parsers (and the streaming re-encode path),
  wired into the nightly fuzz workflow alongside the existing
  ID3v2 / FLAC / MP4 targets.

### Changed

- **wav, aiff: `Read` no longer buffers audio chunks in memory.**
  Non-metadata chunks (`data`, `SSND`, `fmt `, …) are skipped via
  `Seek` and remembered by offset/size; `WriteFile` streams their
  bytes from the original source. Tag-reading a 300 MB WAV
  recording previously allocated ~300 MB of heap and took seconds;
  it now allocates only the metadata's worth and returns in
  milliseconds. Measured on a 317 MB WAV: 8.5 s / +317 MB heap →
  0.4 s / +0 MB.
- Behavioural contract: the source must remain readable and
  unmodified until `WriteFile` is done. `ReadFile` (and the `tunetag.OpenWAV` /
  `OpenAIFF` wrappers) remember the path and reopen it on write,
  so nothing changes for path-based callers. Callers that pass
  their own `io.ReadSeeker` to `wav.Read` / `aiff.Read` must keep
  it open until after `WriteFile`; if the source disappears,
  `WriteFile` fails cleanly without emitting a corrupt file.
- `WriteFile` streams through a `bufio.Writer` instead of
  assembling the whole output file in memory, so writes are also
  O(metadata) in heap regardless of audio size.

## [0.1.5] - 2026-07-19

### Fixed

- The AIFF and WAV encoders compare the encoded body length against
  the 4 GiB `uint32` limit as `uint64` instead of `int(^uint32(0))`.
  The old conversion overflowed at compile time on 32-bit targets
  (e.g. `GOARCH=arm`, ARMv6), breaking the build; the check now
  compiles everywhere while preserving the 4 GiB limit on 64-bit.
- `flac.parseVorbisComment` rejects Vorbis Comment blocks whose
  declared comment count cannot fit in the remaining body, so a
  hostile input can no longer cause the parser to allocate
  multi-GiB slices via `make([]string, 0, count)`. This was
  failing the daily `FuzzReadFLAC` GitHub Actions job with
  "fuzzing process hung or terminated unexpectedly" since
  2026-05-24; the same input now returns an error instead.
- `mp4.readBoxHeader` rejects box headers whose declared size
  (32-bit or 64-bit largesize) exceeds the remaining file bytes,
  so a hostile MP4 can no longer make the reader allocate
  multi-GiB slices via `make([]byte, BodyLen)` in `readBoxBody`.
  This was failing the daily `FuzzReadMP4` GitHub Actions job
  with exit code 137 (SIGKILL / OOM) since 2026-06-03; the same
  input now returns an error instead.

## [0.1.4] - 2026-05-24

### Added

- `mp4.Ilst.SetFreeform(meanDomain, name, data)`,
  `FirstFreeform(meanDomain, name)`, and
  `RemoveFreeform(meanDomain, name)` for addressing iTunes-style
  freeform `----` atoms by their (mean, name) pair. The standard
  `Set` / `Remove` / `First` only key on the 4-character ID, so
  passing `"----"` to them indiscriminately removes every freeform
  atom (iTunNORM, replaygain, Mixed In Key's `initialkey`, …) and
  cannot specify the mean/name on write. The new methods leave
  unrelated freeform items alone and emit valid mean/name boxes.
  Their godoc and the existing `Set` / `Remove` / `First` comments
  point callers to the right method. `SetFreeform` treats an empty
  `meanDomain` or `name` as a no-op, since the resulting item would
  be invalid per spec and would fail at encode time.

### Changed

- Internal lint cleanup across the repository (errcheck / staticcheck
  / unused). In-place file writes (`mp4.File.overwriteIlstInPlace`
  / `absorbWithFree` / `insertFreeAfterIlst`, `flac.File.writeMetadataInPlace`,
  and `id3v2 overwriteInPlace`) now propagate the deferred `Close`
  error to the caller via a named return when no earlier error was
  reported. All other changes are presentation-only; public APIs and
  observable behavior are unchanged.

## [0.1.3] - 2026-05-17

### Added

- WAV (RIFF/WAVE) support via the new `wav` subpackage. Both
  classic LIST/INFO entries (INAM / IART / IPRD / ICRD / IGNR /
  ICMT / ITRK / IMUS / …) and embedded `id3 ` chunks (an ID3v2
  tag parsed via the existing `id3v2` package) are read and
  written. Non-metadata chunks (`fmt `, `data`, `fact`, `JUNK`,
  …) round-trip byte-for-byte; `WriteFile` rewrites atomically
  via a sibling temp file and the RIFF size field is rebuilt.
  RF64 / BW64 (64-bit RIFF) is detected and rejected with
  `wav.ErrRF64Unsupported`.
- New top-level entries `tunetag.FormatWAV` and `tunetag.OpenWAV`.
  `Detect` recognises WAV from the `RIFF…WAVE` header at offsets
  0 and 8. `Open` returns a `Tag` adapter that prefers the
  embedded `id3 ` tag over LIST/INFO when both are present.
  `Strip` removes both metadata containers from a WAV.
- AIFF / AIFC support via the new `aiff` subpackage. NAME / AUTH
  / "(c) " / ANNO text chunks (with multi-instance ANNO) and
  embedded `ID3 ` chunks round-trip. Non-metadata chunks (COMM,
  SSND, FVER, MARK, …) are preserved byte-for-byte. New
  top-level entries `tunetag.FormatAIFF` and `tunetag.OpenAIFF`.
- Ogg Vorbis / Ogg Opus read support via the new `ogg`
  subpackage. The package demuxes the first logical bitstream,
  detects the codec from the identification packet, and parses
  the comment packet (with `0x03 "vorbis"` or `"OpusTags"`
  prefix stripped). Vorbis Comment parsing is shared with the
  `flac` package via the newly-exported `flac.ParseVorbisComment`.
  Write is not yet supported (`ogg.ErrWriteNotSupported`). New
  top-level entries `tunetag.FormatOgg` and `tunetag.OpenOgg`.
- APEv2 read+write via the new `ape` subpackage. Locates an
  APEv2 footer at the end of any container (Monkey's Audio
  `.ape`, WavPack `.wv`, but also MP3 / MPC / OFR). An ID3v1
  trailer following the APEv2 tag is preserved across writes.
  APEv1 (version 1000) is detected and rejected with
  `ape.ErrUnsupportedVersion`. New top-level entries
  `tunetag.FormatAPE` and `tunetag.OpenAPE`. `Detect` recognises
  APEv2 footers at the end of the file.
- Raw ADTS AAC support via the new `aac` subpackage. Reads any
  leading ID3v2 prefix and trailing ID3v1 trailer; an untagged
  raw ADTS file is now recognised as `FormatAAC` so
  `tunetag.Open` returns an empty tag instead of
  `ErrUnknownFormat`. `aac.IsADTS` is exposed for callers that
  want to detect ADTS sync independently. New top-level entries
  `tunetag.FormatAAC` and `tunetag.OpenAAC`.
- `flac.ParseVorbisComment` is now a public wrapper around the
  package-internal parser, so callers outside FLAC (notably the
  new `ogg` package) can decode Vorbis Comment blocks without
  duplicating the format.
- CLI: `tunetag print / dump / set / strip / cover` now accept
  `.wav`, `.aif` / `.aiff` / `.aifc`, `.ogg` / `.opus`,
  `.ape` / `.wv`, `.aac`, and `.wma` / `.wmv` paths.
- ASF / WMA support via the new `asf` subpackage. Both the
  Content Description Object (Title / Author / Copyright /
  Description / Rating) and the Extended Content Description
  Object (WM/AlbumTitle, WM/Year, WM/TrackNumber, WM/Genre,
  WM/AlbumArtist, WM/Composer, WM/PartOfSet, WM/Picture, …)
  round-trip in full. All other Header child objects (File
  Properties, Stream Properties, Header Extension, Codec List,
  …) plus the Data + Index objects are preserved
  byte-for-byte. WM/Picture cover art has decode + encode
  helpers via `asf.Picture`. UTF-16LE encoding is handled
  internally; callers see Go-native UTF-8 strings. New
  top-level entries `tunetag.FormatASF` and
  `tunetag.OpenASF`. `Detect` matches the 16-byte ASF Header
  Object GUID at offset 0; `Detect` now reads a 16-byte sniff
  buffer (was 12) so any input < 12 bytes still hits
  `ErrFileTooSmall`.
- Ogg now supports writing. `ogg.File.WriteFile` re-encodes the
  Vorbis Comment block (Vorbis: framed with `0x03 "vorbis"` +
  framing bit; Opus: framed with `"OpusTags"`), splits the
  result into one or more Ogg pages, and rewrites every
  subsequent page of the same logical bitstream with shifted
  sequence numbers and freshly-computed Ogg CRC-32 values.
  Concurrently-multiplexed streams pass through unchanged.
  Strip on Ogg now empties the Comments list (rather than
  returning ErrWriteNotSupported), preserving the codec's
  default vendor string. Intermediate pages of a multi-page
  comment packet correctly stamp `granule_position = -1` per
  the Ogg spec ("no packet ends on this page").
- Ogg cover art via `METADATA_BLOCK_PICTURE`: `ogg.File`
  exposes `Pictures()`, `AddPicture(*flac.Picture)`, and
  `RemovePictures()`. The on-disk format is base64-encoded
  FLAC PICTURE block bytes — shared with the `flac`
  subpackage, which now exports `ParsePicture` for that
  purpose.
- APEv2 cover art via "Cover Art (Front)" / "Cover Art (Back)"
  / "Cover Art (Other)" binary items. `ape.Tag` exposes
  `Pictures()`, `AddPicture(*Picture)`, `AddPictureAs(key, p)`,
  and `RemovePictures()`. The wire format is the standard
  `<filename>\x00<image bytes>` layout used by foobar2000 and
  MusicBrainz Picard.
- CLI `cover --set` now accepts `.ogg` / `.opus`, `.ape` /
  `.wv`, in addition to the previously-supported MP3, FLAC,
  MP4, WAV, AIFF, AAC, and WMA.

### Fixed

- `asf.File.SetArtist` no longer leaves the file's Artist field
  out of sync: `Artist()` now reads Content Description Object
  Author first (which `SetArtist` writes to), falling back to
  WM/AlbumArtist only when Author is empty. The previous
  ordering caused a round-trip bug where `SetArtist("X")` could
  appear to have no effect if WM/AlbumArtist was already
  populated.
- WAV and AIFF readers reject chunks whose declared size exceeds
  the remaining file instead of attempting a multi-GiB
  allocation up front. APEv2 `parseItems` caps the initial
  `[]Item` capacity by the body's physical maximum so a footer
  claiming `count = 4 GiB` no longer triggers a giant
  allocation. ASF refuses child objects whose declared size
  overflows int64 (would previously panic inside `make`).

## [0.1.2] - 2026-05-16

### Added

- `Detect` / `Open` が 0 バイト入力には新エラー `ErrEmptyFile`
  （`"tunetag: empty file"`）、12 バイト未満で magic 不一致のときは
  `ErrFileTooSmall`（`"tunetag: file too small to contain any tag"`）
  を返すようになった。両エラーは `errors.Is(err, ErrUnknownFormat)`
  で引き続き true を返すため、既存呼び出し側の判定は変更不要。

## [0.1.1] - 2026-05-15

### Fixed

- LICENSE text now matches the canonical SPDX MIT template so that
  pkg.go.dev recognises the license as redistributable. The previous
  `v0.1.0` LICENSE used the "OPERATION OF" variant which scored 0%
  on Google's licensecheck library. Licensing intent (MIT) is
  unchanged.

## [0.1.0] - 2026-05-15

Initial public release.

### Added

- Top-level read API: `Detect`, `Open`, `Strip`, and the common
  `Tag` interface (Title / Artist / Album / Year / TrackNumber /
  DiscNumber / Genre / Composer / Comment / AlbumArtist / Pictures
  / Format).
- Format-specific openers `OpenMP3`, `OpenFLAC`, `OpenMP4` for
  read-write access through the typed subpackages.
- **id3v1**: full ID3v1 / 1.1 trailer read + write with Winamp
  genres.
- **id3v2**:
  - All three revisions (2.2, 2.3, 2.4) for both read and write.
  - Frames: TextFrame (T***), UserTextFrame (TXXX), URLFrame
    (W***), UserURLFrame (WXXX), CommentFrame (COMM),
    UnsynchronisedLyricsFrame (USLT), PictureFrame (APIC / PIC),
    UFIDFrame (UFID), PrivFrame (PRIV), GenericFrame fallback.
  - v2.4 footer flag (mutually exclusive with padding per spec).
  - v2.2 ↔ v2.3 frame-ID normalisation; PIC body translated to
    APIC layout on read.
  - Tag-level unsynchronisation decoded on read.
  - In-place rewrite when the new tag fits in existing padding;
    atomic temp-file rewrite otherwise.
- **flac**: VORBIS_COMMENT and PICTURE round-trip with case-
  insensitive Vorbis lookups, PADDING-block absorption to keep
  audio offset stable, atomic temp-file rewrite fallback, and
  byte-perfect preservation of unknown blocks (SEEKTABLE,
  CUESHEET, APPLICATION, etc.).
- **mp4**: iTunes-style ilst with the standard 4-byte keys and
  freeform `----` items. Three-tier write strategy:
  - Tier 1: same-size in-place ilst overwrite.
  - Tier 2: absorb the delta into a sibling `free` atom inside
    `meta` (or insert a new `free` when shrinking).
  - Tier 3: full atomic rewrite with stco / co64 patching for
    every trak in the file.
  - Auto-promotion stco → co64 when patching would overflow 32
    bits.
  - Fragmented MP4 (mvex / moof) detected on read; rejected on
    write via `ErrFragmentedUnsupport`.
  - iTunes-format 6-byte `disk` atom accepted (matches the de
    facto encoding).
- **cmd/tunetag**: command-line driver with `print`, `dump`,
  `set`, `strip`, and `cover` subcommands.
- **CI**: GitHub Actions test matrix across Ubuntu / macOS /
  Windows × Go 1.23 / 1.24 with `go vet`, build, and
  `go test -race`.
- **Tests**: extensive unit coverage including round-trip,
  defensive parsing, fuzz seeds, and per-package benchmarks.

[Unreleased]: https://github.com/cabbagekobe/tunetag/compare/v0.2.3...HEAD
[0.2.3]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.2.3
[0.2.2]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.2.2
[0.2.1]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.2.1
[0.2.0]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.2.0
[0.1.5]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.1.5
[0.1.4]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.1.4
[0.1.3]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.1.3
[0.1.2]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.1.2
[0.1.1]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.1.1
[0.1.0]: https://github.com/cabbagekobe/tunetag/releases/tag/v0.1.0
