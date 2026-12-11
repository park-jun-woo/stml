//ff:type feature=stml type=model
//ff:what Site — 프런트 폴더 하나(페이지, 레이아웃, 사이트맵, 컴포넌트 계약)를 읽은 결과
package stml

// Site is one frontend directory: <specs>/frontend/ for a single site or
// <specs>/frontend/<domain>/ for one domain. ParseDir fills it; parts that
// fail to parse are left out and reported as diagnostics.
type Site struct {
	Dir        string               // the frontend directory as given to ParseDir
	Pages      []*Page              // *.html, sorted by name
	Layouts    []*Layout            // layouts/*.html, sorted by name
	Sitemap    *Sitemap             // sitemap.html; nil when absent
	Components map[string]*Contract // components/<name>.yaml by component name
	Shared     []string             // components/_*.ts and _*.tsx: shared modules without a contract, sorted by path
	EntryIndex string               // data-index page of the data-entry sitemap block ("" if none): first screen before sign-in
	HomeIndex  string               // data-index page of the other sitemap blocks ("" if none): first screen after sign-in
}
