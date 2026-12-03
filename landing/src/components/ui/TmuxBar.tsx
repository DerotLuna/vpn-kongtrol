import { useEffect, useState } from 'react'
import type { Lang } from '../../i18n'
import { type PageId, pathFor } from '../../site'
import MotionControl from '../MotionControl'

// feature:landing_navigation
export default function TmuxBar({ lang, page }: { lang: Lang; page: PageId }) {
  const [clock, setClock] = useState('')
  useEffect(() => {
    const tick = () => {
      const date = new Date()
      setClock(`${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`)
    }
    tick()
    const timer = window.setInterval(tick, 20_000)
    return () => window.clearInterval(timer)
  }, [])
  const labels = lang === 'es'
    ? { home: 'Inicio', guia: 'Guía', privacidad: 'Privacidad', seguridad: 'Seguridad', terminos: 'Términos' }
    : { home: 'Home', guia: 'Guide', privacidad: 'Privacy', seguridad: 'Security', terminos: 'Terms' }
  const pages: PageId[] = ['home', 'guia', 'privacidad', 'seguridad', 'terminos']
  return <nav className="tmux-bar tone-ink" aria-label={lang === 'es' ? 'Navegación principal' : 'Main navigation'}>
    <span className="tmux-session" aria-hidden="true">[kongtrol]</span>
    <ul className="tmux-windows">
      {pages.map((id, index) => <li key={id}><a href={pathFor(id, lang)} className={page === id ? 'active' : undefined}
        aria-current={page === id ? 'page' : undefined}>
        <span aria-hidden="true">{index}:</span>{labels[id]}{page === id && <span aria-hidden="true">*</span>}
      </a></li>)}
    </ul>
    <span className="tmux-right">
      <span className="tmux-shield" aria-hidden="true">⛨ armed</span>
      <MotionControl lang={lang} />
      <span className="tmux-sep" aria-hidden="true">│</span>
      <span className="tmux-clock" aria-hidden="true">{clock}</span>
    </span>
  </nav>
}
