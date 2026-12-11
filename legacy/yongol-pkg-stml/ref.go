//ff:type feature=stml type=model
//ff:what Ref — 이름 하나와 그 원문 위치(operationId, 페이지 이름, 필드 경로, 쿼리 이름 등)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Ref is a name read from an attribute value together with where it was
// written: an operationId, a page or layout name, a field path, a query
// name. Cross checks report at Pos.
type Ref struct {
	Name string
	Pos  diagnostic.Pos
}
