//ff:func feature=stml type=test control=iteration dimension=1
//ff:what scanAttrKey — 이름은 공백·'/'·'>'·'='에서 끝나고, 맨 앞 '='는 이름에 들고, 끝까지 가면 len
package stml

import "testing"

func TestScanAttrKey(t *testing.T) {
	cases := []struct {
		raw  string
		i    int
		want int
	}{
		{`<a href="x">`, 3, 7},
		{`<a b c>`, 3, 4},
		{`<a b/>`, 3, 4},
		{`<a b>`, 3, 4},
		{"<a b\tc>", 3, 4},
		{"<a b\nc>", 3, 4},
		{"<a b\r\nc>", 3, 4},
		{"<a b\fc>", 3, 4},
		{`<a =x>`, 3, 5},
		{`<a ==x>`, 3, 4},
		{`<a b`, 3, 4},
		{`<a data-이름=1>`, 3, 14},
		{`<a "q'=1>`, 3, 6},
	}
	for _, c := range cases {
		if got := scanAttrKey([]byte(c.raw), c.i); got != c.want {
			t.Errorf("scanAttrKey(%q, %d) = %d, want %d", c.raw, c.i, got, c.want)
		}
	}
}
