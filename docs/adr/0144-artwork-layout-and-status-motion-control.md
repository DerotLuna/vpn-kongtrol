# ADR-0144: Connected artwork, global navigation and status motion control

Status: Partially superseded by ADR-0145 (bottom-bar appearance and homepage section navigation), ADR-0146 (provider presentation) and ADR-0147 (header presentation and banner entry); other artwork and build-time stars retained · Date: 2026-12-03 · Decision-makers: project maintainer (owner)

## Context

The enlarged guardian looked soft and its torso appeared cut off. The download
button covered the banner's face. The owner requested more separation and a
discrete motion button beside "armed".
They also requested a complete provider-section redesign that connects better
with the guardian section.
This replaces ADR-0079's hidden mobile bar, footer link groups and jump-menu
visibility rule; its hero and footer-sizing decisions remain unchanged.

## Decision

Keep ADR-0143's looping motion and fallbacks, but return the guardian to a
335px layout width. Place its torso at the section boundary and anchor its
breathing scale at the bottom, without vertical bobbing.

On desktop the download heading and controls occupy opposite sides of a
reserved central artwork area. Narrow layouts place content below the face
and separate the controls from the heading.

Move the existing motion control into the bottom status bar, beside "armed".
It uses an icon, a localized accessible name and a native tooltip. The status
bar remains compact on phones.

Replace the provider name paragraph and monogram cards with two visible paths:
official app attachment, or a configuration file/official client. Plain provider
names feed a shared-control caption. A continuation link and the same mineral
surface connect that idea to the guardian. A native disclosure holds the full
unchanged per-system support matrix, limitations and guide link; no new support
or simultaneous full-tunnel capability is implied.

Use the same bottom navigation on all ten pages: Home, Guide, Privacy, Security
and Terms, with localized links and `aria-current="page"`. Keep "armed" and the
motion control beside it (a second compact row on phones). Remove the duplicate
footer menus. Page sections remain separate: a persistent compact home selector,
and guide/legal sidebars or their narrow-screen section selectors.

The header contains only the primary logo, the existing context-aware download
action, GitHub and language. Hide it while scrolling down; reveal it when scrolling
up, near the top or when a header control receives keyboard focus. Do not remove
hidden controls from the tab order or require hover to discover the header.

Read the public repository's `stargazers_count` once per build with a five-second
timeout. Show that snapshot beside GitHub, including a real zero. On failure omit
the number; never fabricate one. No browser call, credential or visitor data is
involved. The count refreshes on the next build, not continuously.

## Verification

Browser assertions cover native-scale artwork, the torso baseline, separation
and the illustrated face's safe area. The control remains accessible at all
tested widths. Static artwork still works without JavaScript.
Static checks cover the global navigation on every localized page, while browser
checks cover scroll direction, keyboard recovery and the absence of visitor
requests to GitHub. Repository metadata tests cover zero, valid counts, malformed
responses, rate limits and connection failures.

Research: [Artwork layout](../research/2026-12-03-artwork-layout.md).
