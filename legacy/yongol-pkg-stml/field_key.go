//ff:func feature=stml type=util control=sequence
//ff:what fieldKey — 입력 필드의 요청 본문 안 전체 경로(fieldset 경로 + 이름)
package stml

import "strings"

// fieldKey returns the path of el's data-field inside the request body:
// the enclosing fieldset paths and the field name.
func fieldKey(el *Element) string {
	return strings.Join(append(append([]string{}, el.Scope.Group...), el.Field.Name), ".")
}
