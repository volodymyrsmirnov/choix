# Camera RAW formats through macOS: design

Date: 2026-12-01. Status: draft for the owner's approval. Amends `2026-11-11-choix-2-desktop-design.md` §7 (native media); where the two disagree, this spec wins, and §7 is updated in the same change.

## 1. Why

Choix recognises only Fujifilm RAF and DNG. Canon, Nikon, Sony, Olympus/OM System, Panasonic and Pentax RAWs are skipped by the walk without a trace: someone who shoots RAW+JPEG sees only their JPEGs, and someone who shoots RAW only sees an empty folder.

Investigation showed that macOS can already do everything Choix's own RAW code does. ImageIO's thumbnail call, asked to use the image's embedded thumbnail when there is one (`kCGImageSourceCreateThumbnailFromImageIfAbsent`), returns the camera's embedded JPEG preview of a RAW. It only decodes the RAW when the file has no preview. The owner chose to let macOS do this for every RAW, RAF and DNG included, and to delete Choix's own preview readers.

## 2. Evidence

Samples: 37 CC0 files from raw.pixls.us. They cover 2–6 camera generations per format: CR2 (350D, 5D II, 5D II sRAW, 80D), CR3 (M50, R, R5, R6 II), NEF (D700, D850, Z6 II, Z9 high-efficiency), NRW (P7700), ARW (NEX-5N, A7, A7 IV lossless, A7R IV), ORF (E-M5, E-M1 III, OM-1), RW2 (GX7, GH5, S5), PEF (K-5, K-1, K-3 III), RAF (X-E1, X-Pro1, X-T2, X-T3, X-T5, X-M5), DNG (Pentax K-5, iPhone 12 Pro ProRAW, DJI FC6310, Pixel 6 Pro) and SRW (NX300). Measured on Apple Silicon with ImageIO:

- **Previews.** For every file, ImageIO's embedded-thumbnail path returned the largest JPEG the camera embedded (cross-checked with exiftool) in 2–160 ms per tier. Largest embedded preview by format: full size for CR2, CR3, NEF, NRW and PEF; 3200 px for ORF; 1920 px for RW2 and older RAF; 4416 px for newer RAF; 1616 px for ARW. A full RAW decode (the current "always" path) took 0.03–0.9 s.
- **Small DNG previews.** The DJI and Pixel DNGs embed only a 960 px and a 680 px preview. ImageIO returns those, so their 1600 px and full-size tiers are that small. Choix's own DNG reader picks the same previews today, so this is no regression. The owner ruled it out of scope.
- **Metadata.** ImageIO reads make, model, capture date and GPS from the container of every format except SRW, where it returns no make. Serial numbers come from `{Exif}.BodySerialNumber` or `{ExifAux}.SerialNumber`, which the current reader already tries in order. Sony and OM-1 report none, and Pentax K-1 and K-3 III report "0". These formats were never stored by v1, so only consistency with the same camera's JPEGs matters, and those go through the same ImageIO reader.
- **RAF metadata from the container.** On 61 RAFs sampled across the owner's archive, the device key read from the RAF container equals the key stored in the folder's `state.db`, which was read from the embedded JPEG: 61 of 61. Capture time, GPS and exposure match. Only the pixel size differs: the container reports the sensor image size.

## 2a. Minimum macOS

From 2.4 the deployment target is macOS 15.0 (it was 14.0). macOS 14 is no longer supported by Apple and GitHub retired its runners, so the RAW path cannot be verified on it; the `RAW samples` workflow verifies macOS 15 and 26, and the owner accepted dropping deprecated releases. `LSMinimumSystemVersion`, every `-mmacosx-version-min`, the Taskfile and CI environment, and the Homebrew cask (`macos: :sequoia`) follow.

## 3. Formats

| Extension | Maker | Stored `files.format` |
|---|---|---|
| `.raf` | Fujifilm | `raf` (unchanged) |
| `.dng` | any | `raf` (unchanged) |
| `.cr2`, `.cr3` | Canon | `raf` |
| `.nef`, `.nrw` | Nikon | `raf` |
| `.arw` | Sony | `raf` |
| `.orf` | Olympus, OM System | `raf` |
| `.rw2` | Panasonic | `raf` |
| `.pef` | Pentax | `raf` |

**The `files.format` value stays `raf` for every RAW, as DNG already is.** The column has no constraint. Only the media handler branches on it, and only to tell "the web view can show it" (JPEG, PNG) from "make a full-size JPEG" (everything else). No migration is needed, and an older build serves these rows exactly as it serves a DNG.

An older build that opens a folder holding new RAWs does not know their extensions, so its walk marks those rows missing (kept, never deleted). The next walk by a current build finds them again; picks survive.

Not added: Samsung SRW (ImageIO reads no make), and the rarer or older formats (Canon CRW, Minolta MRW, Sigma X3F, Hasselblad 3FR, Phase One IIQ, Leica RWL, Sony SR2/SRF, Kodak DCR). Each is one line in the extension table once someone needs it.

## 4. Design

- **One RAW predicate.** The scanner's extension table gains a `Raw` flag. `scanner.IsRaw(path)` is what the thumbnail stage asks, replacing `rawpreview.Kind`.
- **Thumbnails** (`thumb.Photo`). A RAW is thumbnailed by path, with `platform.ImageInput{Path: p, Embedded: true}`, width-bounded (`FitWidth`) as RAW tiers are today. Any other still is unchanged: by path, every pixel decoded, long side bounded. The new `ImageInput.Embedded` flag makes `choix_imageio_thumbnail` pass `kCGImageSourceCreateThumbnailFromImageIfAbsent` instead of `…FromImageAlways`. It is never set for JPEG, HEIC, PNG or TIFF, whose embedded EXIF thumbnail is a tiny 160 px image. The "raw decode fallback" warning goes away: ImageIO decodes the RAW itself when there is no preview. Cancellation is unchanged (a detached native call).
- **Metadata** (`meta.NativeReader`). Every still, RAW or not, is read from its own file through `Stills.Properties`. RAF no longer reads its embedded JPEG's properties, and DNG no longer overrides the size with its preview's. The stored width and height of a RAW are what ImageIO reports for the file, `{Exif}` PixelXDimension first (`meta.Parse`). For a RAF that is still the embedded JPEG's size, as v1 stored it; for ARW and CR3 it is the image size; NEF has none and falls through to the image size. **[call]** Nothing reads these values except the Info panel's "Size" line.
- **RAF fallback (added after the macOS 15 check).** ImageIO on macOS 15.8 does not recognise recent X-Trans RAFs at all (X-T2, X-T3, X-T5, X-M5, X-H2 samples: no properties, no thumbnail; the X-E1 and X-Pro1 ones work), while macOS 26 and 27 read all of them. So that no RAF user regresses on any macOS, a RAF ImageIO cannot read (thumbnail error, or properties without a make) is read from the JPEG behind its fixed header (`internal/rafjpeg`, a few lines of pure Go), exactly as 2.3 read every RAF: its tiers are that JPEG by width, its metadata that JPEG's properties (the same device key). No other format has a fallback: a RAW ImageIO cannot read on the user's macOS (for example the Nikon Z9 high-efficiency NEF on macOS 15, which ImageIO reads metadata from but cannot image) is a per-file failure, and those formats were not supported before 2.4. Because an upgraded macOS may read it, failed RAWs (format `raf`) are sent through the stages again once per environment: after a completed walk, when the macOS version or the app version differs from the one stamped in the folder's `kv` (`raw_retry_env`; `session.retryFailedRAWOnce`, `FilesRepo.RetryFailedRAW`). A RAW that still cannot be read is not re-processed on every folder open. A row the walk itself could not read (an I/O error: no content hash) is not retried this way; the next walk that reads it takes it up. Any other failed file stays failed until it changes. AppleDouble files (`._` + name, written beside every file on FAT and exFAT cards) are skipped by the walk.
- **`internal/rawpreview` is deleted**, together with `platformtest.MakeRAF` and `MakeDNG`, unless a remaining test still needs a synthetic RAW. Spec §7's "read the embedded JPEG straight from the container in Go" becomes "ImageIO's embedded-preview thumbnail".
- **No stamp changes.** The 1600 px preview tier is still made from the same embedded JPEG, so `analyze.PrintID` and `quality.ScorerID` stay. Cached thumbnails stay valid and nothing is re-made.
- **RAW+JPEG pairs are out of scope.** A camera's RAW and JPEG of the same shot appear as two near-identical photos in one cluster, as RAF+JPG does today. Treating the pair as one photo is a follow-up with its own design-gate review.

## 5. Tests

- **Unit tests, no real files.** `scanner` tests the new extensions and the `Raw` flag. `thumb` checks, through the `platformtest.Stills` fake, that a RAW (every new extension, any case) is requested with `Embedded: true` and `FitWidth`, and a JPEG/HEIC/TIFF/PNG without it. `meta` checks that RAF and DNG now read the file's own properties. The fake records `Embedded`.
- **ImageIO (darwin).** `imageio_test` checks that `Embedded` returns the embedded JPEG of a small generated RAW-like file (a TIFF with a JPEG preview and an undecodable main image, written by a fixture builder). It also checks that without `Embedded` the file is decoded.
- **Real samples, opt-in (darwin).** `internal/thumb/rawsamples_test.go` skips unless `CHOIX_RAW_SAMPLES` names a folder. For every RAW in it, the test checks:
  - make, model and capture time are read;
  - the 256, 1600 and 4096 tiers decode with width ≤ the limit;
  - the 1600 tier comes back in under 1 s.

  The list of sample URLs with their SHA-256 and licence is committed as `testdata/rawsamples.txt`. `task rawsamples:fetch` downloads them into `.tmp/rawsamples/` with curl and checks the hashes. This is a developer convenience, never run by the app, CI or `task test`, so hard rule 6 (the app makes no network request) holds.
- **UAT and parity.** `internal/e2e/uat_test.go` checks a RAW tier by its bound (width ≤ limit, and equal to ImageIO's embedded-preview result) instead of against `rawpreview`. `parity_test.go` stops comparing width and height for RAWs, since v1 stored the embedded JPEG's size.
- **Suites:** `task test`, `task lint`, `task test:smoke`, `task test:e2e`.

## 6. Documentation

README "Supported files", `docs/release/app-store.md` (listing text), `docs/release/uat.md`, CLAUDE.md (Native media, repository layout, `rawpreview` mentions), and spec §7.
