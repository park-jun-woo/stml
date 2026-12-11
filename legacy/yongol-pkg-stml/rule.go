//ff:type feature=stml type=model
//ff:what rule — 단독 규칙 하나(코드, 탐지 함수). 수준·요약·옛 ID는 codes.yaml에
package stml

// rule is one single-SSOT check rule: it reads only the STML of one
// frontend directory. Every rule is judged in plain Go (RULES.md "경로").
// Its level comes from the code's kind letter; its summary and legacy
// names are in codes.yaml.
type rule struct {
	ID     string
	Detect func(*Site) []finding
}
