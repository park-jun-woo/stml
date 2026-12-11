//ff:func feature=stml type=test control=iteration dimension=1
//ff:what indexAnyFrom — from 이후 첫 일치 위치, from 앞은 보지 않고, 없거나 from이 끝이면 len(raw)
package stml

import "testing"

func TestIndexAnyFrom(t *testing.T) {
	cases := []struct {
		raw  string
		from int
		set  string
		want int
	}{
		{`a "b" c`, 0, `"`, 2},
		{`a "b" c`, 3, `"`, 4},
		{`a "b" c`, 5, `"`, 7},
		{`abc`, 0, `"'`, 3},
		{`abc`, 3, `a`, 3},
		{`abc`, 9, `a`, 3},
		{``, 0, `a`, 0},
		{"한 >", 0, " >", 3},
		{"x\ty>", 1, " \n\r\t\f/>", 1},
	}
	for _, c := range cases {
		if got := indexAnyFrom([]byte(c.raw), c.from, c.set); got != c.want {
			t.Errorf("indexAnyFrom(%q, %d, %q) = %d, want %d", c.raw, c.from, c.set, got, c.want)
		}
	}
}
