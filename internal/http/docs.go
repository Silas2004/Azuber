package httpapi

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"net/http"
)

// API-Doku unter /docs: Swagger UI lädt die eingebettete OpenAPI-Datei.
//
// Die Swagger-Dateien kommen von unpkg. Die Integrity-Hashes sorgen dafür, dass der Browser
// sie nur ausführt, wenn sie unverändert sind. Bei einem Versionswechsel neu berechnen:
//   curl -sL https://unpkg.com/swagger-ui-dist@<version>/swagger-ui-bundle.js | openssl dgst -sha384 -binary | openssl base64 -A

//go:embed docs/openapi.yaml
var openAPISpec []byte

const swaggerInit = `SwaggerUIBundle({ url: '/docs/openapi.yaml', dom_id: '#swagger-ui', persistAuthorization: true })`

const swaggerHTML = `<!doctype html>
<html lang="de">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>azuber API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css"
        integrity="sha384-wxLW6kwyHktdDGr6Pv1zgm/VGJh99lfUbzSn6HNHBENZlCN7W602k9VkGdxuFvPn" crossorigin="anonymous">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"
          integrity="sha384-wmyclcVGX/WhUkdkATwhaK1X1JtiNrr2EoYJ+diV3vj4v6OC5yCeSu+yW13SYJep" crossorigin="anonymous"></script>
  <script>` + swaggerInit + `</script>
</body>
</html>`

// docsCSP erlaubt nur die Swagger-Dateien von unpkg und das eine Inline-Skript (per Hash).
// Swagger UI setzt Inline-Styles, daher 'unsafe-inline' nur bei style-src.
var docsCSP = func() string {
	h := sha256.Sum256([]byte(swaggerInit))
	return "default-src 'none'; " +
		"script-src https://unpkg.com 'sha256-" + base64.StdEncoding.EncodeToString(h[:]) + "'; " +
		"style-src https://unpkg.com 'unsafe-inline'; " +
		"img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
}()

func serveSpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(openAPISpec)
}

func serveSwaggerUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", docsCSP)
	_, _ = w.Write([]byte(swaggerHTML))
}
