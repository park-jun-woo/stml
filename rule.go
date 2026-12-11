//ff:type feature=stml type=model
//ff:what rule — 단독 검사 규칙 하나(코드와 찾는 함수)
package stml

// rule is one standalone check: its code and the function that finds its
// problems.
type rule struct {
	Code   string
	Detect func(*facts) []finding
}
