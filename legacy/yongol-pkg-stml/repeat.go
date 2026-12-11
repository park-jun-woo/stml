//ff:type feature=stml type=model
//ff:what Repeat — 반복 입력 묶음(fieldset data-field)의 최소·최대 항목 수
package stml

// Repeat is the item count bound of an array-of-object input group
// (<fieldset data-field="tenants" data-min="1">). Max 0 means no bound.
type Repeat struct {
	Min int
	Max int
}
