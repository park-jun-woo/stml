//ff:func feature=stml type=test control=iteration dimension=1
//ff:what scanAttrValue — 이름 뒤 공백을 건너 '='면 값을 읽고, '/'는 먹고, 그 밖엔 값 없이 다음 위치만 정한다
package stml

import "testing"

func TestScanAttrValue(t *testing.T) {
	cases := []struct {
		raw                    string
		keyEnd                 int
		hasValue               bool
		valStart, valEnd, next int
	}{
		{`<a b="x">`, 4, true, 6, 7, 8},
		{`<a b = "x">`, 4, true, 8, 9, 10},
		{"<a b\n=\nx>", 4, true, 7, 8, 8},
		{`<a b=>`, 4, true, 5, 5, 5},
		{`<a b/>`, 4, false, 3, 3, 5},
		{`<a b c>`, 4, false, 3, 3, 5},
		{`<a b>`, 4, false, 3, 3, 4},
		{`<a b`, 4, false, 3, 3, 4},
	}
	for _, c := range cases {
		s := attrSpan{keyStart: 3, keyEnd: c.keyEnd, valStart: 3, valEnd: 3}
		scanAttrValue([]byte(c.raw), &s)
		if s.hasValue != c.hasValue || s.valStart != c.valStart || s.valEnd != c.valEnd || s.next != c.next {
			t.Errorf("scanAttrValue(%q) = %v val %d-%d next %d, want %v val %d-%d next %d", c.raw, s.hasValue, s.valStart, s.valEnd, s.next, c.hasValue, c.valStart, c.valEnd, c.next)
		}
	}
}
