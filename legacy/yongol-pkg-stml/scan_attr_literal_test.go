//ff:func feature=stml type=test control=iteration dimension=1
//ff:what scanAttrLiteral — 큰·작은따옴표 값(닫히지 않으면 끝까지), 맨값(공백·'>'까지), '>' 바로 앞의 빈 값, 원문 끝
package stml

import "testing"

func TestScanAttrLiteral(t *testing.T) {
	cases := []struct {
		raw                    string
		j                      int
		valStart, valEnd, next int
	}{
		{`<a b>`, 4, 4, 4, 4},
		{`<a b="x y">`, 5, 6, 9, 10},
		{`<a b='x"y'>`, 5, 6, 9, 10},
		{`<a b="">`, 5, 6, 6, 7},
		{`<a b="xy`, 5, 6, 8, 9},
		{`<a b=xy c>`, 5, 5, 7, 7},
		{`<a b=xy>`, 5, 5, 7, 7},
		{"<a b=x\ty>", 5, 5, 6, 6},
		{`<a b=x/>`, 5, 5, 7, 7},
		{`<a b=`, 5, 5, 5, 5},
		{`<a b=한글>`, 5, 5, 11, 11},
	}
	for _, c := range cases {
		var s attrSpan
		scanAttrLiteral([]byte(c.raw), c.j, &s)
		if s.valStart != c.valStart || s.valEnd != c.valEnd || s.next != c.next {
			t.Errorf("scanAttrLiteral(%q, %d) = val %d-%d next %d, want %d-%d next %d", c.raw, c.j, s.valStart, s.valEnd, s.next, c.valStart, c.valEnd, c.next)
		}
	}
}
