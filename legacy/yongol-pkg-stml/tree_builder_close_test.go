//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.close — 가장 안쪽 같은 이름을 닫고(사이 요소는 STP-002), 짝 없는 끝 태그는 끝 태그 위치에 STP-002, 스택은 그대로
package stml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestTreeBuilderClose(t *testing.T) {
	src := []byte("<main>\n<ul><li>\n</main>")
	at := func(line, col int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: line, Col: col} }
	stack := func() []*Element {
		return []*Element{{Tag: "main", Pos: at(1, 1)}, {Tag: "section", Pos: at(2, 1)}, {Tag: "ul", Pos: at(2, 1)}, {Tag: "li", Pos: at(2, 5)}}
	}
	cases := []struct {
		tag       string
		off       int
		wantStack string
		want      string
	}{
		{"li", 16, "main section ul", ""},
		{"ul", 16, "main section", "STP-002@2:5 <li> is not closed"},
		{"main", 16, "", "STP-002@2:1 <section> is not closed;STP-002@2:1 <ul> is not closed;STP-002@2:5 <li> is not closed"},
		{"p", 16, "main section ul li", "STP-002@3:1 </p> has no open <p>"},
		{"MAIN", 16, "main section ul li", "STP-002@3:1 </MAIN> has no open <MAIN>"},
	}
	for _, c := range cases {
		b := &treeBuilder{file: "p.html", lines: lineStarts(src), stack: stack()}
		b.close(c.tag, c.off)
		var tags, got []string
		for _, el := range b.stack {
			tags = append(tags, el.Tag)
		}
		for _, d := range b.diags {
			got = append(got, fmt.Sprintf("%s@%d:%d %s", d.Code, d.Line, d.Col, d.Message))
		}
		if s, g := strings.Join(tags, " "), strings.Join(got, ";"); s != c.wantStack || g != c.want {
			t.Errorf("close(%q): stack %q diags %s, want stack %q diags %s", c.tag, s, g, c.wantStack, c.want)
		}
	}
}
