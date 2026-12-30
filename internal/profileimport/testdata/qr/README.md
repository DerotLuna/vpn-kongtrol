# Shared QR corpus (ADR-0153)

Synthetic WireGuard-QR pictures that both QR decoders are checked against:
the Go decoder (`internal/profileimport/qr.go`, gozxing) and the browser
decoder (`zxing-wasm/reader`, the camera in `web/ui/src/components/add/QRCamera.tsx`).
`corpus.json` records, as reviewed data, the expected outcome of each side;
`TestQRCorpusGoOutcomes` (same package) asserts the Go column and
`web/ui/src/components/add/qrCorpus.test.ts` asserts the `wasm` column, so a
decoder upgrade that changes behaviour is noticed against the same files.

**The corpus is generated, not captured**: every file is derived
deterministically from fake payloads (the `aaaa`/`bbbb` fixture style, 10.x
addresses) by `internal/profileimport/qr_corpus_test.go`. It is NOT a set of
codes photographed from official WireGuard clients; real screenshots can
differ (device scaling, screen moiré, camera optics).

## Regenerate

```bash
go test ./internal/profileimport -run TestQRCorpusGenerate -update
```

(the same `-update` flag the forticlient golden tests use). The output is
byte-deterministic. `corpus.json` is NOT rewritten by the generator: its
expectations are hand-reviewed data, and the drift check inside
`TestQRCorpusGoOutcomes` fails if images and manifest stop matching.

## Cases

| file | transform |
|---|---|
| `scale-08..01.png` | one code at 8, 4, 3, 2 and 1 px per module, quiet zone fixed at 4 modules |
| `version-small.png` / `version-large.png` | the same payload as the smallest symbol that holds it (v5) / a longer payload in a v9 symbol |
| `ecc-{l,m,q,h}-{within,beyond}.png` | version 10, one level each; a white block sized to what the level corrects, then one a size larger (calibrated: the "beyond" square is grown until the decode refuses — H only falls at 28×28 after a 26×26 block still decodes) |
| `rotate-90.png` / `rotate-17.png` | turned 90° / 17° |
| `perspective.png` | laid onto a quadrilateral through a homography |
| `blur.png` / `soft-focus.png` | box blur ×3 / blur plus tonal range squeezed into [40, 215] |
| `contrast.png` | washed-out print: ink #505050 on paper #b0b0b0 |
| `inverted.png` | white modules on black |
| `scratch.png` / `occluded.png` / `dots.png` | a 2-module line over data modules / a solid block over the bottom-left finder / round dot modules |
| `jpeg-60.jpg` | JPEG re-encode, quality 60 |
| `sheet-identical.png` / `sheet-distinct.png` | the same code twice (deduplicates to one) / two distinct valid configurations |
| `receipt.png` | plain text, not a WireGuard configuration |

Outcomes: `decoded` (exactly one distinct text, the recorded payload),
`multiple` (several distinct texts), `none` (nothing readable). The receipt
is `decoded` with `valid_config: false` on both sides: the decoders DO decode
it; only the WireGuard validation rejects it (Go answers
`api.err.import_qr_invalid`).

## Measured outcomes (gozxing v0.1.1 vs zxing-wasm 3.1.9, 2026-12-29)

| case | Go | WASM |
|---|---|---|
| scale 8 / 4 / 3 px per module | decoded | decoded |
| scale 2 / 1 px per module | decoded | decoded |
| version small / large | decoded | decoded |
| ECC L/M/Q/H within | decoded | decoded |
| ECC L/M/Q/H beyond | none | none |
| rotate 90° | decoded | decoded |
| **rotate 17°** | **none** | **none** |
| **perspective** | **none** | **none** |
| blur / soft focus / contrast | decoded | decoded |
| **inverted** | **none** | **decoded** |
| scratch | decoded | decoded |
| occluded finder | none | none |
| **dots** | **none** | **none** |
| jpeg q60 | decoded | decoded |
| identical sheet | decoded | decoded |
| distinct sheet | multiple | multiple |
| receipt | decoded, not a config | decoded, not a config |

Unsupported cases, plainly:

- **Inverted colours**: Go never reads them (`api.err.import_qr_none`);
  zxing-wasm reads them (its `tryInvert` default). This is the one case where
  the two decoders disagree.
- **Rotation beyond ~13°**: both decoders stop reading these synthetic
  pictures between 13° and 15° (90° turns are fine for both). Real photos of
  codes leave more margin than these frames do; treat the angle numbers as
  measured on this corpus, not as universal limits.
- **Perspective**: gozxing does not recover the homography, and zxing-wasm —
  which handles perspective in real camera frames — also refused this
  synthetic file. The case documents a shared blind spot of this corpus'
  rendering, not a verified property of either decoder on real photos.
- **Dot style**: round modules defeat both decoders on this file.
- **Occluded finder**: a block over a finder pattern is unreadable for both.
- Level H on a version-10 symbol corrects an enormous white block (26×26
  modules still decodes); only a 28×28 block defeats it.
- The Go decoder DOES read 1–2 px per module here (TRY_HARDER upscales), even
  though `qr_more_test.go` records refusals for averaged, unevenly pitched
  copies at the same nominal scale: the failure there comes from the
  non-integer module pitch of the sheet renderer, not from the resolution.

Honest limits of this comparison:

- Both sides run in tests, not in the shipping surfaces: Go through
  `DecodeQR` exactly as the API/CLI call it; WASM in Node (Vitest), fed whole
  PNG/JPEG files, with the same options the camera passes (`QRCode`,
  `tryHarder`, 8 symbols, plain text). The production camera feeds raw canvas
  pixels (`readBarcodesFromPixmap`) instead of encoded files
  (`readBarcodesFromImage`), and no test here exercises a real browser or
  WebView2 — that remains **no verificado** (ADR-0153 keeps the manual checks
  on the release matrix).
- Everything here is synthetic (generated with gozxing); nothing was captured
  from official WireGuard clients.
