// Package assets embeds the brand assets from assets/brand/ (the single
// committed copy of the logo, marks and self-hosted fonts) for
// the tray app and the CLI. The dashboard (web/ui) bundles what it needs at
// build time (Vite alias @brand), so the server embeds no copy of its own.
package assets

// icon.go embeds color tray-<px>.png derivatives of the primary mark.
