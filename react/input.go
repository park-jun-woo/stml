//ff:type feature=react type=model
//ff:what Input — React 생성 입력(사이트, op 표, OpenAPI 원문, 패키지 이름, 인증 설정, style.css, index.html head)
package react

import "github.com/park-jun-woo/stml"

// Input is everything Generate needs. The caller (yongol) reads the OpenAPI
// document and the manifest and fills it; stml does not read either.
type Input struct {
	Site    *stml.Site    // a checked frontend directory (stml.Check gave no check diagnostic)
	Ops     map[string]Op // operationId -> how to call it
	OpenAPI []byte        // the OpenAPI document as written; emitted as openapi.yaml for openapi-typescript
	Name    string        // npm package name
	Auth    Auth
	Style   []byte // the shared style.css; nil when the project has none
	Head    Head   // what index.html says in <head> beyond the title
}
