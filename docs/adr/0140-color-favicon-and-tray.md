# ADR-0140: Use the primary color face for favicons and native tray icons

Version 1.0.0 · 2026-12-02

Status: Partially superseded by ADR-0142 (landing favicon framing) · Date: 2026-12-02

## Context and Problem Statement

The owner rejected the generated silhouette favicon as unlike the chosen color head
and requested the same color logo in the native tray. The old negative-space rule
addressed a different line-art logo; thresholding the new shaded face changes its expression.

## Decision Outcome

- Derive the favicon and each native tray size directly from `logo-kong.png`, retaining
  its petroleum/jade colors, light face, network arc and transparency. No new drawing,
  binary threshold or whole-image theme tint.
- Landing and panel use the existing 32px color PNG as their favicon. The attach-demo
  badge uses it too. Redirect the landing's former favicon URL to the PNG.
- Windows keeps a real multi-frame ICO; Linux and macOS keep PNG. Use systray's regular
  `SetIcon` on macOS, not its template API, so the system does not flatten the logo.
  This is a deliberate owner-directed color identity, not a claim that macOS requires
  color menu-bar artwork.
- Retain state words, menu actions, per-state colors and the hollow stopped badge.
  Reduce the badge radius from 15% (minimum 2.5px) to 12% (minimum 2px), retaining its
  transparent gap. The former gap erased part of the new light cheek at 16px;
  regression tests require light facial pixels to survive every badge at every size.
- Small plateless application ICO frames also use the primary color head. Larger
  application plates and platform geometry remain.
- At the owner's further request, installer wizard side panels and small headers use
  the guardian illustration. Side panels retain the petroleum background and wordmark;
  headers keep transparency. Preserve the guardian's aspect ratio at every existing
  DPI size. Icons still use the primary head, not the guardian.
- Delete the obsolete silhouette assets and their tracing/hinting pipeline. Keep
  true outline geometry for the wordmark and social lettering only.

This supersedes ADR-0044's artwork/tint/badge-size choices, ADR-0135's compact masks
and ADR-0052's monochrome small ICO frames. Other native-menu behavior remains.

## Confirmation and Impact

Tests check color retention, transparent corners, ICO structure, intact facial
pixels under all state badges and unstretched guardian artwork in side/header sizes.
Preview actual 16–64px marks on light/dark backgrounds and the installer artwork.
Build the panel and landing to verify real favicon references; rebuild Windows PE
resources so executable icons match the generated ICO.

Windows validation is local; Linux can be cross-compiled. Native macOS appearance
requires a macOS runtime and is not claimed verified from Windows.

Change impact: no aplica to CLI/config reference, wizard operating instructions,
README setup steps and security/privacy disclosures: no new command, option,
network request or tunnel behavior. Shared generated artwork reaches the existing surfaces.

## Sources

[Icon API, format and regression evidence](../research/2026-12-02-color-identity-icons.md).
