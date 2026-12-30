/// <reference types="node" />
// Kongtrol UI tests — the shared QR corpus on the browser side (ADR-0153).
// The camera's decoder (zxing-wasm/reader, the same one QRCamera.tsx drives)
// decodes every picture in internal/profileimport/testdata/qr and the result
// must match the "wasm" outcome recorded in that directory's corpus.json —
// the same manifest the Go decoder (internal/profileimport/qr_corpus_test.go)
// is judged against, so a decoder upgrade that moves a case is noticed on
// both sides.
//
// The WASM runs in Node here, not in a browser or WebView2: no camera, no
// MediaDevices, no page CSP (the project's Vitest jsdom environment is
// irrelevant to the decoder — the wasm is instantiated by Node's own
// WebAssembly). The corpus pictures arrive as encoded PNG/JPEG bytes, so
// ZXing-C++'s own image reader extracts the pixels (readBarcodesFromImage);
// in production the camera feeds raw canvas pixels (readBarcodesFromPixmap).
// The decode options are exactly the ones the camera passes. The module
// loads from the installed package's own zxing_reader.wasm, resolved through
// the package exports and given to prepareZXingModule as bytes — never the
// library's CDN default, never the network.
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { beforeAll, describe, expect, it } from 'vitest'
import type { ReadResult, ReaderOptions } from 'zxing-wasm/reader'

// The corpus lives with the Go decoder it shares; resolved from this file, never cwd.
const corpusDir = resolve(dirname(fileURLToPath(import.meta.url)), '../../../../../internal/profileimport/testdata/qr')

interface CorpusOutcome {
  outcome: 'decoded' | 'multiple' | 'none'
  valid_config: boolean
}

interface CorpusCase {
  file: string
  payload: string
  transform: string
  expect: { go: CorpusOutcome; wasm: CorpusOutcome }
}

interface Corpus {
  version: number
  payloads: Record<string, string>
  cases: CorpusCase[]
}

const corpus: Corpus = JSON.parse(readFileSync(resolve(corpusDir, 'corpus.json'), 'utf8'))

// Exactly what QRCamera.tsx passes to readBarcodes (formats, tryHarder, the
// eight-symbol cap for multi-code pictures, plain text).
const cameraOptions: ReaderOptions = {
  formats: ['QRCode'],
  maxNumberOfSymbols: 8,
  tryHarder: true,
  textMode: 'Plain',
}

/** Distinct valid texts, at most 16 KiB each — QRCamera.tsx's validTexts. */
const keptTexts = (results: ReadResult[]): string[] => [
  ...new Set(results.filter((result) => result.isValid && result.text.length <= 16 * 1024).map((result) => result.text)),
]

let readBarcodes: (input: Uint8Array, readerOptions?: ReaderOptions) => Promise<ReadResult[]>

beforeAll(async () => {
  const reader = await import('zxing-wasm/reader')
  // Same-origin WASM (ADR-0153): there is no /assets URL to point locateFile
  // at in Node (and Node's fetch does not read file: URLs), so the module is
  // handed the bytes of the installed package's own zxing_reader.wasm,
  // resolved through the package exports. Overrides replace the defaults,
  // so the CDN locator is never in play.
  const bytes = readFileSync(createRequire(import.meta.url).resolve('zxing-wasm/reader/zxing_reader.wasm'))
  reader.prepareZXingModule({
    overrides: { wasmBinary: bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength) },
  })
  readBarcodes = reader.readBarcodes
})

describe('QR corpus decodes the same on zxing-wasm', () => {
  it('corpus.json lists a known payload and outcome for every case', () => {
    expect(corpus.version).toBe(1)
    expect(corpus.cases.length).toBeGreaterThan(0)
    for (const c of corpus.cases) {
      expect(corpus.payloads[c.payload], `${c.file}: unknown payload id`).toBeTruthy()
      for (const side of ['go', 'wasm'] as const) {
        expect(['decoded', 'multiple', 'none'], `${c.file}: ${side} outcome`).toContain(c.expect[side].outcome)
      }
    }
  })

  for (const c of corpus.cases) {
    it(c.file, async () => {
      const bytes = readFileSync(resolve(corpusDir, c.file))
      const results = await readBarcodes(new Uint8Array(bytes), cameraOptions)
      const texts = keptTexts(results)
      if (c.expect.wasm.outcome === 'decoded') {
        // Exactly one distinct text, and it is the recorded payload.
        expect(texts, `${c.file} (${c.transform})`).toEqual([corpus.payloads[c.payload]!])
      } else if (c.expect.wasm.outcome === 'multiple') {
        expect(texts.length, `${c.file} (${c.transform})`).toBeGreaterThan(1)
      } else {
        expect(texts, `${c.file} (${c.transform})`).toEqual([])
      }
    }, 30_000)
  }
})
