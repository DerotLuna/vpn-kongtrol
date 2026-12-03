# ADR-0149: Guardian on the terminal and restored footer columns

Status: Accepted · Date: 2026-12-03 · Decision-makers: project maintainer (owner)

## Context

The owner asked for a much softer map-to-security transition, the guardian
directly on the security terminal and moving with it, and the footer's
original menu style with the giant wordmark lower on the screen.

## Decision

Extend the petroleum-to-mineral gradient below the rule map. Place the
native-scale guardian immediately above the security terminal in its existing
sticky wrapper: the pair scrolls together on desktop and remains in normal
flow on narrow screens. Keep the existing animation and static fallback.

Restore the footer's Kongtrol and Legal navigation columns, including downloads
and license, while retaining the shared global links, motion control, and
focus-safe disappearing bottom bar. Give the footer a full-screen minimum,
allow it to grow, and align the watermark to its lower edge.

This supersedes ADR-0148 only for guardian placement, transition and footer
presentation. Its other navigation and progressive-detail decisions remain.

## Verification

Browser checks exercise the relative position during scrolling, native-size
artwork, responsive footer links, reduced motion and static rendering.
Research: [Terminal guardian and footer](../research/2026-12-03-terminal-guardian-footer.md).
