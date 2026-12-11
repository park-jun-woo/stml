//ff:type feature=stml type=model
//ff:what Scope — 요소의 data-* 값을 읽는 데이터 맥락(바깥 fetch op, each 경로, action op, fieldset 경로)
package stml

// Scope is the data context an element's own attributes are read in. It is
// the context of the enclosing elements only: an element's own data-fetch,
// data-each, data-action or fieldset data-field applies to its children.
//
// A data-bind inside <section data-fetch="ListUnits"><ul data-each="items">
// has Scope{Fetch: "ListUnits", Each: ["items"]}: its field is looked up in
// the item schema of the items array of ListUnits' 2xx response.
type Scope struct {
	Fetch  string   // operationId of the nearest enclosing data-fetch or data-options; "" when none
	Each   []string // data-each field paths from that fetch inward
	Action string   // operationId of the nearest enclosing data-action; "" when none
	Group  []string // data-field paths of the enclosing fieldsets inside that action
}
