import { useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from 'react'
import type { Lang } from '../i18n'
import './network-stage.css'

const subscribeMotion = (notify: () => void) => {
  const query = matchMedia('(prefers-reduced-motion: reduce)')
  query.addEventListener('change', notify)
  return () => query.removeEventListener('change', notify)
}

// feature:brand_motion
export default function NetworkStage({ mode, lang, children }: {
  mode: 'guardian' | 'download'; lang: Lang; children?: ReactNode
}) {
  const root = useRef<HTMLDivElement>(null)
  const [paused, setPaused] = useState(false)
  const reducedMotion = useSyncExternalStore(subscribeMotion, () => matchMedia('(prefers-reduced-motion: reduce)').matches, () => true)
  useEffect(() => {
    const element = root.current
    if (!element || paused || reducedMotion) return
    const reduced = matchMedia('(prefers-reduced-motion: reduce)')
    const saveData = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection?.saveData
    if (reduced.matches || saveData) return
    let disposed = false
    let cleanup = () => {}
    let visible = true
    const observer = new IntersectionObserver(entries => {
      visible = entries[0].isIntersecting
      element.dispatchEvent(new CustomEvent('network-visibility', { detail: visible && !document.hidden }))
    })
    observer.observe(element)
    const visibility = () => element.dispatchEvent(new CustomEvent('network-visibility', { detail: visible && !document.hidden }))
    document.addEventListener('visibilitychange', visibility)

    void import('gsap').then(async ({ gsap }) => {
      if (disposed || reduced.matches) return
      const context = gsap.context(() => {
        gsap.to('[data-breathe]', { y: -8, scale: 1.018, duration: 3.5, repeat: -1, yoyo: true, ease: 'sine.inOut' })
        gsap.to('[data-node]', { scale: 1.15, transformOrigin: '50% 50%', duration: 2.5, stagger: { each: 0.2, repeat: -1, yoyo: true }, ease: 'sine.inOut' })
        gsap.to('[data-pulse]', { strokeDashoffset: -120, duration: 2, stagger: 0.18, repeat: -1, ease: 'none' })
      }, element)
      const animations = context.getTweens()
      const toggle = (event: Event) => {
        const running = (event as CustomEvent<boolean>).detail
        animations.forEach((animation: { resume(): unknown; pause(): unknown }) => running ? animation.resume() : animation.pause())
      }
      element.addEventListener('network-visibility', toggle)
      cleanup = () => { context.revert(); element.removeEventListener('network-visibility', toggle) }
      visibility()
      if (mode !== 'download') return
      const { startNetwork } = await import('../motion/network')
      if (disposed || reduced.matches) return
      const stop = startNetwork(element)
      const previous = cleanup
      cleanup = () => { previous(); stop() }
      visibility()
    }).catch(() => { /* The static illustration remains usable without animation. */ })
    return () => {
      disposed = true
      cleanup()
      observer.disconnect()
      document.removeEventListener('visibilitychange', visibility)
    }
  }, [mode, paused, reducedMotion])

  return (
    <div className={`network-stage network-stage--${mode}`} ref={root} data-paused={paused || undefined}>
      {children}
      {mode === 'download' && <div className="network-canvas" aria-hidden="true" />}
      <button type="button" className="network-pause" aria-pressed={paused} onClick={() => setPaused(!paused)}>
        {lang === 'es' ? (paused ? 'Activar movimiento' : 'Pausar movimiento') : (paused ? 'Enable motion' : 'Pause motion')}
      </button>
    </div>
  )
}
