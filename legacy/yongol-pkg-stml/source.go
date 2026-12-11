//ff:type feature=stml type=model
//ff:what Source — 값 원천 하나(종류, op 이름, 경로 또는 상수, 위치)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Source is where a value comes from: "route.BuildingID", "item.id",
// "query.search", "me.role", "ListUnits.total", "deposit", "'office'".
type Source struct {
	Kind SourceKind
	Op   string         // operationId for SourceOp; "" otherwise
	Name string         // path after the prefix (or after the op), the bare field path, or the literal text without quotes
	Pos  diagnostic.Pos // first byte of the source text
}
