import { useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from 'react'
import './network-stage.css'

const subscribeMotion = (notify: () => void) => {
  const query = matchMedia('(prefers-reduced-motion: reduce)')
  query.addEventListener('change', notify)
  return () => query.removeEventListener('change', notify)
}

// feature:brand_motion
export default function NetworkStage({ mode, children }: {
  mode: 'guardian' | 'download'; children?: ReactNode
}) {
  const root = useRef<HTMLDivElement>(null)
  const [finished, setFinished] = useState(false)
  const reducedMotion = useSyncExternalStore(subscribeMotion, () => matchMedia('(prefers-reduced-motion: reduce)').matches, () => true)
  useEffect(() => {
    const element = root.current
    if (!element || finished || reducedMotion) return
    const reduced = matchMedia('(prefers-reduced-motion: reduce)')
    const saveData = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection?.saveData
    if (reduced.matches || saveData) return
    let disposed = false
    let cleanup = () => {}
    let visible = true
    const timer = window.setTimeout(() => setFinished(true), 4500)
    const observer = new IntersectionObserver(entries => {
      visible = entries[0].isIntersecting
      element.dispatchEvent(new CustomEvent('network-visibility', { detail: visible && !document.hidden }))
    })
    observer.observe(element)
    const visibility = () => element.dispatchEvent(new CustomEvent('network-visibility', { detail: visible && !document.hidden }))
    document.addEventListener('visibilitychange', visibility)

    void import('gsap').then(({ gsap }) => {
      if (disposed || reduced.matches) return
      const context = gsap.context(() => {
        gsap.to('[data-breathe]', { y: -8, scale: 1.018, duration: 3.5, repeat: -1, yoyo: true, ease: 'sine.inOut' })
        gsap.to('[data-node]', { scale: 1.15, transformOrigin: '50% 50%', duration: 2.5, stagger: { each: 0.2, repeat: -1, yoyo: true }, ease: 'sine.inOut' })
        gsap.to('[data-pulse]', { strokeDashoffset: -120, duration: 2, stagger: 0.18, repeat: -1, ease: 'none' })
        gsap.to('[data-digit]', { opacity: 0.7, duration: 1.5, stagger: { each: 0.18, repeat: -1, yoyo: true }, ease: 'sine.inOut' })
      }, element)
      const animations = context.getTweens()
      const toggle = (event: Event) => {
        const running = (event as CustomEvent<boolean>).detail
        animations.forEach((animation: { resume(): unknown; pause(): unknown }) => running ? animation.resume() : animation.pause())
      }
      element.addEventListener('network-visibility', toggle)
      cleanup = () => { context.revert(); element.removeEventListener('network-visibility', toggle) }
      visibility()
    }).catch(() => { /* The static illustration remains usable without animation. */ })
    return () => {
      disposed = true
      window.clearTimeout(timer)
      cleanup()
      observer.disconnect()
      document.removeEventListener('visibilitychange', visibility)
    }
  }, [mode, finished, reducedMotion])

  return (
    <div className={`network-stage network-stage--${mode}`} ref={root} data-motion-finished={finished || undefined}>
      {children}
    </div>
  )
}
