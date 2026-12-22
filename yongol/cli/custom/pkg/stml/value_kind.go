//ff:type feature=stml type=model
//ff:what ValueKind — 값 종류(ctx 참조, 리터럴, 객체, 배열)
package stml

// ValueKind is the shape of a Value.
type ValueKind int

// The value kinds.
const (
	ValueRef ValueKind = iota
	ValueLiteral
	ValueObject
	ValueArray
)
