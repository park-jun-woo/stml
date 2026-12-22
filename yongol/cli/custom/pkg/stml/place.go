//ff:type feature=stml type=model
//ff:what place — 사이트맵이 페이지에 주는 값(레이아웃, 접근, 역할)
package stml

// place is what the sitemap gives a page: the block's layout and the
// access and roles of the item, its ancestors and its block.
type place struct {
	Layout string
	Access string
	Roles  []string
}
