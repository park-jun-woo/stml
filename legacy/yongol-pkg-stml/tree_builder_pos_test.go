//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.pos — 바이트 위치를 1부터 센 줄·바이트 칸으로(CRLF의 \r은 줄 끝 칸, 한글은 3바이트, 빈 줄, 파일 끝)
package stml

import "testing"

func TestTreeBuilderPos(t *testing.T) {
	src := []byte("a\r\n한글 b\n\nx")
	b := &treeBuilder{file: "p.html", lines: lineStarts(src)}
	cases := []struct{ off, line, col int }{
		{0, 1, 1},
		{1, 1, 2},
		{2, 1, 3},
		{3, 2, 1},
		{6, 2, 4},
		{10, 2, 8},
		{11, 2, 9},
		{12, 3, 1},
		{13, 4, 1},
		{14, 4, 2},
	}
	for _, c := range cases {
		p := b.pos(c.off)
		if p.File != "p.html" || p.Line != c.line || p.Col != c.col {
			t.Errorf("pos(%d) = %s:%d:%d, want p.html:%d:%d", c.off, p.File, p.Line, p.Col, c.line, c.col)
		}
	}
}
