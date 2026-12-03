import { Lang } from '../../i18n'
import { pathFor } from '../../site'
import './providers.css'

interface Props {
  lang: Lang
}

// yes: works (direct group). auto: Kongtrol connects through the official
// CLI. manual: you connect in the app, Kongtrol attaches. partial: works with
// a limit (see the group note).
type Support = 'yes' | 'auto' | 'manual' | 'partial'
type OS = 'win' | 'mac' | 'linux'
type LegendItem = { s: Exclude<Support, 'yes'>; text: string }

type Provider = {
  name: string
  kind: 'privacy' | 'enterprise' | 'open' | 'network'
  os: Partial<Record<OS, Support>> // missing OS = not supported
}

// Attach group: provider adapters on internal/vpn/appattach.
// NordVPN: official CLI on Windows + Linux (platform_windows.go / platform_linux.go),
// attach only on macOS (platform_other.go). Proton: CLI on Linux only
// (platform_linux.go). Surfshark: no CLI, AutoConnect nil (cli.go).
// FortiClient: Windows strategies per ADR-0020. macOS/Linux are still "no
// verificado" in docs/forticlient-support.md (the technical truth); the owner
// decided to list them as plain chips, with no qualifier, and take problems
// as GitHub issues.
const ATTACH: Provider[] = [
  { name: 'NordVPN', kind: 'privacy', os: { win: 'auto', mac: 'manual', linux: 'auto' } },
  { name: 'Proton VPN', kind: 'privacy', os: { win: 'manual', mac: 'manual', linux: 'auto' } },
  { name: 'Surfshark', kind: 'privacy', os: { win: 'manual', mac: 'manual', linux: 'manual' } },
  { name: 'Mullvad VPN', kind: 'privacy', os: { win: 'auto', mac: 'partial', linux: 'auto' } },
  { name: 'Private Internet Access', kind: 'privacy', os: { win: 'auto', mac: 'partial', linux: 'auto' } },
  { name: 'ExpressVPN', kind: 'privacy', os: { win: 'manual', mac: 'partial', linux: 'auto' } },
  { name: 'Windscribe', kind: 'privacy', os: { win: 'auto', mac: 'partial', linux: 'auto' } },
  { name: 'CyberGhost VPN', kind: 'privacy', os: { win: 'manual', mac: 'partial', linux: 'partial' } },
  { name: 'FortiClient', kind: 'enterprise', os: { win: 'auto', mac: 'yes', linux: 'yes' } },
]

// Direct group: Kongtrol brings the tunnel up itself (WireGuard, OpenVPN) or
// drives the vendor CLI. OpenVPN on macOS without admin needs a bundled signed
// openvpn (helper refuses Homebrew binaries — AGENTS.md). GlobalProtect has no
// Linux client (globalprotect/cli.go ErrLinux).
const DIRECT: Provider[] = [
  { name: 'WireGuard', kind: 'open', os: { win: 'yes', mac: 'yes', linux: 'yes' } },
  { name: 'OpenVPN', kind: 'open', os: { win: 'yes', mac: 'partial', linux: 'yes' } },
  { name: 'Tailscale', kind: 'network', os: { win: 'yes', mac: 'yes', linux: 'yes' } },
  { name: 'Cloudflare WARP', kind: 'network', os: { win: 'yes', mac: 'yes', linux: 'yes' } },
  { name: 'Cisco AnyConnect', kind: 'enterprise', os: { win: 'yes', mac: 'yes', linux: 'yes' } },
  { name: 'GlobalProtect', kind: 'enterprise', os: { win: 'yes', mac: 'yes' } },
]

const OS_ORDER: OS[] = ['win', 'mac', 'linux']
const OS_NAME: Record<OS, string> = { win: 'Windows', mac: 'macOS', linux: 'Linux' }

export default function Providers({ lang }: Props) {
  const es = lang === 'es'
  const t = es
    ? {
      eyebrow: 'TUS CONEXIONES, REUNIDAS',
      title: 'Tus VPN de siempre.',
      titleEnd: 'Un mismo panel.',
      sub: 'Conserva tus apps y tus proveedores. Kongtrol reúne sus conexiones para que no tengas que ir de una a otra.',
      appLabel: 'CON TU APP',
      directLabel: 'CON ARCHIVO O CLIENTE',
      panelLabel: 'TODO EN TU EQUIPO',
      merged: 'Tus perfiles, juntos.',
      mergedSub: 'Un lugar para verlos. Tus reglas para organizarlos.',
      capabilities: [
        { title: 'Ves qué está conectado', desc: 'El estado de cada perfil, en el mismo panel.' },
        { title: 'No pierdes de vista una caída', desc: 'Reconexión cuando es posible; aviso cuando te toca actuar.' },
        { title: 'Decides por dónde salir', desc: 'Cada destino, por el perfil que tú eliges.' },
      ],
      unsupported: 'No compatible',
      tableCaption: 'Compatibilidad de cada cliente o protocolo por sistema',
      details: 'Ver compatibilidad por sistema',
      detailsHint: 'Qué hace Kongtrol en cada sistema',
      scrollHint: 'Desliza la tabla para ver todos los sistemas.',
      guide: 'Consulta los requisitos en la Guía',
      attachTitle: 'Tu app sigue siendo tu app.',
      attachDesc: 'Conecta como siempre. Kongtrol detecta la VPN y la vigila; también la conecta si el proveedor lo permite.',
      directTitle: 'Tu configuración, sin rodeos.',
      directDesc: 'Kongtrol conecta por ti con tu archivo VPN o mediante el cliente oficial.',
      state: { yes: '', auto: 'auto', manual: 'manual', partial: 'parcial' },
      stateLong: {
        yes: 'compatible',
        auto: 'Kongtrol la conecta por ti',
        manual: 'la conectas tú en su app y Kongtrol la vigila',
        partial: 'con límites',
      },
      legendLabel: 'Qué significa cada etiqueta',
      attachKey: [
        { s: 'auto', text: 'Kongtrol la conecta por ti.' },
        { s: 'manual', text: 'La conectas tú en su app, como siempre; Kongtrol la detecta y la vigila.' },
      ] as LegendItem[],
      directKey: [
        { s: 'partial', text: 'OpenVPN en macOS necesita, por ahora, ejecutarse como administrador.' },
      ] as LegendItem[],
      kinds: { privacy: 'Privacidad', enterprise: 'Empresa', open: 'Estándar abierto', network: 'Red privada' },
      note: 'Proyecto independiente. Las marcas pertenecen a sus titulares.',
    }
    : {
      eyebrow: 'YOUR CONNECTIONS, TOGETHER',
      title: 'Your familiar VPNs.',
      titleEnd: 'One shared panel.',
      sub: 'Keep your apps and providers. Kongtrol brings their connections together, so you don’t have to jump between them.',
      appLabel: 'WITH YOUR APP',
      directLabel: 'WITH A FILE OR CLIENT',
      panelLabel: 'ALL ON YOUR COMPUTER',
      merged: 'Your profiles, together.',
      mergedSub: 'One place to see them. Your rules to organize them.',
      capabilities: [
        { title: 'See what is connected', desc: 'Every profile’s status, in the same dashboard.' },
        { title: 'Keep track of a dropped connection', desc: 'Reconnection when possible; a notice when you need to act.' },
        { title: 'Choose where traffic goes', desc: 'Each destination, through the profile you choose.' },
      ],
      unsupported: 'Not supported',
      tableCaption: 'Compatibility of each client or protocol by operating system',
      details: 'Check compatibility by operating system',
      detailsHint: 'What Kongtrol does on each system',
      scrollHint: 'Scroll the table to see every system.',
      guide: 'See requirements in the guide',
      attachTitle: 'Your app stays your app.',
      attachDesc: 'Connect as usual. Kongtrol detects and watches the VPN; it also connects it where the provider allows.',
      directTitle: 'Your config, a direct connection.',
      directDesc: 'Kongtrol connects for you with your VPN file or through the official client.',
      state: { yes: '', auto: 'auto', manual: 'manual', partial: 'partial' },
      stateLong: {
        yes: 'supported',
        auto: 'Kongtrol connects it for you',
        manual: 'you connect it in its app and Kongtrol watches it',
        partial: 'with limits',
      },
      legendLabel: 'What each tag means',
      attachKey: [
        { s: 'auto', text: 'Kongtrol connects it for you.' },
        { s: 'manual', text: 'You connect it in its app, as usual; Kongtrol detects it and watches it.' },
      ] as LegendItem[],
      directKey: [
        { s: 'partial', text: 'OpenVPN on macOS needs, for now, to run as administrator.' },
      ] as LegendItem[],
      kinds: { privacy: 'Privacy', enterprise: 'Enterprise', open: 'Open standard', network: 'Private network' },
      note: 'Independent project. Trademarks belong to their owners.',
    }

  const legend = (items: LegendItem[]) => (
    <dl className="providers-legend" aria-label={t.legendLabel}>
      {items.map(k => (
        <div key={k.s} className="providers-legend-item">
          <dt><span className={`os is-${k.s}`}><span className="os-state">{t.state[k.s]}</span></span></dt>
          <dd>{k.text}</dd>
        </div>
      ))}
    </dl>
  )

  return (
    <section id="vpns" className="section providers-section tone-ink">
      <div className="container">
        {/* feature:providers */}
        <div className="providers-intro">
          <div>
            <p className="section-label">{t.eyebrow}</p>
            <h2 className="section-title">{t.title}<br /><span>{t.titleEnd}</span></h2>
          </div>
          <p className="providers-intro-copy">{t.sub}</p>
        </div>

        <div className="providers-diagram">
          <div className="providers-inputs">
            {[
              { id: 'attach', label: t.appLabel, title: t.attachTitle, desc: t.attachDesc, providers: ATTACH,
                icon: 'M4 5h16v12H4z M8 21h8 M12 17v4' },
              { id: 'direct', label: t.directLabel, title: t.directTitle, desc: t.directDesc, providers: DIRECT,
                icon: 'M7 3h7l4 4v14H7z M14 3v5h4 M10 12h5 M10 16h5' },
            ].map((group, i) => (
              <div key={group.id} className={`providers-path is-${group.id}`}>
                <p className="providers-path-label">
                  <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true"><path d={group.icon} /></svg>
                  {group.label}<span aria-hidden="true">0{i + 1}</span>
                </p>
                <h3>{group.title}</h3>
                <p className="providers-path-desc">{group.desc}</p>
                <ul className="providers-roster">
                  {group.providers.map(p => <li key={p.name}>{p.name}</li>)}
                </ul>
              </div>
            ))}
          </div>
          <div className="providers-hub">
            <div className="providers-hub-brand">
              <img src={`${import.meta.env.BASE_URL}logo-kong-on-dark.png`} alt="" width="68" height="68" loading="lazy" decoding="async" />
              <div><span className="providers-hub-name">Kongtrol</span><p>{t.panelLabel}</p></div>
            </div>
            <h3>{t.merged}</h3>
            <p className="providers-hub-sub">{t.mergedSub}</p>
            <ul className="providers-capabilities">
              {t.capabilities.map((item, i) => (
                <li key={item.title}>
                  <svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true">
                    <path d={[
                      'M4 18V6h16v12z M8 10v4 M12 8v6 M16 11v3 M9 21h6',
                      'M20 7v5h-5 M4 17v-5h5 M6 7a7 7 0 0 1 11-1l3 6 M4 12l3 6a7 7 0 0 0 11-1',
                      'M5 4v16 M5 8h8a5 5 0 0 0 5-5 M5 16h8a5 5 0 0 1 5 5 M15 5l3-2 2 3 M15 19l3 2 2-3',
                    ][i]} />
                  </svg>
                  <div><h4>{item.title}</h4><p>{item.desc}</p></div>
                </li>
              ))}
            </ul>
          </div>
        </div>

        <div className="providers-foot">
          <details className="providers-more">
            <summary>
              <span className="providers-summary-icon" aria-hidden="true">⌘</span>
              <span className="providers-summary-text"><strong>{t.details}</strong><small>{t.detailsHint}</small></span>
              <span className="providers-summary-toggle" aria-hidden="true">+</span>
            </summary>
            <div className="providers-compatibility">
              {legend([...t.attachKey, { s: 'partial', text: t.stateLong.partial }])}
              <p className="providers-scroll-hint">{t.scrollHint}</p>
              <div className="providers-table-scroll" tabIndex={0} role="region" aria-label={t.tableCaption}>
                <table className="providers-table">
                  <caption className="sr-only">{t.tableCaption}</caption>
                  <thead><tr><th scope="col">VPN</th>{OS_ORDER.map(os => <th key={os} scope="col">{OS_NAME[os]}</th>)}</tr></thead>
                  <tbody>{[...ATTACH, ...DIRECT].map(p => (
                    <tr key={p.name}>
                      <th scope="row">{p.name}<small>{t.kinds[p.kind]}</small></th>
                      {OS_ORDER.map(os => {
                        const state = p.os[os]
                        return <td key={os}>{state
                          ? <span className={`os is-${state}`} title={t.stateLong[state]}>{t.state[state] || t.stateLong.yes}</span>
                          : <span aria-label={t.unsupported}>—</span>}</td>
                      })}
                    </tr>
                  ))}</tbody>
                </table>
              </div>
              <p className="providers-limit">{t.directKey[0].text}</p>
              <a href={`${pathFor('guia', lang)}#prereqs`}>{t.guide}</a>
            </div>
          </details>
          <p className="providers-note">{t.note} <a href={`${pathFor('guia', lang)}#prereqs`}>{t.guide}</a></p>
        </div>
      </div>
    </section>
  )
}
