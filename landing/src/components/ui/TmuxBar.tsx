import { useEffect, useState } from 'react'
import type { Lang } from '../../i18n'
import { type PageId, pathFor } from '../../site'
import MotionControl from '../MotionControl'
import { navigationLabels, navigationPages } from './siteNavigation'

// feature:landing_navigation
export default function TmuxBar({ lang, page }: { lang: Lang; page: PageId }) {
  const [clock, setClock] = useState('')
  const [footerVisible, setFooterVisible] = useState(false)
  useEffect(() => {
    const tick = () => {
      const date = new Date()
      setClock(`${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`)
    }
    tick()
    const timer = window.setInterval(tick, 20_000)
    return () => window.clearInterval(timer)
  }, [])
  useEffect(() => {
    const footer = document.querySelector('.footer')
    if (!footer || typeof IntersectionObserver === 'undefined') return
    const observer = new IntersectionObserver(([entry]) => setFooterVisible(entry.isIntersecting),
      { rootMargin: '0px 0px -32px 0px' })
    observer.observe(footer)
    return () => observer.disconnect()
  }, [])
  const labels = navigationLabels(lang)
  return <nav className={`tmux-bar tone-ink${footerVisible ? ' is-footer-visible' : ''}`}
    aria-label={lang === 'es' ? 'Navegación principal' : 'Main navigation'}>
    <span className="tmux-session" aria-hidden="true">[kongtrol]</span>
    <ul className="tmux-windows">
      {navigationPages.map((id, index) => <li key={id}><a href={pathFor(id, lang)} className={page === id ? 'active' : undefined}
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
