import { useEffect, useState, useSyncExternalStore } from 'react'
import type { Lang } from '../i18n'
import { motionPaused, restoreMotionPreference, setMotionPaused, subscribeMotion } from '../motion/preference'
import './motion-control.css'

// feature:brand_motion
export default function MotionControl({ lang }: { lang: Lang }) {
  const [ready, setReady] = useState(false)
  const paused = useSyncExternalStore(subscribeMotion, motionPaused, () => false)
  useEffect(() => { restoreMotionPreference(); setReady(true) }, [])
  if (!ready) return null
  const label = lang === 'es'
    ? (paused ? 'Reanudar animaciones' : 'Pausar animaciones')
    : (paused ? 'Resume animations' : 'Pause animations')
  return <button type="button" className="motion-control" aria-label={label} title={label} onClick={() => setMotionPaused(!paused)}>
    <svg viewBox="0 0 16 16" width="12" height="12" aria-hidden="true" fill="currentColor">
      {paused ? <path d="M4 2l9 6-9 6z" /> : <path d="M4 2h3v12H4zm5 0h3v12H9z" />}
    </svg>
  </button>
}
