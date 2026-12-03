import type { Lang } from '../../i18n'
import { type PageId, pathFor } from '../../site'
import MotionControl from '../MotionControl'

// feature:landing_navigation
export default function TmuxBar({ lang, page }: { lang: Lang; page: PageId }) {
  const labels = lang === 'es'
    ? { home: 'Inicio', guia: 'Guía', privacidad: 'Privacidad', seguridad: 'Seguridad', terminos: 'Términos' }
    : { home: 'Home', guia: 'Guide', privacidad: 'Privacy', seguridad: 'Security', terminos: 'Terms' }
  const pages: PageId[] = ['home', 'guia', 'privacidad', 'seguridad', 'terminos']
  return <nav className="tmux-bar tone-ink" aria-label={lang === 'es' ? 'Navegación principal' : 'Main navigation'}>
    <ul className="tmux-windows">
      {pages.map(id => <li key={id}><a href={pathFor(id, lang)} aria-current={page === id ? 'page' : undefined}>
        {labels[id]}
      </a></li>)}
    </ul>
    <span className="tmux-right">
      <span className="tmux-shield" aria-hidden="true">⛨ armed</span>
      <MotionControl lang={lang} />
    </span>
  </nav>
}
