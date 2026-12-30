// Kongtrol UI tests — the QR camera reader (ADR-0153) · v1.0.0 · 2026-12-27
//
// The camera only starts after the explicit button; at most one decode is in
// flight (including across a cancel → restart); every media track stops on
// every exit; pending permission prompts and late answers (a getUserMedia
// that resolves, a track that ends, a decode that finishes) end in
// actionable states and never answer a scan that already stopped.
import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ReadResult } from 'zxing-wasm/reader'
import { PreferencesProvider } from '../../app/PreferencesProvider'
import { json, stubFetch } from '../../test/fakes'
import { QRCamera } from './QRCamera'

const zxing = vi.hoisted(() => ({ prepareZXingModule: vi.fn(), readBarcodes: vi.fn() }))
vi.mock('zxing-wasm/reader', () => zxing)

const KEY = '[Interface]\nPrivateKey = qX4m2f8=\n'

class FakeTrack extends EventTarget {
  readonly kind = 'video'
  readonly label = 'Fake camera'
  stop = vi.fn()
}

class FakeStream {
  readonly tracks: FakeTrack[]
  constructor(tracks: FakeTrack[]) {
    this.tracks = tracks
  }
  getTracks(): FakeTrack[] {
    return this.tracks
  }
}

/** Every track this file ever handed to getUserMedia, for the stop checks. */
const created: FakeTrack[] = []

const makeStream = (trackCount = 1): MediaStream => {
  const tracks = Array.from({ length: trackCount }, () => new FakeTrack())
  created.push(...tracks)
  return new FakeStream(tracks) as unknown as MediaStream
}

/** ADR-0153: on every exit, every track of every stream was stopped. */
const expectAllTracksStopped = () => {
  for (const track of created) expect(track.stop).toHaveBeenCalled()
}

function deferred<T>(): { promise: Promise<T>; resolve: (value: T) => void; reject: (error: unknown) => void } {
  let resolve!: (value: T) => void
  let reject!: (error: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

/** One pending readBarcodes call per decode, resolvable by hand. */
const decodes: { promise: Promise<ReadResult[]>; resolve: (value: ReadResult[]) => void; reject: (error: unknown) => void }[] = []

const lastDecode = () => decodes[decodes.length - 1]!

const qr = (text: string): ReadResult => ({ isValid: true, text }) as unknown as ReadResult

const gum = vi.fn<(constraints: MediaStreamConstraints) => Promise<MediaStream>>()
let mediaDevices: { getUserMedia: typeof gum } | undefined

const canvas2d = {
  drawImage: vi.fn(),
  getImageData: vi.fn(() => ({ data: new Uint8ClampedArray(4), width: 1, height: 1, colorSpace: 'srgb' })),
  clearRect: vi.fn(),
}

beforeEach(() => {
  Object.defineProperty(navigator, 'languages', { value: ['en-US'], configurable: true })
  vi.useFakeTimers()
  mediaDevices = { getUserMedia: gum }
  Object.defineProperty(navigator, 'mediaDevices', { configurable: true, get: () => mediaDevices })
  gum.mockReset()
  created.length = 0
  decodes.length = 0
  zxing.readBarcodes.mockReset()
  zxing.readBarcodes.mockImplementation(() => {
    const one = deferred<ReadResult[]>()
    decodes.push(one)
    return one.promise
  })
  zxing.prepareZXingModule.mockReset()
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue(undefined)
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(() => canvas2d as unknown as CanvasRenderingContext2D)
  stubFetch({ 'GET /api/v1/preferences': () => json({ language: 'en', theme: '' }) })
})

afterEach(() => {
  vi.useRealTimers()
})

async function advance(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms)
  })
}

function drawCamera(onDecoded = vi.fn<(text: string) => void>()) {
  const view = render(
    <PreferencesProvider>
      <QRCamera onDecoded={onDecoded} />
    </PreferencesProvider>,
  )
  const video = view.container.querySelector('video')!
  Object.defineProperty(video, 'readyState', { value: 2, configurable: true })
  Object.defineProperty(video, 'videoWidth', { value: 1280, configurable: true })
  Object.defineProperty(video, 'videoHeight', { value: 720, configurable: true })
  return { view, onDecoded }
}

const pressUse = () => fireEvent.click(screen.getByRole('button', { name: 'Use camera' }))
const cancelCamera = () => fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))

async function startCamera() {
  pressUse()
  await advance(0)
}

describe('QRCamera (ADR-0153)', () => {
  it('never starts the camera on its own: only "Use camera" does', async () => {
    drawCamera()
    await advance(2000)
    expect(gum).not.toHaveBeenCalled()
    expect(zxing.prepareZXingModule).not.toHaveBeenCalled()
    expect(screen.getByText('The camera turns on only when you press “Use camera”. Video is processed on this computer and never recorded.')).toBeInTheDocument()
  })

  it('success: one decoded text once, the decoder same-origin and prepared once, every track stopped', async () => {
    const { onDecoded } = drawCamera()
    gum.mockResolvedValue(makeStream())
    await startCamera()
    expect(gum).toHaveBeenCalledTimes(1)
    expect(gum.mock.calls[0]?.[0]).toEqual({ video: { facingMode: 'environment', width: { ideal: 1280 }, height: { ideal: 720 } }, audio: false })
    expect(screen.getByText('Show one complete, sharp WireGuard QR. Scanning stops after 60 seconds.')).toBeInTheDocument()
    expect(zxing.prepareZXingModule).toHaveBeenCalledTimes(1)
    const prepare = zxing.prepareZXingModule.mock.calls[0]?.[0] as { overrides: { locateFile: (name: string) => string } }
    expect(prepare.overrides.locateFile('zxing_reader.wasm')).toBe(`${window.location.origin}/assets/zxing_reader.wasm`)
    zxing.readBarcodes.mockResolvedValue([qr(KEY)])
    await advance(250)
    expect(onDecoded).toHaveBeenCalledTimes(1)
    expect(onDecoded).toHaveBeenCalledWith(KEY)
    expectAllTracksStopped()
    expect(canvas2d.clearRect).toHaveBeenCalled()
    await advance(1000)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(1)
    expect(onDecoded).toHaveBeenCalledTimes(1)
  })

  it('cancel: tracks stop, nothing answers and no further decode runs', async () => {
    const { onDecoded } = drawCamera()
    const stream = makeStream()
    gum.mockResolvedValue(stream)
    await startCamera()
    await advance(250)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(1)
    cancelCamera()
    expectAllTracksStopped()
    expect(screen.getByText('The camera turns on only when you press “Use camera”. Video is processed on this computer and never recorded.')).toBeInTheDocument()
    // A track reporting its end after the cancel belongs to the old
    // generation: it must not flip the state again.
    const track = (stream as unknown as FakeStream).tracks[0]!
    await act(async () => {
      track.dispatchEvent(new Event('ended'))
    })
    expect(screen.getByText('The camera turns on only when you press “Use camera”. Video is processed on this computer and never recorded.')).toBeInTheDocument()
    await advance(1000)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(1)
    // A decode that only resolves after the cancel is dropped (ADR-0153).
    lastDecode().resolve([qr(KEY)])
    await advance(0)
    expect(onDecoded).not.toHaveBeenCalled()
  })

  it('unmount while scanning: tracks stop and no timer decodes afterwards', async () => {
    const { view, onDecoded } = drawCamera()
    gum.mockResolvedValue(makeStream())
    await startCamera()
    await advance(250)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(1)
    view.unmount()
    expectAllTracksStopped()
    await advance(2000)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(1)
    lastDecode().resolve([qr(KEY)])
    await advance(0)
    expect(onDecoded).not.toHaveBeenCalled()
  })

  it('unmount while the permission is pending: a late getUserMedia is stopped at once and stays quiet', async () => {
    const errors: string[] = []
    const errorSpy = vi.spyOn(console, 'error').mockImplementation((...args: unknown[]) => {
      errors.push(args.join(' '))
    })
    const pending = deferred<MediaStream>()
    gum.mockReturnValue(pending.promise)
    const { view, onDecoded } = drawCamera()
    await startCamera()
    expect(gum).toHaveBeenCalledTimes(1)
    view.unmount()
    const stream = makeStream()
    pending.resolve(stream)
    await advance(100)
    expectAllTracksStopped()
    expect(onDecoded).not.toHaveBeenCalled()
    expect(errors.some((line) => line.includes('act('))).toBe(false)
    errorSpy.mockRestore()
  })

  it('a getUserMedia that answers after a cancel → restart stops its own stream, not the newer one', async () => {
    drawCamera()
    const stale = makeStream()
    const live = makeStream()
    const first = deferred<MediaStream>()
    gum.mockReturnValueOnce(first.promise).mockResolvedValueOnce(live)
    await startCamera()
    expect(gum).toHaveBeenCalledTimes(1)
    cancelCamera()
    pressUse()
    await advance(0)
    expect(gum).toHaveBeenCalledTimes(2)
    expect(screen.getByText('Show one complete, sharp WireGuard QR. Scanning stops after 60 seconds.')).toBeInTheDocument()
    // The first request answers now: its own tracks stop, and the camera of
    // the running attempt is neither stopped nor dropped from `stream`.
    first.resolve(stale)
    await advance(0)
    ;(stale as unknown as FakeStream).tracks.forEach((track) => expect(track.stop).toHaveBeenCalled())
    ;(live as unknown as FakeStream).tracks.forEach((track) => expect(track.stop).not.toHaveBeenCalled())
    expect(screen.getByText('Show one complete, sharp WireGuard QR. Scanning stops after 60 seconds.')).toBeInTheDocument()
    cancelCamera()
    expectAllTracksStopped()
  })

  it('stops with the timeout state at 60 seconds and drops a decode that lands later', async () => {
    const { onDecoded } = drawCamera()
    gum.mockResolvedValue(makeStream())
    await startCamera()
    await advance(250)
    await advance(60_000)
    expect(screen.getByText('No QR code was found within 60 seconds.')).toBeInTheDocument()
    expect(screen.getByText('Retry with better lighting and the complete QR, or choose an image.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Retry camera' })).toBeInTheDocument()
    expectAllTracksStopped()
    const seen = zxing.readBarcodes.mock.calls.length
    await advance(2000)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(seen)
    lastDecode().resolve([qr(KEY)])
    await advance(0)
    expect(onDecoded).not.toHaveBeenCalled()
  })

  it('a track that ends on its own stops everything and shows the ended state', async () => {
    drawCamera()
    const stream = makeStream(2)
    gum.mockResolvedValue(stream)
    await startCamera()
    const track = (stream as unknown as FakeStream).tracks[0]!
    await act(async () => {
      track.dispatchEvent(new Event('ended'))
    })
    expect(screen.getByText('The camera disconnected or stopped responding.')).toBeInTheDocument()
    expect(screen.getByText('Reconnect it and retry, or choose an image.')).toBeInTheDocument()
    expectAllTracksStopped()
  })

  it('a refused permission ends in denied with its fix line', async () => {
    drawCamera()
    gum.mockRejectedValue(new DOMException('denied', 'NotAllowedError'))
    await startCamera()
    expect(screen.getByText('The browser does not have camera permission.')).toBeInTheDocument()
    expect(screen.getByText('Allow camera access for this local site in the browser, or import a PNG/JPEG image.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Retry camera' })).toBeInTheDocument()
  })

  it('no camera: NotFoundError and the missing mediaDevices case both end in missing', async () => {
    const first = drawCamera()
    gum.mockRejectedValue(new DOMException('none', 'NotFoundError'))
    await startCamera()
    expect(screen.getByText('No camera is available.')).toBeInTheDocument()
    first.view.unmount()
    mediaDevices = undefined
    drawCamera()
    const seen = gum.mock.calls.length
    await startCamera()
    expect(gum.mock.calls.length).toBe(seen)
    expect(screen.getByText('No camera is available.')).toBeInTheDocument()
    expect(screen.getByText('Connect a camera or choose the QR image.')).toBeInTheDocument()
  })

  it('a busy camera ends in busy', async () => {
    drawCamera()
    gum.mockRejectedValue(new DOMException('busy', 'NotReadableError'))
    await startCamera()
    expect(screen.getByText('Another application is using the camera.')).toBeInTheDocument()
    expect(screen.getByText('Close the other application and try again.')).toBeInTheDocument()
  })

  it('an unsupported environment constraint falls back to the generic video request', async () => {
    drawCamera()
    gum.mockRejectedValueOnce(new DOMException('over', 'OverconstrainedError'))
    gum.mockResolvedValueOnce(makeStream())
    await startCamera()
    expect(gum).toHaveBeenCalledTimes(2)
    expect(gum.mock.calls[1]?.[0]).toEqual({ video: true, audio: false })
    expect(screen.getByText('Show one complete, sharp WireGuard QR. Scanning stops after 60 seconds.')).toBeInTheDocument()
    cancelCamera()
    expectAllTracksStopped()
  })

  it('an ignored permission prompt ends in the prompt state; a late answer is dropped', async () => {
    const pending = deferred<MediaStream>()
    gum.mockReturnValue(pending.promise)
    const { onDecoded } = drawCamera()
    await startCamera()
    expect(screen.getByText('Waiting for camera permission…')).toBeInTheDocument()
    await advance(29_000)
    expect(screen.getByText('Waiting for camera permission…')).toBeInTheDocument()
    await advance(1_000)
    expect(screen.getByText('Camera permission is still pending.')).toBeInTheDocument()
    expect(screen.getByText('Answer the browser’s camera request (look at the address bar) or import the QR as a PNG/JPEG image.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Retry camera' })).toBeInTheDocument()
    // The request answers after the component gave up: its tracks stop right
    // there and nothing else happens.
    const stream = makeStream()
    pending.resolve(stream)
    await advance(250)
    expectAllTracksStopped()
    expect(onDecoded).not.toHaveBeenCalled()
    expect(zxing.readBarcodes).not.toHaveBeenCalled()
    expect(screen.getByText('Camera permission is still pending.')).toBeInTheDocument()
  })

  it('interval ticks while a decode is pending never start a second one', async () => {
    const { onDecoded } = drawCamera()
    gum.mockResolvedValue(makeStream())
    await startCamera()
    await advance(3000)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(1)
    lastDecode().resolve([])
    await advance(250)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(2)
    expect(onDecoded).not.toHaveBeenCalled()
    cancelCamera()
    expectAllTracksStopped()
  })

  it('one decode in flight across a cancel → restart: the stale decode cannot free the flag', async () => {
    const { onDecoded } = drawCamera()
    gum.mockResolvedValue(makeStream())
    await startCamera()
    await advance(250)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(1)
    cancelCamera()
    pressUse()
    await advance(0)
    expect(screen.getByText('Show one complete, sharp WireGuard QR. Scanning stops after 60 seconds.')).toBeInTheDocument()
    await advance(250)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(2)
    expect(zxing.prepareZXingModule).toHaveBeenCalledTimes(2)
    // The first scan's decode resolves while the second scan's is in flight:
    // its result is dropped and its finally must NOT clear the one-decode
    // flag, or the next ticks would start concurrent reads.
    decodes[0]!.resolve([qr(KEY)])
    await advance(3000)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(2)
    expect(onDecoded).not.toHaveBeenCalled()
    // Only the new generation's own decode finishing frees the flag.
    decodes[1]!.resolve([])
    await advance(250)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(3)
    cancelCamera()
    expectAllTracksStopped()
  })

  it('several distinct codes in one frame end in multiple and never answer', async () => {
    const { onDecoded } = drawCamera()
    gum.mockResolvedValue(makeStream())
    await startCamera()
    zxing.readBarcodes.mockResolvedValue([qr('a'.repeat(10)), qr('b'.repeat(10))])
    await advance(250)
    expect(screen.getByText('The camera sees several different codes.')).toBeInTheDocument()
    expect(screen.getByText('Show only one WireGuard QR at a time.')).toBeInTheDocument()
    expect(onDecoded).not.toHaveBeenCalled()
    expectAllTracksStopped()
  })

  it('a decoder failure ends in failed and stops scanning', async () => {
    drawCamera()
    gum.mockResolvedValue(makeStream())
    await startCamera()
    zxing.readBarcodes.mockRejectedValue(new Error('wasm unavailable'))
    await advance(250)
    expect(screen.getByText('Local QR scanning could not start.')).toBeInTheDocument()
    expect(screen.getByText('Retry or import the QR as PNG/JPEG.')).toBeInTheDocument()
    expectAllTracksStopped()
    const seen = zxing.readBarcodes.mock.calls.length
    await advance(1000)
    expect(zxing.readBarcodes).toHaveBeenCalledTimes(seen)
  })

  it('a module load failure ends in failed before any frame is read', async () => {
    drawCamera()
    gum.mockResolvedValue(makeStream())
    zxing.prepareZXingModule.mockImplementation(() => {
      throw new Error('module broken')
    })
    await startCamera()
    expect(screen.getByText('Local QR scanning could not start.')).toBeInTheDocument()
    expectAllTracksStopped()
    expect(zxing.readBarcodes).not.toHaveBeenCalled()
  })
})
