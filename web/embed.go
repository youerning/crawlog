package web

import "embed"

// Dist holds the built dashboard. Vite writes to web/dist; the placeholder
// index.html keeps `go build` working before the first frontend build.
//
//go:embed all:dist
var Dist embed.FS
