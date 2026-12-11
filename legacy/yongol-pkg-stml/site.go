//ff:type feature=stml type=model
//ff:what Site — 프런트엔드 폴더 하나(도메인 하나)의 STML 전체(페이지, 레이아웃, 사이트맵, 컴포넌트 파일)
package stml

// Site is the parse result of one frontend directory: frontend/ for a
// single-site project, frontend/<domain>/ for each domain.
type Site struct {
	Dir        string
	Pages      []*Page   // <dir>/*.html except sitemap.html, file name order
	Layouts    []*Layout // <dir>/layouts/*.html, file name order
	Sitemap    *Sitemap  // <dir>/sitemap.html; nil when absent
	Components []string  // <dir>/components/*.tsx names without extension, sorted
}
