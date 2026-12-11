//ff:type feature=stml type=model
//ff:what SortOrder — data-default-sort 값(정렬 키와 방향)
package stml

// SortOrder is a data-default-sort value: "<key> asc|desc". The key is a
// value of the sort query parameter (checked against OpenAPI as a cross
// rule).
type SortOrder struct {
	Key  Ref
	Desc bool
}
