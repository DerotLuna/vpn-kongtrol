import { useEffect, useRef, useSyncExternalStore } from 'react'
import { motionDisabled, subscribeMotion } from '../motion/preference'
import './network-field.css'

// feature:brand_motion
export default function NetworkField() {
  const canvas = useRef<HTMLCanvasElement>(null)
  const disabled = useSyncExternalStore(subscribeMotion, motionDisabled, () => true)
  useEffect(() => {
    const element = canvas.current
    const saveData = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection?.saveData
    if (!element || disabled || saveData) return
    let disposed = false
    let visible = false
    let cleanup = () => {}
    let loading = false
    const observer = new IntersectionObserver(entries => {
      visible = entries[0].isIntersecting
      if (!visible || loading) return
      loading = true
      void import('../motion/networkField').then(({ startNetworkField }) => {
        if (disposed) return
        cleanup = startNetworkField(element)
      }).catch(() => { /* The CSS backdrop remains when WebGL is unavailable. */ })
    }, { rootMargin: '100px' })
    observer.observe(element)
    return () => { disposed = true; observer.disconnect(); cleanup() }
  }, [disabled])
  return <canvas className="network-field" ref={canvas} aria-hidden="true" />
}
