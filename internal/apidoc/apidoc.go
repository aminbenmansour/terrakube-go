// Package apidoc carries the OpenAPI document upstream Terrakube serves at
// /doc. The spec is upstream's published openapi-spec/v2_27_0.yml (Apache-2.0),
// which is JSON; it describes the Elide /api/v1 surface this API mirrors.
package apidoc

import _ "embed"

//go:embed v2_27_0.json
var document []byte

// Document returns the OpenAPI document as JSON.
func Document() []byte {
	return document
}
