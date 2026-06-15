package api

import _ "embed"

// OpenAPIYAML is the embedded OpenAPI 3 specification served at GET /docs/openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPIYAML []byte
