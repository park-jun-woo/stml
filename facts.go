//ff:type feature=stml type=model
//ff:what facts — 검사 규칙이 함께 보는 사이트 사실(범위, ctx 쓰임, 이름표, fetch하는 op)
package stml

// facts is what the check rules read, built once per Check.
type facts struct {
	Site    *Site
	Scopes  []*scope
	Uses    []keyUse // every ctx reference of every scope
	Pages   map[string]*Page
	Layouts map[string]*Layout
	Fetched map[string]bool // ops some element fetches
	Used    map[string]bool // components some element draws
}
