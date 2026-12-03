import { useDetectedOS, useIsMobile } from '../../hooks/useVisitor'
import { Lang } from '../../i18n'
import { GITHUB_RELEASES, GITHUB_REPO } from '../../links'
import { PageId, SITE_UPDATED, SITE_VERSION, pathFor } from '../../site'
import { downloadHref, FOOTER_ID, PrimaryDownload } from './downloadCta'
import SendToComputer from './SendToComputer'
import BackToTop from './BackToTop'
import MotionControl from '../MotionControl'
import { navigationLabels } from './siteNavigation'

interface Props {
  lang: Lang
  page?: PageId
}

// feature:landing_navigation
export default function Footer({ lang, page = 'home' }: Props) {
  const os = useDetectedOS()
  const mobile = useIsMobile()
  const labels = navigationLabels(lang)
  const copy = lang === 'es'
    ? {
      claim: 'Todas tus VPN bajo Kongtrol',
      tagline: 'Panel web y CLI completa. Local, gratis y de código abierto.',
      facts: ['beta', '15 VPN', 'Win / macOS / Linux', 'ES / EN', 'Apache-2.0'],
      wink: 'no place like 127.0.0.1',
      madeBy: ['Hecho con', 'por'],
      madeByHeart: 'cariño',
      latest: 'último release',
      license: 'Licencia (Apache-2.0)',
      downloads: 'Descargas',
    }
    : {
      claim: 'All your VPNs under Kongtrol',
      tagline: 'Web panel and a full CLI. Local, free and open source.',
      facts: ['beta', '15 VPNs', 'Win / macOS / Linux', 'ES / EN', 'Apache-2.0'],
      wink: 'no place like 127.0.0.1',
      madeBy: ['Made with', 'by'],
      madeByHeart: 'love',
      latest: 'latest release',
      license: 'License (Apache-2.0)',
      downloads: 'Downloads',
    }

  return (
    <footer id={FOOTER_ID} className="footer">
      <div className="container footer-inner">
        <div className="footer-motion"><span>{lang === 'es' ? 'Movimiento' : 'Motion'}</span><MotionControl lang={lang} /></div>
        <div className="footer-hero">
          <img
            className="footer-mark logo-mark"
            src={`${import.meta.env.BASE_URL}logo-kong-on-dark.png`}
            alt="Kongtrol"
            width={208}
            height={208}
            loading="lazy"
            decoding="async"
          />
          <div className="footer-hero-text">
            <p className="footer-claim">{copy.claim}</p>
            <p className="footer-tagline">{copy.tagline}</p>
            <div className="footer-cta">
              {mobile ? <SendToComputer lang={lang} /> : <PrimaryDownload lang={lang} os={os} page={page} />}
            </div>
          </div>
        </div>

        <div className="footer-grid">
          <nav className="footer-col" aria-label="Kongtrol">
            <p className="footer-col-title">Kongtrol</p>
            <ul>
              {(['home', 'guia'] as const).map(id => <li key={id}>
                <a className="footer-legal-link" data-site-page href={pathFor(id, lang)}
                  aria-current={page === id ? 'page' : undefined}>{labels[id]}</a>
              </li>)}
              <li><a className="footer-legal-link" href={downloadHref(page, lang)}>{copy.downloads}</a></li>
            </ul>
          </nav>
          <nav className="footer-col" aria-label="Legal">
            <p className="footer-col-title">Legal</p>
            <ul>
              {(['privacidad', 'seguridad', 'terminos'] as const).map(id => <li key={id}>
                <a className="footer-legal-link" data-site-page href={pathFor(id, lang)}
                  aria-current={page === id ? 'page' : undefined}>{labels[id]}</a>
              </li>)}
              <li><a className="footer-legal-link" href={`${GITHUB_REPO}/blob/main/LICENSE`}
                target="_blank" rel="noreferrer">{copy.license}</a></li>
            </ul>
          </nav>
          <div className="footer-term mono">
            <div>
              <span className="t-prompt">$ </span>
              <span className="t-cmd">kongtrol version</span>
            </div>
            {/* the latest stable release, baked at build time */}
            {__LATEST_RELEASE__ && (
              <div className="footer-term-out">
                <a href={GITHUB_RELEASES} target="_blank" rel="noreferrer" className="footer-gh-link">
                  kongtrol <span className="footer-version">{__LATEST_RELEASE__}</span> · {copy.latest}
                </a>
              </div>
            )}
            <div className="footer-term-out">
              kongtrol-site <span className="footer-version">{SITE_VERSION}</span> · {SITE_UPDATED} · <span className="t-dim">exit 0</span>
            </div>
            <div className="footer-term-cmd">
              <span className="t-prompt">$ </span>
              <span className="t-cmd">git clone</span>
            </div>
            <div className="footer-term-out">
              <a href={GITHUB_REPO} target="_blank" rel="noreferrer" className="footer-gh-link">
                <svg width="13" height="13" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
                  <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z"/>
                </svg>
                github.com/DerotLuna/vpn-kongtrol
              </a>
            </div>
          </div>
        </div>

        <div className="footer-meta">
          <ul className="footer-facts">
            {copy.facts.map(f => <li key={f}>{f}</li>)}
          </ul>
          {/* the author (ADR-0081): one person, not a company */}
          <span className="footer-made mono">
            {copy.madeBy[0]}{' '}
            <svg className="footer-heart" width="12" height="12" viewBox="0 0 16 16" role="img" aria-label={copy.madeByHeart}>
              <path fill="currentColor" d="M8 14.2 6.9 13.2C2.9 9.6.3 7.3.3 4.4.3 2.1 2.1.3 4.4.3c1.3 0 2.6.6 3.6 1.6C9 .9 10.3.3 11.6.3c2.3 0 4.1 1.8 4.1 4.1 0 2.9-2.6 5.2-6.6 8.8L8 14.2Z" />
            </svg>{' '}
            {copy.madeBy[1]}{' '}
            <a href="https://github.com/DerotLuna" target="_blank" rel="noreferrer" className="footer-gh-link">Rubén Luna</a>
          </span>
          <span className="footer-wink mono">{copy.wink}</span>
        </div>
      </div>

      <div className="footer-giant" aria-hidden="true">KONGTROL</div>
      <BackToTop lang={lang} />
    </footer>
  )
}
