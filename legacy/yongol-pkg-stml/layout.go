//ff:type feature=stml type=model
//ff:what Layout — 레이아웃 파일 하나(이름, 파일, 최상위 요소)
package stml

// Layout is one layout file (frontend/layouts/<name>.html): the shell pages
// render inside, at its <slot data-outlet>.
type Layout struct {
	Name     string // file name without .html
	File     string
	Elements []*Element
}
