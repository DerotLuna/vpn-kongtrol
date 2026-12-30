// Kongtrol UI — B: QR camera reader (ADR-0153) · v1.0.0 · 2026-12-27
//
// Live WireGuard QR capture for the Add sheet's file step. The camera turns
// on only after "Usar cámara"; frames stay in this browser (never recorded,
// and the hidden canvas is cleared when scanning stops) and only the winning
// text reaches the daemon's local check. Bounds: 1280×720, 4 frames per
// second, exactly one decode in flight, a 60 s deadline, and an ignored
// permission prompt that ends in an actionable state after 30 s. Every media
// track stops on success, cancel, timeout, sheet close, unmount and device
// end, and anything that answers after its scan was stopped is dropped by
// the generation counter: a stale answer must never stop, clear or re-arm a
// newer attempt's state — including the "one decode in flight" flag, whose
// reset is generation-scoped so a cancelled decode cannot free the way for a
// second concurrent read. The decoder (zxing-wasm/reader) stays lazy and
// same-origin: imported and prepared once per camera start with locateFile,
// never the library's CDN default.
import { useEffect, useRef, useState } from 'react'
import { usePreferences } from '../../app/preferences-context'
import { Button } from '../ui/Button'
import type { ReadResult } from 'zxing-wasm/reader'

const SCAN_MS = 60_000
const FRAME_MS = 250
const PROMPT_MS = 30_000

type CameraState = 'idle' | 'starting' | 'scanning' | 'prompt' | 'denied' | 'missing' | 'busy' | 'ended' | 'timeout' | 'multiple' | 'failed'

const locateFile = (name: string) => new URL(`/assets/${name}`, window.location.origin).href

/** Distinct valid texts, at most 16 KiB each (ADR-0153). */
const validTexts = (results: ReadResult[]): string[] =>
  [...new Set(results.filter((result) => result.isValid && result.text.length <= 16 * 1024).map((result) => result.text))]

export function QRCamera({ onDecoded }: { onDecoded: (text: string) => void }) {
  const { t } = usePreferences()
  const video = useRef<HTMLVideoElement>(null)
  const canvas = useRef<HTMLCanvasElement>(null)
  const stream = useRef<MediaStream | null>(null)
  const timer = useRef<ReturnType<typeof setInterval> | null>(null)
  const deadline = useRef<ReturnType<typeof setTimeout> | null>(null)
  const promptTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const generation = useRef(0)
  const decoding = useRef(false)
  const [state, setState] = useState<CameraState>('idle')

  const stop = () => {
    generation.current++
    decoding.current = false
    if (timer.current) clearInterval(timer.current)
    if (deadline.current) clearTimeout(deadline.current)
    if (promptTimer.current) clearTimeout(promptTimer.current)
    timer.current = null
    deadline.current = null
    promptTimer.current = null
    stream.current?.getTracks().forEach((track) => track.stop())
    stream.current = null
    if (video.current) video.current.srcObject = null
    // The last frame must not stay behind in the hidden canvas (ADR-0153:
    // nothing is recorded or retained).
    const target = canvas.current
    const context = target?.getContext('2d')
    if (target && context) context.clearRect(0, 0, target.width, target.height)
  }

  useEffect(() => stop, [])

  const start = async () => {
    stop()
    const own = generation.current
    setState('starting')
    if (!navigator.mediaDevices?.getUserMedia) {
      setState('missing')
      return
    }
    // An ignored permission prompt must still end somewhere: after PROMPT_MS
    // stop waiting and say so; whenever the request answers later (or the
    // user retries, or the view closes) the generation check below drops it.
    promptTimer.current = setTimeout(() => {
      if (own !== generation.current) return
      stop()
      setState('prompt')
    }, PROMPT_MS)
    try {
      let got: MediaStream
      try {
        got = await navigator.mediaDevices.getUserMedia({
          video: { facingMode: 'environment', width: { ideal: 1280 }, height: { ideal: 720 } },
          audio: false,
        })
      } catch (err) {
        if (!(err instanceof DOMException) || err.name !== 'OverconstrainedError') throw err
        if (own !== generation.current) return
        got = await navigator.mediaDevices.getUserMedia({ video: true, audio: false })
      }
      if (own !== generation.current) {
        // Stale answer (cancel, retry, prompt given up, unmount): drop the
        // stream we just got. Stopping it here — not `stream.current`,
        // which may already belong to a newer attempt — is what keeps a
        // late getUserMedia from leaking its tracks or clobbering the
        // newer attempt.
        got.getTracks().forEach((track) => track.stop())
        return
      }
      if (promptTimer.current) {
        clearTimeout(promptTimer.current)
        promptTimer.current = null
      }
      stream.current = got
      got.getTracks().forEach((track) => track.addEventListener('ended', () => {
        if (own === generation.current) {
          stop()
          setState('ended')
        }
      }, { once: true }))
      // Lazy, same-origin decoder (ADR-0153): imported and prepared once per
      // camera start, never for pages that do not use the camera flow.
      const reader = await import('zxing-wasm/reader')
      if (own !== generation.current) return
      reader.prepareZXingModule({ overrides: { locateFile } })
      if (!video.current || !canvas.current) throw new Error('camera view unavailable')
      video.current.srcObject = got
      await video.current.play()
      if (own !== generation.current) return
      setState('scanning')
      deadline.current = setTimeout(() => {
        if (own !== generation.current) return
        stop()
        setState('timeout')
      }, SCAN_MS)
      timer.current = setInterval(() => {
        if (own !== generation.current || decoding.current || !video.current || !canvas.current || video.current.readyState < 2) return
        decoding.current = true
        const source = video.current
        const target = canvas.current
        const scale = Math.min(1, 1280 / source.videoWidth, 720 / source.videoHeight)
        target.width = Math.max(1, Math.round(source.videoWidth * scale))
        target.height = Math.max(1, Math.round(source.videoHeight * scale))
        const context = target.getContext('2d', { willReadFrequently: true })
        if (!context) {
          decoding.current = false
          return
        }
        context.drawImage(source, 0, 0, target.width, target.height)
        void reader.readBarcodes(context.getImageData(0, 0, target.width, target.height), {
          formats: ['QRCode'],
          maxNumberOfSymbols: 8,
          tryHarder: true,
          textMode: 'Plain',
        }).then((results) => {
          const texts = validTexts(results)
          if (own !== generation.current || texts.length === 0) return
          if (texts.length !== 1) {
            stop()
            setState('multiple')
            return
          }
          const text = texts[0]!
          stop()
          onDecoded(text)
        }).catch(() => {
          if (own === generation.current) {
            stop()
            setState('failed')
          }
        }).finally(() => {
          // Generation-scoped reset: the late finally of a cancelled scan
          // must never free the flag while a newer decode is in flight.
          if (own === generation.current) decoding.current = false
        })
      }, FRAME_MS)
    } catch (err) {
      // Stale start (a newer attempt took over, or the view is gone): do
      // not stop again — that would break the newer generation — and do not
      // overwrite its state.
      if (own !== generation.current) return
      stop()
      const name = err instanceof DOMException ? err.name : ''
      setState(name === 'NotAllowedError' || name === 'SecurityError' ? 'denied' : name === 'NotFoundError' ? 'missing' : name === 'NotReadableError' ? 'busy' : 'failed')
    }
  }

  const active = state === 'starting' || state === 'scanning'
  return (
    <div className="k-add-camera" aria-live="polite">
      <video ref={video} muted playsInline hidden={!active} aria-label={t('add.camera.preview')} />
      <canvas ref={canvas} hidden />
      {!active && <Button variant="tonal" onClick={() => void start()}>{t(state === 'idle' ? 'add.camera.use' : 'add.camera.retry')}</Button>}
      {active && <Button variant="outlined" onClick={() => { stop(); setState('idle') }}>{t('add.cancel')}</Button>}
      <p className="k-add__muted k-add__small">
        {state === 'starting' ? t('add.camera.starting') : state === 'scanning' ? t('add.camera.scanning') : state === 'idle' ? t('add.camera.hint') : t(`add.camera.${state}`)}
      </p>
      {state !== 'idle' && state !== 'starting' && state !== 'scanning' && <p className="k-add__small">{t(`add.camera.${state}.fix`)}</p>}
    </div>
  )
}
