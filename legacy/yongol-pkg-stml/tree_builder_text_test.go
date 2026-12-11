//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.text — 공백을 접고 앞뒤를 떼어 첫 비공백 바이트 위치로 붙인다(공백뿐이면 버림, 엔티티는 복호된 글자, CRLF·한글 위치)
package stml

import (
	"fmt"
	"strings"
	"testing"
)

func TestTreeBuilderText(t *testing.T) {
	cases := []struct {
		src  string // whole source; the text run is src[off:]
		off  int
		data string // decoded text the tokenizer reports
		want string // "text@line:col", "" when nothing is kept
	}{
		{"<p> \n\t </p>", 3, " \n\t ", ""},
		{"<p></p>", 3, "", ""},
		{"<main>\n  Hello   world\n", 6, "\n  Hello   world\n", "Hello world@2:3"},
		{"<p>a &amp; b", 3, "a & b", "a & b@1:4"},
		{"<p>\r\n\t한글  이름", 3, "\r\n\t한글  이름", "한글 이름@2:2"},
		{"<p>한 <b>", 6, " x", "x@1:8"},
		{"&nbsp;x", 0, " x", "x@1:1"},
		{" ", 0, " ", ""},
	}
	for _, c := range cases {
		src := []byte(c.src)
		b := &treeBuilder{file: "p.html", lines: lineStarts(src)}
		b.text(c.data, src[c.off:], c.off)
		var got []string
		for _, ch := range b.top {
			got = append(got, fmt.Sprintf("%s@%d:%d", ch.Text, ch.Pos.Line, ch.Pos.Col))
		}
		if g := strings.Join(got, ";"); g != c.want {
			t.Errorf("text(%q at %d) = %s, want %s", c.data, c.off, g, c.want)
		}
	}
}
