//ff:func feature=stml type=test control=iteration dimension=1
//ff:what ParseLayout — 이름·파일·최상위 요소를 채우고, 레이아웃 어휘로 읽어 트리 진단과 합쳐 위치 순으로 돌려준다
package stml

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseLayout(t *testing.T) {
	cases := []struct {
		file, src string
		name      string
		roots     string
		diags     string
	}{
		{"f/layouts/main.html", "<main>\n<slot data-outlet></slot>\n</main>", "main", "main", ""},
		{"f/layouts/main.html", "<main data-route=\"/x\">\n<slot data-outlet>\n</main>", "main", "main", "STP-006@1:7;STP-002@2:1"},
		{"admin.html", "", "admin", "", "STP-009@0:0"},
		{"f/layouts/two.html", "<header></header>\n<main></main>", "two", "header main", "STP-009@2:1"},
	}
	for _, c := range cases {
		layout, ds := ParseLayout(c.file, []byte(c.src))
		var roots, diags []string
		for _, el := range layout.Elements {
			roots = append(roots, el.Tag)
		}
		for _, d := range ds {
			diags = append(diags, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if r, d := strings.Join(roots, " "), strings.Join(diags, ";"); layout.Name != c.name || layout.File != c.file || r != c.roots || d != c.diags {
			t.Errorf("ParseLayout(%q) = %q %q [%s] [%s], want %q %q [%s] [%s]", c.file, layout.Name, layout.File, r, d, c.name, c.file, c.roots, c.diags)
		}
	}
}
