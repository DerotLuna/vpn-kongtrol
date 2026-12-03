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
      sub: 'No cambias de proveedor. Con tu app, tu archivo o tu cliente oficial: cada perfil tiene su lugar en Kongtrol.',
      appLabel: 'CON TU APP',
      directLabel: 'CON ARCHIVO O CLIENTE',
      merged: 'Distintas conexiones. Un mismo control.',
      mergedSub: 'Estado, reconexión y reglas de salida para tus perfiles.',
      next: 'Ahora, elige por dónde sale cada conexión',
      unsupported: 'No compatible',
      tableCaption: 'Compatibilidad de cada cliente o protocolo por sistema',
      details: 'Ver compatibilidad por sistema',
      guide: 'Consulta los requisitos en la Guía',
      attachTitle: 'Abres tu app y Kongtrol se adjunta',
      attachDesc: 'Conectas en la app oficial, como siempre. Kongtrol detecta el túnel y lo vigila. Donde el proveedor lo permite, también la conecta por ti.',
      directTitle: 'Kongtrol conecta directo',
      directDesc: 'Kongtrol levanta el túnel por ti, con tu archivo de configuración o el cliente oficial.',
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
      sub: 'Keep your provider. Your app, config file or official client: every profile has a place in Kongtrol.',
      appLabel: 'WITH YOUR APP',
      directLabel: 'WITH A FILE OR CLIENT',
      merged: 'Different connections. The same control.',
      mergedSub: 'Status, reconnection and exit rules for your profiles.',
      next: 'Next, choose where each connection goes',
      unsupported: 'Not supported',
      tableCaption: 'Compatibility of each client or protocol by operating system',
      details: 'Check compatibility by operating system',
      guide: 'See requirements in the guide',
      attachTitle: 'Open your app and Kongtrol attaches',
      attachDesc: 'Connect in the official app, as usual. Kongtrol detects the tunnel and watches it. Where the provider allows it, it also connects it for you.',
      directTitle: 'Kongtrol connects directly',
      directDesc: 'Kongtrol brings the tunnel up for you, from your config file or the official client.',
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
    <section id="vpns" className="section providers-section">
      <div className="container">
        {/* feature:providers */}
        <div className="providers-intro">
          <div>
            <p className="section-label">{t.eyebrow}</p>
            <h2 className="section-title">{t.title}<br /><span>{t.titleEnd}</span></h2>
          </div>
          <p className="providers-intro-copy">{t.sub}</p>
        </div>

        <div className="providers-paths">
          {[
            { id: 'attach', label: t.appLabel, title: t.attachTitle, desc: t.attachDesc, providers: ATTACH },
            { id: 'direct', label: t.directLabel, title: t.directTitle, desc: t.directDesc, providers: DIRECT },
          ].map((group, i) => (
            <div key={group.id} className={`providers-path is-${group.id}`}>
              <p className="providers-path-label"><span aria-hidden="true">0{i + 1}</span>{group.label}</p>
              <h3>{group.title}</h3>
              <p className="providers-path-desc">{group.desc}</p>
              <ul className="providers-roster">
                {group.providers.map(p => <li key={p.name}>{p.name}</li>)}
              </ul>
            </div>
          ))}
        </div>

        <div className="providers-join" aria-hidden="true">
          <svg viewBox="0 0 1000 80" preserveAspectRatio="none">
            <path d="M250 0V16Q250 32 270 32H480Q500 32 500 52V80M750 0V16Q750 32 730 32H520Q500 32 500 52" />
          </svg>
        </div>
        <div className="providers-shared">
          <p className="providers-shared-title">{t.merged}</p>
          <p>{t.mergedSub}</p>
        </div>

        <details className="providers-more">
          <summary>{t.details}</summary>
          <div className="providers-compatibility">
            {legend([...t.attachKey, { s: 'partial', text: t.stateLong.partial }])}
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
        <a className="providers-next" href="#guardian">{t.next}<span aria-hidden="true">↓</span></a>
      </div>
    </section>
  )
}
