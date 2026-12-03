# ADR-0145: Preserve the terminal bar and existing document sidebars

Status: Superseded by ADR-0148 · Date: 2026-12-03 · Decision-makers: project maintainer (owner)

## Context

The owner clarified that the bottom bar was meant to change destinations, not
its appearance. The new rounded tabs, taller bar and homepage section selector
misinterpreted that request. The visual refinement concerned the existing
lateral contents menus on the guide and legal pages.

## Decision

Restore the original slim terminal bar: the session label, numbered mono links,
solid jade active window, trailing asterisk and clock. Keep global page links,
`aria-current="page"` and the discreet pause control beside "armed".

On phones keep the same single strip. Its link region scrolls horizontally
when necessary, including when keyboard focus reaches an offscreen link.
Keep "armed" and pause visible; hide the session label and clock at narrow widths.
Do not restore the old decorative tunnel counter, which was not live data.

Remove all homepage section-navigation markup, its component, section-name
catalog and dedicated styles. Keep contextual download links and the header
behavior unchanged.

Guide, Terms, Privacy and Security retain the same left contents column and
mobile section selector. Only refine the sidebar's spacing, title separator
and active number/rail; remove the surrounding card treatment.

This supersedes only ADR-0144's bottom-bar presentation and homepage menu.
Its artwork, provider story, header and build-time stars decisions remain.

## Verification

Browser checks cover the original 32px strip, narrow keyboard reachability,
the absence of homepage section menus, the document sidebar's left-column
placement and working current-section state. Static checks also enforce the
homepage constraint without JavaScript.

Research: [Navigation correction](../research/2026-12-03-terminal-navigation.md).
