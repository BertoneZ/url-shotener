package web

import "embed"

// Files embebe los archivos del frontend dentro del binario compilado de Go.
//
//go:embed index.html styles.css app.js
var Files embed.FS
