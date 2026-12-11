//ff:func feature=stml type=test control=iteration dimension=1
//ff:what byteAt — 범위 안이면 그 바이트, 음수·끝 너머·빈 원문이면 0
package stml

import "testing"

func TestByteAt(t *testing.T) {
	cases := []struct {
		raw  []byte
		i    int
		want byte
	}{
		{[]byte("ab"), 0, 'a'},
		{[]byte("ab"), 1, 'b'},
		{[]byte("ab"), 2, 0},
		{[]byte("ab"), -1, 0},
		{nil, 0, 0},
		{[]byte("한"), 1, 0x95},
	}
	for _, c := range cases {
		if got := byteAt(c.raw, c.i); got != c.want {
			t.Errorf("byteAt(%q, %d) = %#x, want %#x", c.raw, c.i, got, c.want)
		}
	}
}
