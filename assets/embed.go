//go:build !wasm

// Package assets embeds the JS half of a webtyp edge, for goflare (or any other bundler) to
// read without vendoring a copy. The Go side of this contract lives in workers/ and edge/ —
// see AGENTS.md.
package assets

import _ "embed"

// WorkerMJS is the module Worker Cloudflare calls (the deployed main module). It imports the
// goesm output of the edge as AppModule on the first event.
//
//go:embed worker.mjs
var WorkerMJS []byte

// AppModule is the file name the goesm output of web/edge must be uploaded as, next to the
// main module: worker.mjs imports "./" + AppModule.
const AppModule = "app.js"
