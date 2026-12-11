//ff:type feature=stml type=model
//ff:what GuardExpr — 조건식 구문 트리 노드(Kind에 따라 쓰는 필드가 다르다)
package stml

// GuardExpr is one node of a condition:
//
//	guard     := term (("&&" | "||") term)*        left-associative
//	term      := "!"? atom
//	atom      := "(" guard ")" | ref [ op value | "." lifecycle ]
//	ref       := ident ("." ident)*
//	op        := "=" | "!=" | ">" | "<" | ">=" | "<="
//	value     := ident | number | 'quoted' | "quoted"
//	lifecycle := loading | error | empty | forbidden | notfound
//
// Function calls, arithmetic and ternaries are not part of the language:
// derived values are response fields (RULES.md, temporary decision 1).
type GuardExpr struct {
	Kind      GuardKind
	Op        string     // binary or comparison operator
	Left      *GuardExpr // GuardBinary
	Right     *GuardExpr // GuardBinary
	Operand   *GuardExpr // GuardNot, GuardGroup
	Ref       Source     // GuardCompare, GuardLifecycle, GuardTruthy
	Value     string     // GuardCompare: literal without quotes
	Quoted    bool       // GuardCompare: the literal was quoted (always a string)
	Lifecycle string     // GuardLifecycle
}
