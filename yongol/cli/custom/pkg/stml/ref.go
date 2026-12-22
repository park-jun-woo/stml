//ff:type feature=stml type=model
//ff:what Ref — 이름 하나와 그 위치(op, 페이지, 레이아웃 이름 참조)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Ref is a name written in an attribute value, with its position.
type Ref struct {
	Name string
	Pos  diagnostic.Pos
}
