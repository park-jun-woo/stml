//ff:type feature=stml type=model
//ff:what SourceKind — 값 원천의 종류(route, item, query, carry, me, env, op, field, literal, event)
package stml

// SourceKind says where a value comes from. Each attribute accepts a fixed
// subset (see RULES.md "원천").
type SourceKind string

// Source kinds.
const (
	SourceRoute   SourceKind = "route"   // route.<Name>: a path segment of this page
	SourceItem    SourceKind = "item"    // item.<field>: the row of the enclosing data-each
	SourceQuery   SourceKind = "query"   // query.<name>: the URL query string
	SourceCarry   SourceKind = "carry"   // carry.<name>: a value the previous page carried over (data-carry)
	SourceMe      SourceKind = "me"      // me.<claim>: a claim of the signed-in user
	SourceEnv     SourceKind = "env"     // env.<flag>: a public frontend flag
	SourceOp      SourceKind = "op"      // <Op>.<field> or <Op>.<lifecycle>: another fetch of this page
	SourceField   SourceKind = "field"   // <field>: a response field in scope
	SourceLiteral SourceKind = "literal" // 'text' or a number
	SourceEvent   SourceKind = "event"   // <event>: a value an island emits (data-emit)
)
