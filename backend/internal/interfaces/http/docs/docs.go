// Package docs serves the hand-written OpenAPI spec and a Scalar UI for it.
package docs

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.json
var SpecJSON []byte

const page = `<!doctype html>
<html>
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Opendashly API</title>
</head>
<body>
  <script id="api-reference" data-url="/api/openapi.json"></script>
  <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.76.4"></script>
</body>
</html>`

// Spec serves openapi.json.
func Spec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(SpecJSON)
}

// Page serves the Scalar API reference.
func Page(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page))
}
