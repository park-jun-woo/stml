//ff:type feature=stml type=model
//ff:what Page — 페이지 파일 하나(이름, 뿌리 요소, 경로, 레이아웃·접근·역할·기능, 문서 순서 요소 목록)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Page is one page file. Access, Layout and Roles are the effective values:
// the page root's own attribute wins, otherwise the sitemap item, its
// ancestors and its block decide (ParseDir resolves them).
type Page struct {
	Name     string         // file name without .html
	File     string         // path of the file
	Root     *Element       // the single root element; nil when the file failed to parse
	Route    string         // data-route as written, or the default "/<name>"
	RoutePos diagnostic.Pos // data-route value, or the root element when defaulted
	Layout   string         // effective layout name; "" for none
	Access   string         // effective access: auth | guest | public ("" = public)
	Roles    []string       // effective roles (comma list on data-roles)
	Feature  string         // data-feature on the root; "" when absent
	Elements []*Element     // every element of the page in document order (root first)
}
