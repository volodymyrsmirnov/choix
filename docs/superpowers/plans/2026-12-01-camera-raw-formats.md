# Camera RAW formats through macOS: implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Recognise CR2, CR3, NEF, NRW, ARW, ORF, RW2 and PEF, and make every RAW's tiers and metadata through ImageIO (embedded preview), deleting `internal/rawpreview`.

**Architecture:** `platform.ImageInput` gains `Embedded`; the ImageIO thumbnail entry point then uses `kCGImageSourceCreateThumbnailFromImageIfAbsent`. The scanner's extension table carries a `Raw` flag; `thumb.Photo` asks `scanner.IsRaw` and thumbnails a RAW by path with `Embedded: true, FitWidth`. `meta.NativeReader` reads every still by path.

**Tech Stack:** Go 1.26, cgo + Objective-C (ImageIO), Task.

**Spec:** `docs/superpowers/specs/2026-12-01-camera-raw-formats-design.md`

## Global Constraints

- Every RAW stores `files.format = "raf"`; `Kind = "photo"`.
- New extensions, case-insensitive: `.cr2 .cr3 .nef .nrw .arw .orf .rw2 .pef` (plus existing `.raf .dng`).
- `Embedded` is set only for RAW inputs; JPEG/HEIC/PNG/TIFF keep `kCGImageSourceCreateThumbnailFromImageAlways`.
- RAW tiers stay width-bounded (`FitWidth`); other stills long-side-bounded (`FitLongSide`).
- `analyze.PrintID` and `quality.ScorerID` unchanged.
- No new network access in the app or in tests; the sample fetch is a dev-only Task target.
- Nothing from the owner's archive in fixtures, tests, logs or commits.
- `task test` and `task lint` clean before every commit.

## Review Focus

- A RAW whose extension is upper/mixed case (`IMG_0001.Cr3`): must be RAW (Task 2 table test).
- A RAW file that ImageIO cannot read at all (truncated): the file is `failed`, the job continues (Task 3 builder test with the fake's Fail).
- A RAW with an orientation tag 6/8 (portrait): the tier is the rotated preview, width-bounded (Task 1 fake honours Props Orientation; Task 3 test).
- A JPEG with an embedded EXIF thumbnail: never requested with `Embedded` (Task 3 test asserts the recorded call).
- An older-format row (`.dng`, `.raf`) already in `state.db`: unchanged format, still served as a full-size JPEG (existing media tests stay green).

---

### Task 1: `Embedded` in the platform layer

**Files:** Modify `internal/platform/media.go`, `internal/platform/darwin/imageio/{imageio.go,imageio.h,imageio.m,imageio_test.go}`, `internal/platform/platformtest/{media.go,fakes_test.go}`.

**Produces:** `platform.ImageInput.Embedded bool` ("use the image's embedded preview when it has one; decode only when it has none"); `platformtest.StillsCall.Embedded bool`; with `ReadPaths`, a Path+Embedded input without a size in Props is sized from the largest JPEG embedded in the file (scan for `FF D8` starts that `image/jpeg` decodes completely), and fails when there is none.

- [ ] Test (darwin) `TestThumbnail_EmbeddedUsesPreview`: a TIFF whose IFD1 carries a 640×427 JPEG thumbnail and whose main image is 2000×1333 (fixture built in the test); `Thumbnail(…{Path, Embedded:true}, 1600, FitWidth)` returns width 640, and without `Embedded` returns 1600.
- [ ] Test `TestFakeStills_EmbeddedRecordedAndSizedFromEmbeddedJPEG` (MakeRAF with a 600×400 JPEG, ReadPaths, limit 256 FitWidth → 256×171, call has Embedded).
- [ ] Implement: `choix_imageio_thumbnail(..., int embedded)`; options key chosen by `embedded`.
- [ ] Run `go test ./internal/platform/...`; commit `feat(platform): embedded-preview thumbnails`.

### Task 2: RAW extensions in the scanner

**Files:** Modify `internal/scanner/format.go`, `format_test.go`.

**Produces:** `FormatInfo.Raw bool`; `func IsRaw(name string) bool`.

- [ ] Table test: every new extension in lower/upper/mixed case → `{photo, raf, Raw:true}`; `.raf`, `.dng` Raw; `.jpg .heic .tif .png .mov` not Raw; `.srw .crw .x3f` not media.
- [ ] Implement; run `go test ./internal/scanner/`; commit `feat(scanner): Canon, Nikon, Sony, Olympus, Panasonic, Pentax RAW`.

### Task 3: tiers through ImageIO

**Files:** Modify `internal/thumb/{photo.go,photo_test.go,builder_test.go,integration_test.go}`.

**Consumes:** `scanner.IsRaw`, `ImageInput.Embedded`.

- [ ] Tests: `TestPhoto_RAWUsesEmbeddedByWidth` (each RAW extension: one call, Path, Embedded, FitWidth); `TestPhoto_OtherStillsDecodeByLongSide` (JPEG/HEIC/TIFF/PNG: Embedded false, FitLongSide); builder tests that exercised `rawpreview` candidate logic (damaged widest preview, all damaged, DNG IFD0 orientation, raw-decode fallback) are removed; the RAF/DNG width tests stay through the fake.
- [ ] Implement `Photo`: `IsRaw` → `stills.Thumbnail(ctx, {Path, Embedded:true}, limit, FitWidth)`; else as today.
- [ ] Run `go test ./internal/thumb/ ./internal/app/...`; commit `feat(thumb): RAW tiers from ImageIO's embedded preview`.

### Task 4: metadata by path, `rawpreview` removed

**Files:** Modify `internal/meta/{native.go,native_test.go,parity_test.go}`, `internal/e2e/uat_test.go`, `internal/platform/darwin/imageio/imageio_test.go` if it uses rawpreview; delete `internal/rawpreview/`.

- [ ] Tests: `TestNativeReader_RAWReadsContainer` (RAF, DNG, CR3, NEF paths: one Properties call with Path, values mapped); old RAF-embedded and DNG-dimension tests removed.
- [ ] `readStill` reads every still by path; parity skips Width/Height for `scanner.IsRaw` files; UAT checks a RAW tier by bound: width ≤ limit and equal to `Stills.Thumbnail({Path, Embedded:true}, limit, FitWidth)` width.
- [ ] `go test ./...` with `-tags smoke` compile check; commit `refactor: RAW metadata from the container; remove rawpreview`.

### Task 5: real-sample check

**Files:** Create `testdata/rawsamples.txt` (name, URL, SHA-256, licence CC0), `internal/thumb/rawsamples_test.go` (`//go:build darwin`); modify `Taskfile.yml` (`rawsamples:fetch`, `test:rawsamples`).

- [ ] `TestRawSamples` skips without `CHOIX_RAW_SAMPLES`; for each RAW file there: Properties give non-empty Make (trimmed) or Model and a DateTimeOriginal; tiers 256/1600/4096 decode, width ≤ limit; the 1600 tier takes < 1 s. Prints `name: WxH` per tier.
- [ ] `task rawsamples:fetch` downloads missing files into `.tmp/rawsamples/` and verifies `shasum -a 256`.
- [ ] Run against the 37 samples; commit `test: opt-in check over public RAW samples`.

### Task 6: docs and suites

**Files:** README.md, CLAUDE.md, `docs/superpowers/specs/2026-11-11-choix-2-desktop-design.md` §7, `docs/release/{app-store.md,uat.md}`.

- [ ] Update the supported-files lists and the native-media text; remove `rawpreview` mentions.
- [ ] `task test`, `task lint`, `task test:smoke`, `task test:e2e`; commit `docs: camera RAW formats`.
- [ ] Review (Fable, then Codex), fix, push, PR.
