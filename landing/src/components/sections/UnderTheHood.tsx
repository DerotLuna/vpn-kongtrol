import { Lang } from '../../i18n'
import { pathFor } from '../../site'

interface Props {
  lang: Lang
  details?: boolean
}

export default function UnderTheHood({ lang, details = false }: Props) {
  const es = lang === 'es'
  const t = es
    ? {
      label: '$ kongtrol --verbose',
      title: 'Detalles técnicos',
      sub: 'Para quien quiere saber exactamente cómo funciona.',
      rows: [
        { k: 'Ruteo determinista', v: 'Longest-prefix match para IP y globs para dominios, con prioridad para resolver conflictos. El mismo destino siempre resuelve al mismo perfil.' },
        { k: 'Watchdog', v: 'Sondea cada túnel cada 5 s y lo reconecta hasta 3 veces (2 s, 30 s, 2 min); si no vuelve, avisa una vez y prueba otra vez cuando cambia tu red. Una desconexión intencional no dispara la reconexión.' },
        { k: 'Kill switch', v: 'Firewall del sistema: reglas de Windows Firewall (netsh), iptables en Linux, pf en macOS. Si un túnel protegido cae sin que lo apagues, bloquea sus rutas y destinos; todo el tráfico solo en perfiles de túnel completo (allow_lan deja pasar la red local).' },
        { k: 'DNS guard', v: 'Con conteo de referencias entre túneles simultáneos: une los DNS de los perfiles activos y restaura el original cuando cae el último.' },
        { k: 'Audit log', v: 'Append-only, con HMAC-SHA256 por entrada. La llave de firma vive en el llavero del sistema, no en disco.' },
        { k: 'Credenciales', v: 'Windows Credential Manager, macOS Keychain o libsecret. Se leen justo antes de conectar y esa copia se pone en cero al terminar de conectar. Nunca se guardan en archivos.' },
        { k: 'Ayudante con privilegios', v: 'kongtrol service install, una sola vez. Después ni la app ni la CLI necesitan una terminal de administrador.' },
        { k: 'Observabilidad', v: 'Métricas en vivo por WebSocket cada 5 s y al instante cuando algo cambia, API REST local y el panel web embebido en el binario. Sin servidor externo.' },
        { k: 'CLI con paridad total', v: 'Todo lo que hace el panel lo hace la CLI: perfiles, grupos, reglas y seguridad. Lista para scripts y automatización.' },
      ],
    }
    : {
      label: '$ kongtrol --verbose',
      title: 'Technical details',
      sub: 'For anyone who wants to know exactly how it works.',
      rows: [
        { k: 'Deterministic routing', v: 'Longest-prefix match for IPs and globs for domains, with priority to settle conflicts. The same destination always resolves to the same profile.' },
        { k: 'Watchdog', v: 'Polls every tunnel every 5 s and reconnects it up to 3 times (2 s, 30 s, 2 min); if it does not come back, it tells you once and tries again when your network changes. An intentional disconnect never triggers a reconnect.' },
        { k: 'Kill switch', v: 'The OS firewall: Windows Firewall rules (netsh), iptables on Linux, pf on macOS. If a protected tunnel drops without you turning it off, it blocks its routes and destinations; all traffic only for full-tunnel profiles (allow_lan lets the local network through).' },
        { k: 'DNS guard', v: 'Reference-counted across simultaneous tunnels: merges the DNS servers of every active profile and restores the original when the last one drops.' },
        { k: 'Audit log', v: 'Append-only, with HMAC-SHA256 per entry. The signing key lives in the system keychain, not on disk.' },
        { k: 'Credentials', v: 'Windows Credential Manager, macOS Keychain or libsecret. Read right before connecting; that copy is zeroed once connecting finishes. Never stored in files.' },
        { k: 'Privileged helper', v: 'kongtrol service install, once. After that neither the app nor the CLI needs an administrator terminal.' },
        { k: 'Observability', v: 'Live metrics over WebSocket every 5 s and instantly on change, a local REST API, and the web panel embedded in the binary. No external server.' },
        { k: 'Full CLI parity', v: 'Everything the panel does, the CLI does: profiles, groups, rules and security. Ready for scripts and automation.' },
      ],
    }

  if (details) return (
    <section id="technical-details" className="guide-technical">
      <h3 className="g-h3">{t.title}</h3>
      <p>{t.sub}</p>
      <dl className="guide-technical-list">
        {t.rows.map(r => <div key={r.k}><dt>{r.k}</dt><dd>{r.v}</dd></div>)}
      </dl>
      <a className="guide-return" href={`${pathFor('home', lang)}#hood`}>
        ← {es ? 'Volver a la portada' : 'Back to the home page'}
      </a>
    </section>
  )

  const preview = es ? {
    title: '¿Quieres saber cómo funciona por dentro?',
    sub: 'La guía explica los detalles técnicos, desde las reglas hasta las protecciones.',
    link: 'Ver detalles en la guía',
  } : {
    title: 'Want to know how it works inside?',
    sub: 'The guide explains the technical details, from rules to protections.',
    link: 'See details in the guide',
  }
  return (
    <section id="hood" className="section hood-section tone-ink edge edge-t edge-t-dune-flip">
      <div className="container">
        <div className="section-label cmd-label">{t.label}</div>
        <h2 className="section-title">{preview.title}</h2>
        <p className="section-sub">{preview.sub}</p>
        <a className="hood-guide-link" href={`${pathFor('guia', lang)}#technical-details`}>{preview.link}<span aria-hidden="true">↗</span></a>
      </div>
    </section>
  )
}
