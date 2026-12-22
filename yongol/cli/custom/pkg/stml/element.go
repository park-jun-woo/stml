//ff:type feature=stml type=model
//ff:what Element — 페이지·레이아웃의 요소 하나(태그, 종류, op·컴포넌트 이름, in·out 블록, 행동 속성, 자식)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Element is one element of a page or layout. Kind says what it does; Name
// is the op (fetch, action) or the component name (component).
type Element struct {
	Tag         string         // lower-case tag name
	Pos         diagnostic.Pos // the element's '<'
	Kind        Kind
	Name        string         // op name for fetch/action, component name for component; "" otherwise
	NamePos     diagnostic.Pos // value of data-fetch / data-action / data-component
	In          *Block         // data-in; nil when absent
	Out         *Block         // data-out; nil when absent
	Class       []string       // class tokens
	ClassPos    diagnostic.Pos
	Invalidates []Ref  // data-invalidates op names (action)
	Redirect    *Ref   // data-redirect page name (action); nil when absent
	Links       []Ref  // data-link page names (component)
	Nav         bool   // data-nav (component in a layout)
	Logout      *Ref   // data-logout op name (component); nil when absent
	Attrs       []Attr // every attribute as written, read or not
	Children    []*Element
	Parent      *Element `json:"-"` // nil for the root
}
