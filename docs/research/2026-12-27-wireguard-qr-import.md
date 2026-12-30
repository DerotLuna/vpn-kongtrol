<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Research: WireGuard QR imports

Version 1.0.0 · 2026-12-27

## Question

Issue #65 asks for WireGuard import from a QR image or camera, entirely locally. What does the QR
payload contain, which decoder fits Kongtrol's pure-Go CLI and CSP-restricted dashboard, and how
should image/camera resource use and private keys be bounded?

## Sources

| # | Source | Accessed |
|---|---|---|
| 1 | [WireGuard Android `QrCodeFromFileScanner.kt`](https://raw.githubusercontent.com/WireGuard/wireguard-android/master/ui/src/main/java/com/wireguard/android/util/QrCodeFromFileScanner.kt) | 2026-12-27 |
| 2 | [WireGuard Android `TunnelImporter.kt`](https://raw.githubusercontent.com/WireGuard/wireguard-android/master/ui/src/main/java/com/wireguard/android/util/TunnelImporter.kt) | 2026-12-27 |
| 3 | [WireGuard Apple wg-quick parser/serializer](https://raw.githubusercontent.com/WireGuard/wireguard-apple/master/Sources/Shared/Model/TunnelConfiguration%2BWgQuickConfig.swift) | 2026-12-27 |
| 4 | [WireGuard Apple camera scanner](https://raw.githubusercontent.com/WireGuard/wireguard-apple/master/Sources/WireGuardApp/UI/iOS/ViewController/QRScanViewController.swift) | 2026-12-27 |
| 5 | [`makiuchi-d/gozxing` QR reader API](https://pkg.go.dev/github.com/makiuchi-d/gozxing/qrcode), [single reader source](https://raw.githubusercontent.com/makiuchi-d/gozxing/master/qrcode/qrcode_reader.go), [multi reader source](https://raw.githubusercontent.com/makiuchi-d/gozxing/master/multi/qrcode/qrcode_multi_reader.go), repository tags/LICENSE/commits via GitHub API | 2026-12-27 |
| 6 | [`zxing-wasm` documentation, serving and licenses](https://sec-ant.github.io/zxing-wasm/docs/), repository/release metadata via GitHub API | 2026-12-27 |
| 7 | [MDN: `getUserMedia`](https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia) | 2026-12-27 |
| 8 | [MDN browser-compat-data: `BarcodeDetector`](https://raw.githubusercontent.com/mdn/browser-compat-data/main/api/BarcodeDetector.json) | 2026-12-27 |
| 9 | [MDN: CSP `script-src` and `wasm-unsafe-eval`](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/script-src) | 2026-12-27 |
| 10 | [Go `image.DecodeConfig`: resource-exhaustion guidance](https://pkg.go.dev/image#DecodeConfig) | 2026-12-27 |
| 11 | Kongtrol `go.mod`, `web/ui/package.json`, `internal/profileimport`, `internal/api/server.go`, `web/ui/src/components/add` | 2026-12-27 |

## Findings

### Payload and reference behaviour

- Official WireGuard clients treat decoded QR text as a wg-quick-style configuration. Android
  passes scanned text to the same configuration parser used for text import [2]. Apple's scanner
  calls `TunnelConfiguration(fromWgQuickConfig:)` and asks for a profile name [4].
- The Apple parser accepts one `[Interface]` with `PrivateKey`, optional `ListenPort`, `Address`,
  `DNS`, `MTU`, and `[Peer]` entries with `PublicKey`, optional `PresharedKey`, `AllowedIPs`,
  `Endpoint`, `PersistentKeepalive`. It rejects unknown keys and malformed/duplicate material [3].
- Kongtrol must feed decoded bytes to `privops.ValidateWireGuardConfig` through
  `profileimport.Import`; QR is another source of a `.conf`, never a reason to weaken accepted
  directives. In particular wg-quick execution hooks remain refused. The decoded payload contains
  private key material and must not appear in errors, logs, analytics, event frames or audit
  details.

### Decoder options

**Go image files:** `makiuchi-d/gozxing` is the leading candidate already checked. Its repository
LICENSE is MIT and retains the original ZXing Apache-2.0 license. It exposes `QRCodeReader` and a
`QRCodeMultiReader` [5]. It is pure Go, fitting `CGO_ENABLED=0` cross-builds; there is currently no
QR dependency in Kongtrol [11]. GitHub showed 676 stars, 84 forks, tags through v0.1.1 and latest
commits on 2025-07-20. Adoption/maintenance are modest; correctness needs a fixture corpus rather
than assuming equivalence with upstream ZXing. License was verified directly, unlike the earlier
unverified claims about alternative Go libraries.

**Dashboard camera:** native `BarcodeDetector` cannot be the only decoder. Current compatibility
data marks it experimental; desktop Chrome/Edge support is ChromeOS/macOS only, Firefox has no
support, and Safari requires a preference [8]. That does not cover Kongtrol's Windows WebView2 and
browser matrix.

`zxing-wasm/reader` supports QR and multiple results, accepts Blob/File/ImageData, and its reader
WASM is about 936 KiB [6]. Its licenses are documented as Apache-2.0/BSD-3-Clause/MIT. GitHub showed
an active v3.1.9 release (2026-12-11). The default loader fetches WASM from jsDelivr, which would
violate local-only behaviour; Kongtrol must bundle and self-host the exact matching WASM and set
`locateFile`. The current dashboard CSP blocks WebAssembly unless `script-src` includes
`'wasm-unsafe-eval'` [9]. Adding that narrow keyword is an ADR/security decision, not permission to
add `unsafe-eval` or inline script.

A coherent proposal is **Go decoding for CLI and uploaded-image API**, and **self-hosted zxing-wasm
for live browser camera frames**. Both produce untrusted text that enters the same daemon preview
and validator. Alternatively, sending downscaled camera frames to the Go endpoint would share one
decoder but increase local request traffic and needs latency testing. The ADR should benchmark both
before settling.

### Image and camera limits

Go explicitly recommends `image.DecodeConfig` before `Decode` for untrusted images to prevent
resource exhaustion [10]. Proposed starting ceilings, **not measured decoder requirements**:

- Accept PNG and JPEG initially, at most **10 MiB encoded** and **20 megapixels**, with checked
  width×height arithmetic and a dimension ceiling of 16,384. Reject SVG and unsupported formats;
  do not add WebP solely because a browser can display it.
- Cap decoded QR text at **16 KiB** before normal WireGuard validation (well above a typical config,
  far below the generic 512 KiB file ceiling). Bound decode CPU/time and cancel on request close.
- Use `TRY_HARDER` for image files, following Android's ZXing use [1]. Test rotations, perspective,
  low contrast, damage and inverted colours rather than promising support without measurements.
- Multi-reader support exists in both candidates [5][6]. Deduplicate identical payloads. If several
  distinct valid WireGuard configs are present, show a selection step (or explicitly reject
  ambiguity in the ADR); never silently pick the first. Invalid decodes produce a generic result,
  not payload excerpts.

Camera uses `getUserMedia({video: ..., audio: false})`, which requires permission and a secure
context; localhost is included, and denied/absent cameras have distinct browser errors [7]. Video
should start only after the user presses "Usar cámara". Stop every track on success, cancel,
timeout, sheet close and component unmount. Request no audio. Capture one downscaled frame at a
time, with no recording, persistence or external request. A 60-second scan window with a clear
retry action is a proposed UX bound. Test the actual loopback bind and browser permissions;
127.0.0.1/localhost secure-context behaviour in every supported webview is **no verificado** here.

### Work bound of the Go decoder (measured 2026-12-30)

The pixel ceilings proposed above do not bound decode work on their own. Both of gozxing
v0.1.1's finders pick patterns with three nested loops over every finder-like candidate
(`qrcode/detector/finder_pattern_finder.go`, `SelectBestPatterns`;
`multi/qrcode/detector/multi_finder_pattern_finder.go`, `selectMultipleBestPatterns`) and
only skip ahead when module sizes differ, so time grows with the cube of how many same-size
finder patterns the picture holds, whatever its resolution. Measured on the reference Windows
machine (Ryzen 7 5825U), regular grids of finder patterns at 4 px per module through
`profileimport.DecodeQR`:

| Finder patterns | PNG size | Decode |
|---|---|---|
| 36 | 446 B | 55 ms |
| 49 | 567 B | 115 ms |
| 144 | 1.6 KB | 1.9 s |
| 225 | 2.5 KB | 8.9 s |
| 324 | 3.5 KB | 32 s |
| 400 (720 × 720) | 4.3 KB | over 20 s, then abandoned |

At the 20-megapixel ceiling a blank picture takes 0.37 s, one code scaled 44× 1.2 s and a
checker texture 0.41 s; sheets of real codes are cheap (25 identical codes 63 ms, 36 distinct
145 ms). Two fuzz runs over mutated PNG/JPEG seeds (60 s, then 150 s with a failure above two
seconds: 359,347 inputs) found no slow input: the cost needs many same-size finder patterns,
which random mutation does not build. While such a picture decodes nothing else can, because
the one decode turn stays taken and the decoder cannot be interrupted.

Kongtrol therefore counts finder-like patterns first, with gozxing's own exported row test and
cross checks over the same rows its multi finder scans (`finderPatterns` in
`internal/profileimport/qr.go`), and refuses more than 40 with `api.err.import_qr_too_many`
before any search starts (one code has three patterns). The 400-pattern picture is now
refused in 10 ms. **No verificado:** real photographs with busy or regular backgrounds (grids,
fences, text) — how many patterns their cross-checked count yields was measured only on
synthetic pictures — and whether `zxing-wasm` (zxing-cpp's finder, a different algorithm) has
a comparable worst case on camera frames. Source: gozxing v0.1.1 in the module cache,
accessed 2026-12-30.

### Shared corpus outcomes (measured 2026-12-30)

`internal/profileimport/testdata/qr/` holds 29 synthetic pictures (generated with gozxing,
byte-deterministic; 281 KiB) and one manifest, `corpus.json`, against which both decoders are
asserted: Go through `DecodeQR` (`TestQRCorpusGoOutcomes`) and `zxing-wasm` 3.1.9 in Node with
the camera's options (`web/ui/src/components/add/qrCorpus.test.ts`). Full table in the folder's
`README.md`; summary:

- Both read: 8 to 1 px per module, two symbol versions, damage within every error-correction
  level, a 90° turn, blur, soft focus, low contrast, a scratch, JPEG quality 60, a sheet of
  identical codes; both refuse damage beyond the level, a block over a finder pattern and dot
  modules, and both answer "several" for a sheet of distinct codes.
- **They disagree on one case:** an inverted code (white on black) is read by zxing-wasm and
  never by gozxing, so the camera accepts a picture that an image file refuses.
- Neither reads these synthetic pictures turned 17° or seen in perspective. On the rotation the
  frame clips a corner from 15° on, and both still read 13°: treat the angle as a property of
  this corpus, not a limit of either decoder. **No verificado** on real photographs.
- An earlier reading here, "a quarter-size code is unreadable", was an artifact: the reduced
  copies had a module pitch that is not a whole number of pixels. An evenly rendered 1–2 px
  module is read.
- The WASM side runs in Node from image files; the camera feeds raw canvas pixels instead, and
  no browser or WebView2 was exercised (**no verificado**). Nothing was captured from official
  WireGuard clients.

### CLI/panel parity and preview

Image import can be fully shared: `kongtrol profile import <qr-image>` (or an explicit QR flag chosen
by the CLI ADR) decodes locally and calls the same `check`/save path as the dashboard. The panel's
native image picker can send the bounded image to the daemon. Camera is naturally interactive:
the CLI should offer a command that opens the authenticated Add sheet's camera flow, while scripts
use image files. The exact command UX remains for the ADR; a native cross-platform CGO camera
stack would conflict with the current pure-Go build direction.

Both sources converge on the existing ADR-0118 review: decoded type WireGuard, proposed name,
`exists` and validation result, with no persisted file for check. On save, `profileimport.Import`
writes the normal 0600 `.conf`; no PNG/JPEG, frame, decoded text cache or QR metadata is retained.

## Hostile and compatibility tests

- Real WireGuard-generated QR fixtures at several sizes/error-correction levels; rotated, cropped,
  perspective-distorted, blurred, damaged, inverted and low-contrast images.
- Valid non-WireGuard QR, text with hooks/unknown keys, malformed keys, empty/oversized payload and
  invalid UTF-8. No private text leaks into errors/logs/audit.
- No QR, one QR, repeated identical QRs, several distinct valid QRs and a mixture of valid/invalid.
- Truncated/invalid PNG/JPEG, decompression bomb dimensions, huge encoded file, integer-overflow
  dimensions and decode cancellation/deadline.
- Camera denied, absent, busy, disconnected and permission prompt ignored; track cleanup on every
  exit and only one scan loop active.
- WebView2 Windows plus supported browsers; WASM served only from same origin, CSP test proves no
  CDN and no `unsafe-eval`/`unsafe-inline`; offline camera scan works.
- CLI image and dashboard image/camera produce identical validation and saved profile semantics.

## Confidence

High for official WireGuard payload handling, browser camera/security constraints, CSP requirement
and Go image guidance (primary sources). High for library licenses/API from direct source. Medium
for gozxing maintenance/suitability and zxing-wasm runtime compatibility until benchmarks and real
fixtures run. Low for final camera architecture and numeric limits until latency, decode success
and memory are measured.

## Open questions

- Benchmark gozxing against official-client ZXing fixtures; compare live-camera latency with local
  WASM versus bounded daemon frame decoding.
- Decide multiple-distinct-QR UX: reuse candidate selection or reject ambiguity.
- Confirm camera secure-context behaviour on the exact loopback host and Windows WebView2 runtime.
- Approve the narrow CSP `wasm-unsafe-eval` addition if browser WASM is selected.
- Define the CLI camera handoff wording and test cancellation back to the terminal.
- Measure the finder-pattern count on real phone photographs with busy backgrounds (a false
  `api.err.import_qr_too_many`), and zxing-wasm's worst case on a camera frame full of codes.
- Decide whether the Go decoder retries with inverted luminance (the ZXing idiom) so image files
  match the camera on inverted codes, at the price of a second search on every unreadable picture.

## Used by

- [ADR-0153](../adr/0153-local-wireguard-qr-image-and-camera-import.md)
