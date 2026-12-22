//ff:type feature=stml type=model
//ff:what Value — in 블록의 값 하나(ctx 참조, JSON 리터럴, 객체, 배열)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Value is one value of an in block. Out blocks hold only ValueRef values.
type Value struct {
	Kind    ValueKind
	Pos     diagnostic.Pos
	Ref     *CtxRef // ValueRef
	Literal string  // ValueLiteral: the JSON text as written ("x", 1, true, null)
	Object  []Entry // ValueObject
	Array   []Value // ValueArray
}
