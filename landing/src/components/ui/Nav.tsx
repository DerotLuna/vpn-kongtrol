import { type MouseEvent, useEffect, useRef, useState } from 'react'
import type { Lang } from '../../i18n'
import { GITHUB_REPO } from '../../links'
import { type PageId, pathFor } from '../../site'
import { chooseLang } from '../../hooks/usePreferences'
import { useIsMobile } from '../../hooks/useVisitor'
import { CTA_COPY, DOWNLOAD_SECTION_ID, downloadHref, DownloadIcon, GitHubIcon } from './downloadCta'
import SendToComputer from './SendToComputer'
import './download-cta.css'

interface Props { page: PageId; lang: Lang }

function currentAnchor(navH: number): string | null {
  if (window.scrollY < 40) return null
  let id: string | null = null
  for (const el of document.querySelectorAll<HTMLElement>('main section.section[id], main .guide-section[id]')) {
    if (el.getBoundingClientRect().top <= navH + (window.innerHeight - navH) / 3) id = el.id
  }
  return id
}

// feature:landing_navigation
export default function Nav({ page, lang }: Props) {
  const navRef = useRef<HTMLElement>(null)
  const [scrolled, setScrolled] = useState(false)
  const [away, setAway] = useState(false)
  const [ownCtaInView, setOwnCtaInView] = useState(page === 'home')
  const mobile = useIsMobile()
  const cta = CTA_COPY[lang]
  const nextLang = lang === 'es' ? 'en' : 'es'
  const languageLabel = lang === 'es' ? 'Cambiar a inglés' : 'Switch to Spanish'
  const githubLabel = __GITHUB_STARS__ === null ? cta.githubLabel
    : `${cta.githubLabel} · ${__GITHUB_STARS__} ${lang === 'es' ? 'estrellas' : 'stars'}`

  useEffect(() => {
    document.documentElement.dataset.ready = ''
    let frame = 0
    let previous = window.scrollY
    let travel = 0
    const read = () => {
      frame = 0
      const y = Math.max(0, Math.min(window.scrollY, document.documentElement.scrollHeight - innerHeight))
      const delta = y - previous
      previous = y
      setScrolled(y > 16)
      if (y < 80) { setAway(false); travel = 0; return }
      if (delta === 0) return
      travel = Math.sign(delta) === Math.sign(travel) ? travel + delta : delta
      if (travel > 16) setAway(!navRef.current?.contains(document.activeElement))
      else if (travel < -8) setAway(false)
    }
    const onScroll = () => { if (!frame) frame = requestAnimationFrame(read) }
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => { window.removeEventListener('scroll', onScroll); cancelAnimationFrame(frame) }
  }, [])

  useEffect(() => {
    if (page !== 'home') return
    const targets = ['hero-cta', DOWNLOAD_SECTION_ID].map(id => document.getElementById(id))
      .filter((el): el is HTMLElement => el !== null)
    if (!targets.length || typeof IntersectionObserver === 'undefined') { setOwnCtaInView(false); return }
    let io: IntersectionObserver | null = null
    let navH = -1
    const watch = (height: number) => {
      if (height === navH) return
      navH = height
      io?.disconnect()
      const inView = new Map<Element, boolean>()
      io = new IntersectionObserver(entries => {
        entries.forEach(entry => inView.set(entry.target, entry.isIntersecting))
        setOwnCtaInView([...inView.values()].some(Boolean))
      }, { rootMargin: `-${height}px 0px 0px 0px` })
      targets.forEach(target => io?.observe(target))
    }
    const nav = navRef.current
    if (!nav || typeof ResizeObserver === 'undefined') { watch(0); return () => io?.disconnect() }
    const ro = new ResizeObserver(([entry]) => watch(Math.round(entry.borderBoxSize?.[0]?.blockSize ?? entry.contentRect.height)))
    ro.observe(nav)
    return () => { ro.disconnect(); io?.disconnect() }
  }, [page])

  const toggleLanguage = (event: MouseEvent<HTMLAnchorElement>) => {
    chooseLang(nextLang)
    const anchor = currentAnchor(navRef.current?.getBoundingClientRect().height ?? 0)
    event.currentTarget.href = pathFor(page, nextLang) + (anchor ? '#' + anchor : '')
  }

  return <header ref={navRef} onFocusCapture={() => setAway(false)}
    className={`nav tone-ink${scrolled ? ' is-sticky' : ''}${away ? ' is-away' : ''}`}>
    <div className="nav-inner">
      <a href={page === 'home' ? '#motd' : pathFor('home', lang)} className="nav-logo">
        <img className="logo-mark" src={`${import.meta.env.BASE_URL}logo-kong-on-dark.png`}
          alt="" width={56} height={56} />
        <span className="nav-brand">Kongtrol<span className="nav-beta">beta</span></span>
      </a>
      <div className="nav-right">
        <span className={`nav-dl-slot${page === 'home' && ownCtaInView ? ' is-hidden' : ''}`}>
          {mobile ? <SendToComputer lang={lang} variant="compact" /> : (
            <a href={downloadHref(page, lang)} className="nav-dl">
              <DownloadIcon size={16} /><span className="nav-dl-label">{cta.navDownload}</span>
            </a>
          )}
        </span>
        <a href={GITHUB_REPO} className="nav-gh" target="_blank" rel="noreferrer" aria-label={githubLabel} title={githubLabel}>
          <GitHubIcon size={18} />
          <span className="nav-gh-name">GitHub</span>
          {__GITHUB_STARS__ !== null && <span className="nav-stars" aria-hidden="true">☆ {__GITHUB_STARS__.toLocaleString(lang)}</span>}
        </a>
        <a className="nav-lang-toggle" href={pathFor(page, nextLang)} hrefLang={nextLang}
          onClick={toggleLanguage} aria-label={languageLabel} title={languageLabel}>
          <span className="nav-lang-name" lang={nextLang}>{nextLang === 'en' ? 'English' : 'Español'}</span>
          <span className="nav-lang-short" aria-hidden="true">{nextLang.toUpperCase()}</span>
        </a>
      </div>
    </div>
  </header>
}
