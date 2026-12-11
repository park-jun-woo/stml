//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.comment — 보통 주석은 버리고, 닫히지 않은 주석은 STP-002 check, 앞뒤 공백을 뗀 뒤 @override로 시작하는 주석만 주석 '<' 위치에 STL-001 lint
package stml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestTreeBuilderComment(t *testing.T) {
	src := []byte("<main>\n  <!-- x -->\n</main>")
	cases := []struct {
		data string
		raw  string
		off  int
		want string
	}{
		{" plain note ", "<!-- plain note -->", 9, ""},
		{"", "<!---->", 9, ""},
		{" @override class=\"btn\" ", "<!-- @override class=\"btn\" -->", 9, "STL-001@2:3"},
		{"\n\t@override", "<!--\n\t@override-->", 9, "STL-001@2:3"},
		{"@overrides", "<!--@overrides-->", 0, "STL-001@1:1"},
		{" note @override ", "<!-- note @override -->", 9, ""},
		{" 한글 @override", "<!-- 한글 @override-->", 9, ""},
		{" open", "<!-- open", 9, "STP-002@2:3"},
	}
	for _, c := range cases {
		b := &treeBuilder{file: "p.html", lines: lineStarts(src)}
		b.comment(c.data, []byte(c.raw), c.off)
		var got []string
		for _, d := range b.diags {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if g := strings.Join(got, ";"); g != c.want || (g != "" && (b.diags[0].Level == diagnostic.LevelLint) != (b.diags[0].Code == CodeOverride)) {
			t.Errorf("comment(%q) = %s %v, want %s (P09 lint, P02 check)", c.data, g, b.diags, c.want)
		}
	}
}
