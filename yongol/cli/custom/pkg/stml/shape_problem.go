//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what shapeProblem — 속성 값이 그 속성이 받는 꼴(이름, 경로, 목록, 값 없음)이 아닌 까닭, 맞거나 꼴이 정해지지 않았으면 ""
package stml

import "fmt"

// shapeProblem says why the value of a is not the shape its attribute
// takes (attrShapes); "" when it is, or when the attribute has no fixed
// shape (class and blocks are checked by their readers).
func shapeProblem(a Attr) string {
	s, ok := attrShapes[a.Name]
	if !ok {
		return ""
	}
	items := splitItems(a.Value, s.sep)
	if len(items) == 0 {
		return fmt.Sprintf("%s is empty; it takes %s", a.Name, s.what)
	}
	for _, it := range items {
		if !s.re.MatchString(it) {
			return fmt.Sprintf("%s=%q is not %s", a.Name, a.Value, s.what)
		}
	}
	return ""
}
