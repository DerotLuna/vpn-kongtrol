<img src="../../assets/brand/logo-kong-64.png" alt="VPN Kongtrol" width="48" align="left" />

# ADR-0153: Decode WireGuard QR images locally and use the browser for camera capture

Version 1.0.0 · 2026-12-27

Status: Proposed · Date: 2026-12-27 · Decision-makers: project maintainer

Addresses [GitHub issue #65](https://github.com/DerotLuna/vpn-kongtrol/issues/65) and refines
[ADR-0118](0118-check-the-file-before-saving.md). Research:
[WireGuard QR imports](../research/2026-12-27-wireguard-qr-import.md).

## Context and Problem Statement

Official WireGuard mobile clients import a QR payload as wg-quick configuration text. Kongtrol
needs the same source in its pure-Go CLI and dashboard, plus camera capture, without sending private
keys or camera frames to an external service.

Image files and live camera have different constraints. Go can serve CLI and uploaded images with
one decoder. Browser camera capture needs a decoder that works in Windows WebView2 and supported
browsers; native `BarcodeDetector` does not have that coverage. Decoding also handles untrusted
images and secret-bearing output, so dimensions, work, errors and retention need explicit limits.

## Decision Drivers

- Preserve `CGO_ENABLED=0` CLI cross-builds and GUI/CLI parity.
- Keep every decode and validation local; no CDN, external QR service or frame upload off-host.
- Feed only decoded text into the existing WireGuard validator and ADR-0118 preview.
- Never expose private keys through logs, audits, errors, events or persistent image/frame caches.
- Bound encoded bytes, pixels, decoded text, scan duration and concurrent work.
- Stop the camera promptly on every exit and handle ambiguous/multiple QRs deterministically.

## Considered Options

1. `makiuchi-d/gozxing` for Go image decoding and self-hosted `zxing-wasm/reader` for live browser
   camera frames. Both produce untrusted text for the same daemon validator.
2. Go decoding for camera too, by repeatedly sending downscaled frames to the loopback daemon. One
   decoder, but additional request traffic, serialization and latency.
3. Native `BarcodeDetector` everywhere. Current browser/WebView coverage is insufficient.
4. A native CGO camera/decoder stack in the CLI. This would add per-OS camera permission, build and
   distribution complexity for an inherently visual workflow.

## Decision Outcome

Chosen: option 1, with option 2 retained only as a fallback if the required browser compatibility
checks fail.

### Image decoding in Go

Add `makiuchi-d/gozxing` using its tagged module version and the Go module lockfile; retain its MIT
and original ZXing Apache-2.0 notices. Use QR-only multi decoding with `TRY_HARDER`. The adapter
returns decoded text candidates, never renders or saves the image.

Accept **PNG and JPEG** only. Enforce **10 MiB encoded**, **20,000,000 pixels**, and maximum width
or height **16,384**, using checked multiplication and `image.DecodeConfig` before full decode.
Reject other signatures, including SVG and WebP, with a translated supported-format hint.

Bound decoded text to **16 KiB** before validation. One CPU-bound image decode may run at a time;
additional requests receive the translated busy response. Request cancellation stops waiting and
discards the result. Because a pure-Go third-party decode is not preemptible through `Context`, the
pixel/dimension ceilings and semaphore are the mandatory resource bounds; a deadline must not be
described as forcibly killing an in-progress decoder.

Repeated byte-identical QR payloads are deduplicated. Exactly one distinct valid WireGuard payload
continues to the normal name/review step. Zero QRs, no valid WireGuard QR, or more than one distinct
valid WireGuard payload get separate translated outcomes. Ambiguity is refused with "use an image
containing one configuration"; Kongtrol never silently picks the first. Invalid payloads do not
include decoded excerpts in errors.

### Camera in the dashboard

Camera starts only after an explicit "Usar cámara" action. Use
`getUserMedia({video: {facingMode: "environment"}, audio: false})`; fall back to a generic video
request if the environment-facing constraint is unavailable. Permission denial, no camera, busy or
disconnected devices and an ignored prompt get actionable ES/EN states. No audio is requested.

Capture at most **1280×720**, at most **4 frames/second**, with one decode in flight. Stop scanning
after **60 seconds** and offer Retry. Stop every media track and invalidate pending decode results
on success, cancel, timeout, sheet close, component unmount and device end. Never record or persist
video or frames.

Add `zxing-wasm/reader` at a locked version, configured for QR-only reads and one decode at a time.
Bundle its matching reader WASM in `web/ui` and serve it from the daemon's own origin using
`locateFile`; the library's default jsDelivr lookup is forbidden. Lazy-load decoder code only when
the QR flow opens.

Add only CSP capabilities required by this implementation: `script-src 'wasm-unsafe-eval'` and, if
a dedicated Worker is used, same-origin `worker-src 'self'`. Do not add `unsafe-eval` or
`unsafe-inline`. The WASM asset is covered by the existing UI no-sniff/immutable asset handling and
must have `application/wasm`.

The browser sends only the winning decoded text to the daemon's existing import check. Camera
frames and WASM reads remain in the browser; decoded text is sent only over the authenticated
loopback API. The daemon validates it again on save.

### Shared validation, CLI and retention

Decoded text becomes a `profileimport.Request` with type `wireguard`; accepted sections/directives
are exactly those of an ordinary `.conf`. Execution hooks and unknown/invalid material stay refused.
Check returns only normal metadata (type, proposed filename, `exists` and validation result), never
configuration content. Save writes the ordinary 0600 `.conf`.

`kongtrol profile import <image.png|image.jpg> [--check] [--create]` decodes through Go locally and
then follows the existing single-profile path. The dashboard image flow calls the same Go decoder
through the loopback API, so CLI and panel accept the same images.

`kongtrol profile import --camera` opens the authenticated Add sheet at
`?add=file&source=qr-camera` through `daemonctl.PanelURL`; it does not create a native camera stack.
The terminal explains that the browser is waiting for the QR and reports cancellation/completion.
Scripting and headless environments use image files. This preserves one complete GUI flow and a CLI
entry point without pretending a terminal can display camera video.

No input image, camera frame, decoded text cache or QR metadata is retained after the request. Audit
entries record only the import/check action and outcome, never payload, keys or image bytes.

## Consequences

- Good: image behaviour is shared and pure Go; camera works without native CGO dependencies.
- Good: all cryptographic material still passes one validator and no network service outside the
  machine receives it.
- Trade-off: two decoder implementations require a shared fixture corpus and may differ on damaged
  images; both still converge on identical WireGuard validation.
- Trade-off: WebAssembly adds about 936 KiB before compression to the lazy QR path and a narrow CSP
  exception. It is never loaded for unrelated pages.
- Multiple distinct valid configurations in one image are deliberately rejected rather than adding
  a secret-bearing candidate picker.

## Confirmation

- A shared corpus from official WireGuard clients covers sizes/error correction, rotation,
  perspective, blur, low contrast, inverted colour and damage. Compare Go/WASM outcomes and record
  unsupported cases honestly.
- Tests cover no QR, non-WireGuard QR, invalid/hook payloads, repeated identical QRs and multiple
  distinct valid QRs. Errors, logs, audits and events contain no decoded secrets.
- Fuzz malformed/truncated PNG/JPEG and headers with huge/overflowing dimensions. Verify encoded,
  pixel, text and concurrency limits and cancellation semantics.
- Browser tests prove same-origin WASM loading with the network offline, correct MIME/CSP and no
  `unsafe-eval`, `unsafe-inline` or CDN request.
- Camera tests cover permission denial/absence/busy/end/timeout and assert all tracks stop on every
  exit; no more than one decode loop or frame is in flight.
- Manual checks on Windows WebView2 and supported browsers verify loopback secure-context camera
  behaviour. This remains **no verificado** until run on the release matrix.
- CLI/panel image parity, `--camera` handoff/cancel, review-without-writes and final 0600 storage.
- CLI help/generated docs, API/security documentation and the landing guide in ES/EN explain local
  decoding, supported images, camera permission and the ambiguity rule.
- Benchmark decode memory/time and camera latency. If browser WASM compatibility fails, evaluate
  option 2 in a superseding ADR with measured frame traffic before replacing the decision.

The ADR can move to Accepted when the implementation and these checks pass.

## More Information

- [Research with official WireGuard, Go, browser and decoder sources](../research/2026-12-27-wireguard-qr-import.md)
- [ADR-0043: dashboard CSP](0043-new-dashboard-replaces-classic.md)
- [ADR-0062: authenticated loopback sessions](0062-origin-bound-sessions-token-rotation-listener-owner.md)
- [ADR-0118: review before saving](0118-check-the-file-before-saving.md)
