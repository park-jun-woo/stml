//ff:type feature=stml type=model
//ff:what Block — data-in·data-out 블록 하나(맨 ctx 참조 꼴 또는 이름: 값 목록)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Block is one data-in or data-out value. It is either a bare ctx reference
// (Whole != nil: data-out='ctx["post"]', or an action's data-in naming an
// event key) or an object of entries ({name: value, ...}).
type Block struct {
	Pos     diagnostic.Pos // first byte of the value
	Whole   *CtxRef        // bare-reference form; nil for the object form
	Entries []Entry        // object form, in written order
}
