//ff:func feature=stml type=test control=iteration dimension=1
//ff:what posIn — 값 안 바이트 위치를 원본 위치로: 같은 줄은 칸을 더하고, 값 안 줄바꿈 뒤는 줄을 세고 칸을 줄 머리부터 센다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestPosIn(t *testing.T) {
	a := Attr{Value: "ab\ncd\n\nef", ValuePos: diagnostic.Pos{File: "p.html", Line: 3, Col: 10}}
	cases := []struct {
		off, line, col int
	}{
		{0, 3, 10},
		{1, 3, 11},
		{3, 4, 1},
		{4, 4, 2},
		{7, 6, 1},
		{8, 6, 2},
	}
	for _, c := range cases {
		got := posIn(a, c.off)
		if got.File != "p.html" || got.Line != c.line || got.Col != c.col {
			t.Errorf("off %d: %+v, want %d:%d", c.off, got, c.line, c.col)
		}
	}
}
