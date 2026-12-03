import { useEffect, useSyncExternalStore } from 'react'
import { motionDisabled, subscribeMotion } from '../motion/preference'

export function useSmoothScroll(enabled: boolean) {
  const disabled = useSyncExternalStore(subscribeMotion, motionDisabled, () => true)
  useEffect(() => {
    if (!enabled || disabled) return
    const query = matchMedia('(prefers-reduced-motion: no-preference) and (pointer: fine) and (min-width: 900px)')
    if (!query.matches) return
    let disposed = false
    let cleanup = () => {}
    const timer = window.setTimeout(() => {
      void import('lenis').then(({ default: Lenis }) => {
        if (disposed || !query.matches) return
        const lenis = new Lenis({ autoRaf: false, duration: 0.8, smoothWheel: true, anchors: false })
        let frame = 0, until = 0
        const tick = (time: number) => {
          lenis.raf(time)
          if (!document.hidden && (time < until || Math.abs(lenis.velocity) > 0.1)) frame = requestAnimationFrame(tick)
          else frame = 0
        }
        const wheel = () => {
          until = performance.now() + 1200
          if (!frame) frame = requestAnimationFrame(tick)
        }
        const visibility = () => { if (document.hidden) { cancelAnimationFrame(frame); frame = 0 } }
        const change = () => { if (!query.matches) cleanup() }
        window.addEventListener('wheel', wheel, { passive: true })
        document.addEventListener('visibilitychange', visibility)
        query.addEventListener('change', change)
        cleanup = () => {
          cancelAnimationFrame(frame)
          window.removeEventListener('wheel', wheel)
          document.removeEventListener('visibilitychange', visibility)
          query.removeEventListener('change', change)
          lenis.destroy()
        }
      }).catch(() => {})
    }, 1500)
    return () => { disposed = true; clearTimeout(timer); cleanup() }
  }, [enabled, disabled])
}
