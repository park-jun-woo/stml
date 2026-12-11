//ff:func feature=stml type=test control=sequence
//ff:what contractTexts — 요소의 직접 글자마다 그 글자 위치에 진단하고 자식 요소 안 글자는 보지 않는지 본다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestContractTexts(t *testing.T) {
	p1, p2 := diagnostic.Pos{Line: 1, Col: 7}, diagnostic.Pos{Line: 2, Col: 3}
	inner := &Element{Children: []Child{{Text: "deep", Pos: diagnostic.Pos{Line: 9, Col: 9}}}}
	el := &Element{Children: []Child{{Text: "one", Pos: p1}, {Element: inner, Pos: diagnostic.Pos{Line: 1, Col: 12}}, {Text: "two", Pos: p2}}}
	got := contractTexts(el)
	if len(got) != 2 || got[0].Pos != p1 || got[1].Pos != p2 {
		t.Fatalf("contractTexts = %v, want findings at %v and %v", got, p1, p2)
	}
	if got[0].Message != "text on a contract-only page is not generated and is ignored" || got[0].Advice == "" {
		t.Errorf("finding = %+v", got[0])
	}
	if got := contractTexts(&Element{}); got != nil {
		t.Errorf("no children: contractTexts = %v, want nil", got)
	}
}
