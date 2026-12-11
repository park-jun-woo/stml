//ff:type feature=stml type=model
//ff:what Page — STML 페이지 파일 하나(이름, 파일, 최상위 요소)
package stml

// Page is one page file (frontend/<name>.html). A page has exactly one root
// element (STV-001); page-level attributes (data-route, data-layout,
// data-access, data-roles, data-feature, data-contract) sit on it.
type Page struct {
	Name     string     // file name without .html; the name data-link and the sitemap use
	File     string     // path as given to the parser
	Elements []*Element // top-level elements in document order
}
