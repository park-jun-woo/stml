//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.unclosed — 남은 요소마다 그 '<' 위치에 STP-002 "<x> is not closed", 없으면 진단 없음
package stml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestTreeBuilderUnclosed(t *testing.T) {
	at := func(line, col int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: line, Col: col} }
	cases := []struct {
		els  []*Element
		want string
	}{
		{nil, ""},
		{[]*Element{{Tag: "main", Pos: at(1, 1)}}, "STP-002@1:1 <main> is not closed|Add </main> where the element ends"},
		{[]*Element{{Tag: "ul", Pos: at(2, 3)}, {Tag: "li", Pos: at(3, 5)}}, "STP-002@2:3 <ul> is not closed|Add </ul> where the element ends;STP-002@3:5 <li> is not closed|Add </li> where the element ends"},
	}
	for _, c := range cases {
		b := &treeBuilder{file: "p.html"}
		b.unclosed(c.els)
		var got []string
		for _, d := range b.diags {
			got = append(got, fmt.Sprintf("%s@%d:%d %s|%s", d.Code, d.Line, d.Col, d.Message, d.Advice))
		}
		if g := strings.Join(got, ";"); g != c.want {
			t.Errorf("unclosed(%d els) = %s, want %s", len(c.els), g, c.want)
		}
	}
}
