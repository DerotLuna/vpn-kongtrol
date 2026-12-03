---
name: Kongtrol
description: "Sesión en la Torre" — the site is a guest terminal session inside Kongtrol's control tower.
colors:
  bg: "#0b2538"
  surface: "#103044"
  surface-2: "#153b4f"
  surface-3: "#1b4558"
  border: "#285469"
  border-2: "#6d94a4"
  signal: "#42d6ac"
  signal-hi: "#79e4c3"
  on-signal: "#0b2538"
  steel: "#9dc9da"
  live: "#42d6ac"
  caution: "#f5c477"
  danger: "#ff9387"
  text: "#f4f7f5"
  text-muted: "#b6cbd1"
  text-dim: "#b2cbd3"
  bg-light: "#f4f7f5"
  surface-light: "#ffffff"
  surface-2-light: "#edf3f1"
  surface-3-light: "#e2ece8"
  border-light: "#c7d8d4"
  border-2-light: "#64877e"
  signal-light: "#006b57"
  signal-fill-light: "#006b57"
  signal-hi-light: "#005747"
  on-signal-light: "#f4f7f5"
  jade: "#009f82"
  steel-light: "#285b72"
  live-light: "#006b57"
  caution-light: "#805100"
  danger-light: "#a4312a"
  text-light: "#0b2538"
  text-muted-light: "#35535f"
  text-dim-light: "#3c5b66"
typography:
  display:
    fontFamily: "Space Grotesk, system-ui, sans-serif"
    fontSize: "clamp(2rem, 1.5rem + 2.4vw, 3rem)"
    fontWeight: 600
    lineHeight: 1.08
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Space Grotesk, system-ui, sans-serif"
    fontSize: "clamp(1.5rem, 1.3rem + 1vw, 2.1rem)"
    fontWeight: 600
    lineHeight: 1.08
    letterSpacing: "-0.01em"
  title:
    fontFamily: "Space Grotesk, system-ui, sans-serif"
    fontSize: "clamp(1.15rem, 1.08rem + 0.35vw, 1.35rem)"
    fontWeight: 600
    lineHeight: 1.08
    letterSpacing: "-0.01em"
  body:
    fontFamily: "Inter, system-ui, sans-serif"
    fontSize: "clamp(1rem, 0.96rem + 0.2vw, 1.08rem)"
    fontWeight: 400
    lineHeight: 1.65
  label:
    fontFamily: "IBM Plex Mono, ui-monospace, monospace"
    fontSize: "0.76rem"
    fontWeight: 500
    letterSpacing: "0.04em"
  button:
    fontFamily: "IBM Plex Mono, ui-monospace, monospace"
    fontSize: "0.82rem"
    fontWeight: 600
    letterSpacing: "0.04em"
  label-min:
    fontFamily: "IBM Plex Mono, ui-monospace, monospace"
    fontSize: "0.6875rem"
    fontWeight: 400
rounded:
  tmux: "3px"
  sm: "6px"
  tile: "11px"
  lg: "12px"
  pill: "999px"
spacing:
  "1": "4px"
  "2": "8px"
  "3": "12px"
  "4": "16px"
  "5": "24px"
  "6": "32px"
  "7": "48px"
  "8": "64px"
  tap: "44px"
components:
  button-primary:
    backgroundColor: "{colors.signal}"
    textColor: "{colors.on-signal}"
    typography: "{typography.button}"
    rounded: "{rounded.sm}"
    padding: "12px 22px"
    height: "44px"
  button-primary-hover:
    backgroundColor: "{colors.signal-hi}"
  button-secondary:
    backgroundColor: "transparent"
    textColor: "{colors.text}"
    rounded: "{rounded.sm}"
    padding: "12px 20px"
    height: "44px"
  terminal-window:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.lg}"
  terminal-titlebar:
    backgroundColor: "{colors.surface-2}"
    padding: "12px 16px"
  tmux-bar:
    backgroundColor: "{colors.surface-2} at 92%"
    typography: "{typography.label-min}"
    height: "32px + safe area"
  tmux-window-active:
    backgroundColor: "{colors.signal-fill}"
    textColor: "{colors.on-signal}"
    rounded: "{rounded.tmux}"
    size: "24px minimum"
  os-chip:
    textColor: "{colors.text-muted}"
    typography: "{typography.label-min}"
    rounded: "{rounded.pill}"
---

<img src="assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Design System: Kongtrol

Versión 2.3.0 · 2026-12-02

<!-- feature:brand_identity -->
## Primary identity

Owner-approved on 2026-12-02: **petroleum + jade**, recorded in
[ADR-0134](docs/adr/0134-petroleum-jade-brand-direction.md). The panel examples and
small-size primary-face variants are approved; the washed-out large dark logo and
flat jade silhouette are rejected. Every icon derives from the same primary Kong.
Implementation: [ADR-0135](docs/adr/0135-petroleum-jade-brand-implementation.md),
with artwork/format corrections in [ADR-0138](docs/adr/0138-raster-fidelity-and-banner-social-cards.md).
`assets/brand/palette.css` is the shared color source. The current full-color logo
preserves the supplied PNG; both automatic tracing and the later manual vector
proposal were rejected. Do not claim a true vector master or recovered resolution.

## Overview

**Creative North Star: "Sesión en la Torre"**

**Style: "Terminal de instrumentos" (ADR-0070, palette refined by ADR-0135).** A terminal session and instrument-panel diagrams, now in petroleum, jade and mineral. The primary Kong and its network arc identify the product; expressive guardian and network artwork give that identity life. The dashboard and tray share the palette but remain calm, approachable product UI. No thick borders, hard offset shadows or Matrix clichés outside the existing CRT easter egg.

The site is a guest session inside Kongtrol's control tower (window title `kongtrol — terminal`). The terminal demo uses a "Last login" line, an ASCII banner, `#` comments, commands with `$` and tunnel rows with `✔`. Plain-language sentences (Inter) and clear global links keep visitors from decoding navigation as commands. The bottom petroleum bar retains the instrument-panel character with "armed" and a discreet motion control.

The landing has **one designed theme**: mineral sections alternate with petroleum; the guardian is on a light background and the download lead sits over the dark illustration before light alternatives and help. Terminals remain petroleum. Illustrations are progressive enhancements, not prerequisites for reading or downloading. Components stay precise and quiet; expressive motion belongs to illustrations and demos.

**Key Characteristics:**
- Terminal session as the demo frame; plain-language global navigation in the bottom petroleum bar.
- Petroleum + jade across the landing, dashboard, tray and installers; state meaning also comes from words and icons.
- Three type voices: Space Grotesk headings, Inter prose, IBM Plex Mono for everything machine-like.
- Precise components, expressive demos.
- Landing: one theme, sections in bands (Mineral, Petroleum, one Jade band), no theme switch; the hidden CRT mode remains. The dashboard keeps complete light and dark themes.

## Colors

One shared palette, with accessible derivatives rather than the same hex on every background.
The YAML above summarizes it; `assets/brand/palette.css` defines the actual roles and alpha washes.

| Role | Petroleum surfaces | Mineral surfaces |
|---|---|---|
| Action, link, focus | Luminous jade `#42D6AC` | Deep jade `#006B57` |
| Action hover | `#79E4C3` | `#005747` |
| Text on filled action | Petroleum | Mineral |
| Connecting / secondary | `#9DC9DA` | `#285B72` |
| Connected / passed | Luminous jade | Deep jade |
| Caution | `#F5C477` | `#805100` |
| Error / blocked | `#FF9387` | `#A4312A` |

Brand jade `#009F82` is decorative: 3.34:1 on white is not enough for normal text.
Luminous jade on petroleum is 8.57:1; deep jade on mineral is 6.01:1.
The download band uses petroleum text and controls on luminous jade. Every state has
a word or icon: a jade primary action is not evidence that a VPN is connected.
`pnpm run check:palette` checks normal text, filled actions, focus, interactive outlines
and text on composited soft states. Decorative separators need not look like controls.

**Contour edges:** retained static band boundaries, with occasional straight rests.
**One primary:** one filled action per row or step; disconnect and cancel remain neutral.

## Typography

**Display Font:** Space Grotesk (with system-ui)
**Body Font:** Inter (with system-ui)
**Label/Mono Font:** IBM Plex Mono (with ui-monospace)

**Character:** Space Grotesk gives headings an engineered, slightly quirky geometry; Inter carries the plain-language sentences; IBM Plex Mono is the voice of the machine — commands, flags, labels, the tmux bar, filenames.

### Hierarchy
- **Display** (600, fluid 2–3rem, 1.08, -0.02em): section titles; balanced, ≤ 30ch.
- **Headline** (600, fluid 1.5–2.1rem, 1.08): guide section titles and sub-sections.
- **Title** (600, fluid 1.15–1.35rem, 1.08): card and group headings.
- **Body** (400, fluid 1–1.08rem, 1.65): prose, max 65ch (`--measure`).
- **Label** (500, 0.76rem, 0.04em): nav flags, chips, table heads.
- **Button** (600, 0.82rem, 0.04em, uppercase on primary): button text.
- **Label-min** (400, 0.6875rem): the 11px floor; tmux bar and fine print. Nothing renders smaller.

### Named Rules
**The Machine Speaks Mono Rule.** Anything a computer would print or accept — commands, flags, paths, IPs, filenames, states — is set in IBM Plex Mono. Sentences meant for people are Inter.

**The 11px Floor Rule.** No rendered text below 11px, on any screen size (ADR-0028).

## Layout

Single column, max width 1160px, fluid gutter `clamp(16px, 3vw, 24px)` and a 4px spacing scale. Mineral and petroleum bands retain static contour edges (ADR-0070), with straight boundaries as rests. The terminal keeps a fixed-height scrollback; illustrations and downloads take their natural height. A 74px header and the original 32px terminal status bar frame scrolling, with offsets for section anchors and the device safe area. Grids collapse progressively; the routing patch panel stacks under 768px. Targets are 44px (24px minimum for dense inline controls).

## Elevation & Depth

Depth is tonal, not shadowed: `bg` → `surface` → `surface-2` → `surface-3` and 1px hairlines separate layers. Shadows appear in exactly two places — the terminal window, which floats above the page, and the primary button's accent glow on hover. The ambient contour field and two soft radial washes (accent top-right, steel bottom-left) give the page atmosphere without lifting any element.

### Shadow Vocabulary
- **Terminal float:** the hero terminal only; a faint jade edge and soft petroleum shadow.
- **Signal glow** (`box-shadow: 0 10px 28px -6px var(--signal-glow)`): primary button hover only.

### Named Rules
**The Flat-By-Default Rule.** Surfaces are flat at rest. Only the terminal window floats; everything else gains depth through tone or responds to interaction.

## Shapes

Mostly squared and technical: 6px controls, 12px panels, 8px navigation links and pill-shaped chips. Borders are 1px; focus is a 2px `--signal` outline offset 3px (luminous jade on petroleum, deep jade on mineral, petroleum on the jade band). Circles belong to the network arc, contours and instrument indicators.

## Components

### Buttons
- **Shape:** gently squared (6px).
- **Primary:** `--signal-fill` with `--on-signal` text, IBM Plex Mono 600 uppercase, 12px × 22px and 44px tall. The jade band inverts to petroleum fill and jade text.
- **Hover / Focus:** `--signal-hi`, 1px lift, soft glow; press scales to 0.98; 2px `--signal` focus outline.
- **Secondary:** transparent with a `border-2` hairline and text color; on hover the border, text and a 12% accent wash turn to the accent (`--signal`). One primary per section.

### Panel controls (dashboard `web/ui`, ADR-0067, ADR-0068)
- **Behaviour from React Aria Components** (Adobe, Apache-2.0): Select, MultiSelect (search + ListBox + chips), DateRangePicker (RangeCalendar), Tooltip; the look below is ours.
- **Button ladder:** filled jade = one primary per row or step (Conectar, Guardar, Aplicar); tonal = secondary emphasis; outlined = neutral (Desconectar, Cancelar, Probar); text = lowest. Disconnect and cancel are never filled primary actions. Small buttons and icon actions are 36px (44px in phone cards).
- **Row actions (VPN and group rows):** icon-only 36px squares, all the same size, each with a tooltip and an accessible name that carries the row ("Conectar trabajo"); the same icons as "Conectar todas" (plug) / "Desconectar todas" (power), Reconectar = refresh, add rule = plus. Only the state's own action carries weight: Conectar filled jade when it is down, Desconectar with an ink outline on `surface-2` when it is up (never jade; danger red on hover, since it ends the connection); the rest are outlined. Fixed slots, so the main square never moves: [Cancelar while connecting | Reconectar while connected | empty] [main] [＋] (ADR-0078). Tabs slide one selection mark to the chosen tab; status pills blend colours without a leading dot. A group partly up shows both, "Conectar las que faltan" (filled) and "Desconectar todas" (outlined), and its count says how many are up. An action in progress shows a spinner inside the same square until the live state ends it; the other squares stay in place, inert. A row never wraps its actions (44px squares in phone cards).
- **Tooltip:** Petroleum-on-light inverse bubble (`text` on `bg`), 12px, ≤ 280px, 6px from the trigger; flips and shifts to stay 8px inside the viewport; shows after 350ms on hover, at once on keyboard focus.
- **Floating layers** (listbox, multi-select, calendar): `surface` with a `border-2` hairline, 6px corners and the one floating shadow the panel allows besides dialog and toast (`0 12px 32px rgba(0,0,0,.28)`); they open and close at once (no animation); 40px rows; the focused row gets the hover background, the chosen one a check plus a subtle jade wash (`state-select`); never a side bar.
- **Select / MultiSelect / DateRangePicker:** the input's box (`bg`, `border-2`, 44px) with a chevron or calendar glyph; open = accent border (`--signal`). The multi-select lists what is chosen as chips under the field (× on each, "Quitar todos"); nothing chosen reads "Todos los …". The date range is one control with presets (Hoy, Últimos 7 días, Últimos 30 días, Personalizado) and a month grid (Monday first in Spanish); range ends use signal-fill with on-signal text, days between `signal-soft`, painted live up to the pointer before the second click.
- **Check boxes, radios and switches:** 18px kit controls; on = jade fill, `--signal-edge` outline and `--on-signal` mark; 2px `--signal` focus ring.
- **Tables:** become one card per row by the width of their own container (DataList 680px; Inicio 980px; Actividad 900px). Chips in a detail panel read left to right and are sized to their text.
- **Inicio layout:** "Tus VPN" full width, then two independent columns (Protección + Avisos, Grupos + Tu salida a internet) so a short card never leaves a hole; one column when the page is under 760px. DOM order = reading order.
- **Header and side menu:** the header holds the brand, status, Buscar, "＋ Agregar" (the only weighted action) and Guía; language and theme live in Ajustes. The brand is the landing's (`.nav-logo`): 48 px primary mark, letter-spaced "K O N G T R O L" and a steel BETA tag; phones under 600px show mark + BETA only. It never looks like a link: on Inicio it scrolls to the top (instantly under reduced motion), elsewhere it goes to Inicio. Search opens with Ctrl/Cmd+K (ADR-0119). The header is sticky and shows its bottom hairline only once the page has scrolled. The version sits at the foot of the side menu and in the phone "Más" sheet. The side menu collapses to a 64px icon rail, remembered on this device and collapsed by default under 1100px.
- **Links:** only links inside text are underlined (and stay so on hover). Navigation, the brand and menu items answer hover with a background (`state-hover`), never an underline.
- **Dialogs and sheets** (kit `Dialog`): the title and close button stay fixed at the top, only the content scrolls (thin scrollbar in `border-2` on transparent, inside the content, never under the rounded corner or the close button), and the actions stay visible at the bottom (a step's own footer sticks there). While a dialog is open the page behind does not scroll (`html:has(dialog[open])`; the scrollbar gutter stays reserved so nothing shifts). Modals that list choices use the width: the Add sheet is 520px, its import step 680px and its VPN type picker 880px (`min(…, 100vw - 32px)`), with tiles in one, two or three columns by the picker's own width (container query). Phones keep the bottom sheet.
- **Empty states:** a whole list that is empty on purpose (Actividad › Avisos) is centred: icon in a round `surface-2` tile, the title and one line of what will show up.
- **Long live lists** (Tráfico › Recientes, Actividad › Registro de auditoría): 10 rows, then "Ver 20 más" (the audit log asks the daemon for the next older page when the loaded rows run out); live entries wait behind "N nuevas · Mostrar" instead of pushing the rows being read.

### Chips
- **OS chips:** pill, mono 11px, hairline border; support levels have words, not color alone.
- **Status indicators:** dashboard pills use state words and color without a dot (ADR-0119); the CLI live view and tray retain their existing indicators. Color is never the only signal.

### Cards / Containers
- **Corner Style:** 6px.
- **Background:** `surface`, hover `surface-2` only when the card is interactive.
- **Shadow Strategy:** none (Flat-By-Default).
- **Border:** 1px `border`; provider groups tint it at 45% with their group color on hover.
- **Internal Padding:** 14–24px.

### Navigation
<!-- feature:landing_navigation -->
- **Header:** full primary symbol beside Kongtrol and a quiet beta tag, a single filled contextual download, secondary GitHub with a build-time star count when available, and an unboxed destination-language link ("English"/"Español", EN/ES on phones). Always Petroleum, with real 44px targets. Keep the name and beta on phones; never rotate the mark on hover (ADR-0147). The language switch keeps the current section (`#fragment`); page changes cross-fade where supported, never under reduced motion. The download CTA hides while the hero CTA or download section is visible. The header hides on downward scroll, returns on upward scroll or near the top, and always reveals focused controls. No hover-only discovery.
- **Bottom navigation:** preserve the original slim tmux aesthetic: `[kongtrol]`, numbered mono links, a solid jade active window with a trailing `*`, "armed", its discreet motion button and the clock. Only the destinations change to Home, Guide, Privacy, Security and Terms, localized, with `aria-current="page"`. Keep one 32px strip, not a row of rounded tabs or a two-row mobile redesign. On phones the links scroll horizontally while "armed" and pause remain available; the session label and clock step aside.
- **Local navigation:** Inicio has no section menu. Guide, Terms, Privacy and Security keep their existing left sidebar and narrow-screen selector. Polish only the sidebar's spacing, title separator and active number/rail; no new card or replacement navigation layout (ADR-0145).
- **Footer:** primary mark, tagline and download, followed by the original Kongtrol and Legal navigation columns, version, facts and credits. The motion control stays available. It uses at least a full screen but grows for content; the faint wordmark sits at its bottom without clipping other content. The bottom strip fades away when the footer enters view, but stays visible while focused; it returns when the footer leaves view. Without JavaScript the strip remains (ADR-0149).
- **Back to top:** a round 48px Petroleum icon button (up arrow), fixed bottom-right above the tmux bar on every page, shown after about one screen of scrolling; accessible name and tooltip "Volver al inicio" / "Back to top", 2px focus ring; it scrolls to the top (instantly under reduced motion) and focuses `<main>`.
- **Download section:** technical details and the download lead share exact petroleum. The natural-proportion network banner fades in at its top and out at its bottom, without a contrasting section seam (ADR-0147); alternatives and help use a light surface (ADR-0143). "¿Qué descargo?", system alternatives and the install script remain available. The featured file is the app on every system (ADR-0077): Windows installer, universal macOS app, and Linux install command with packages.

### Logo (name and sizes)
- **Name:** the product is just **Kongtrol** (ADR-0047). "VPN" lives only in the tagline ("Todas tus VPN bajo Kongtrol" / "All your VPNs under Kongtrol", a play on "control", ADR-0048), never in the name or the lockup.
- **One face at every size:** `source/logo-head.png` is the supplied 307 × 260 source. `logo-kong.png` pads it to a transparent square and recolors it without tracing; `logo-kong-on-dark.png` adds only a restrained perimeter. Never invert the whole face or substitute another illustration's face.
- **Compact identity:** the favicon and `tray-<px>.png` are transparent color derivatives of the same primary PNG (ADR-0140), not thresholded silhouettes. No theme tint or macOS template conversion. The status badge has a transparent gap, radius 12% (minimum 2px), and never erases the light face; state words remain.
- **Sizes:** the landing header uses 56px desktop, 48px tablet and 42px phone marks beside the name and beta; the dashboard uses 48px and the flyout 28px. The landing footer uses a larger responsive mark. Only the landing favicon uses the owner's approved crop of the original face, without redrawing or a plate, at 16/32/64px (ADR-0147); browser chrome controls its displayed size. Native/tray/dashboard marks stay complete. Always set image width and height. Larger platform PNGs are resamples, not additional source detail.
- **App icon:** the only backed logo, full-color Kong on petroleum. Platform plate margins remain: macOS 824/1024, Windows/Linux 44/48, full-bleed touch icon. ICO frames ≤24px use the plateless primary color logo; larger frames use the plate.
- **Installer wizard:** use the guardian illustration, not the primary head, in both the large petroleum side panels (with the wordmark) and transparent small header images. Preserve its aspect ratio at every DPI; application/tray icons still use the primary head.
- **Formats:** PNG for the full-color web mark and favicon; real SVG geometry for the wordmark and social lettering; generated ICO/PNG for operating systems and installers; JPEG for Open Graph compatibility. A PNG wrapped in SVG is not a vector. Supplied illustrations use responsive AVIF/WebP at quality 90 with PNG fallback. The guardian stays near its native 335px width; do not duplicate brand files in clients.

<!-- feature:brand_identity -->
### Social cards

Use the existing network banner, not another face or a floating enlarged logo.
The 1200 × 630 crop keeps the Kong and network visible above a petroleum fade;
large Space Grotesk copy carries the promise, with Inter for the feature and platform
lines. The banner, logo and mascot drawings are unchanged. ES/EN JPEGs have matching
localized Open Graph/Twitter metadata and alternatives. `source/social-es.svg` and
`source/social-en.svg` retain the wording in `aria-label` and use outlines from the
shared fonts; the Go generator composites those paths, without system-font dependencies.
The headline is one sentence across two lines: "Todas tus VPN bajo tu Kongtrol." /
"All your VPNs under your Kongtrol.", with one final period, not a period or capitalized restart between lines.
Illustration recoloring uses continuous OKLCH hue grading, retaining perceived lightness
and reducing chroma only when needed for sRGB. Do not flatten the aura into a single-channel
green wash. The OG fade starts below the principal connections (ADR-0139).
The exported network banner is a full-bleed rectangle: no white matte, pale rim or
baked-in rounded corners. Crop inside the original frame without cutting the hair or
nodes; apply `border-radius` only in the consuming layout when needed. Do not upscale
the PNG merely to claim more definition.

<!-- feature:brand_motion -->
### Expressive brand motion

The rule map fades gradually into the light security section. The guardian
rests directly on the terminal and follows its desktop sticky scroll, breathing
as one unit with pulses attached to its connections (ADR-0149).
The download banner adds connection pulses and binary digits, not floating addresses
or visitor data. GSAP and the attach sequence loop, with Kong appearing after the
illustrated VPN connects. A lazy Three.js route field adds depth without labels.
One localized icon beside "armed" in the bottom status bar stops all decorative
motion and Lenis; its accessible name and tooltip describe pause/resume. The
compact status remains available on phones. Reduced motion and
save-data retain static artwork. GSAP and WebGL suspend offscreen and in hidden tabs.
The guardian's torso meets the terminal's top edge, at native-scale width; its
breathing stays anchored there. The download heading and controls have a clear
gap and leave the banner's central face unobstructed (ADR-0144). The banner's
natural-proportion image fades into the exact petroleum shared with technical
details at both ends, with no contrasting seam (ADR-0147).

<!-- feature:providers -->
The provider story is a single Petroleum/jade connection diagram. Two input
lanes (official app, or file/client) connect through visible ports to a Kongtrol
hub with the primary color mark and three plain-language capabilities.
Provider names are non-interactive labels, never imitation logos or links.
On phones the input lanes stack above the hub. The diagram is deliberately
static, not another looping demo, and remains complete without JavaScript.
Compatibility and its limits stay in a secondary native disclosure, with a
semantic table and a scroll hint on narrow screens. The rules map precedes the
security section and its guardian. The landing links
to the technical detail in the guide, which links back to the same home section
(ADR-0148).

### Terminal Window (signature)
macOS-style title bar with three dots and a centered mono title (`kongtrol — terminal`), always Petroleum (also on Mineral sections), body in `surface`, 14px mono text at full opacity (every line ≥ 4.5:1), a blinking idle caret at the prompt, 12px corners, the only floating element. Content boots on a CSS timeline already present in the prerendered HTML (no layout shift); visitors can type `help`.

### Provider Monogram (signature)
44×44 tile, 11px corners, two letters in Space Grotesk, subtle gradient and a 5px corner dot in the group color. Our own marks only — never a third-party logo or brand color (ADR-0023).

## Do's and Don'ts

### Do:
- **Do** use the shared petroleum/jade roles and one primary action per section.
- **Do** show connected, connecting, caution and error with words or icons as well as their semantic colors.
- **Do** write anything machine-like in IBM Plex Mono and anything for people in Inter.
- **Do** keep motion for explanatory demos and brand illustrations, only on screen and respecting reduced motion. The only UI motion is state feedback the visitor triggers: disclosures open/close by height (`::details-content`), tab panels and copy confirmations fade in, never on load.
- **Do** use the shared motion tokens in the panel (`web/ui/src/theme/tokens.css`): arrivals (page change, dialog and sheet open, toast, a newly added row) rise `--rise` over `--dur-med` with `--ease-enter`; exits (dialog and sheet close, toast) fade over the shorter `--dur-exit` with `--ease-exit`; switches answer a press with a slightly larger thumb. Nothing animates on first load or on live data ticks.
- **Do** keep the terminal demo and the global petroleum navigation coherent when adding sections.

### Don't:
- **Don't** imply a live connection from a jade action or decoration.
- **Don't** replace the primary Kong with another face or a flat jade inversion.
- **Don't** set brand jade `#009F82` as normal text on white: use deep jade.
- **Don't** add glow, float or breathing effects to buttons and cards; expression belongs to the demos.
- **Don't** render text below 11px or targets below 24px.
- **Don't** use third-party VPN logos or brand colors.
- **Don't** add shadows to anything except the terminal window and the primary button hover (in the panel also the dialog, the toast and floating layers: menu, listbox, calendar).
- **Don't** use native `<select>`, `<datalist>` or date inputs in the panel; use the kit controls (ADR-0067).
