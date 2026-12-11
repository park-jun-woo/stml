//ff:func feature=stml type=test control=iteration dimension=1
//ff:what ParsePage — 이름·파일·최상위 요소를 채우고, 트리 진단과 data-* 진단을 위치 순으로 합친다(진단이 있어도 읽은 만큼 돌려준다)
package stml

import (
	"fmt"
	"strings"
	"testing"
)

func TestParsePage(t *testing.T) {
	cases := []struct {
		file, src string
		name      string
		roots     string
		diags     string
	}{
		{"f/users.html", "<main data-route=\"/users\">\n  <h1>사용자</h1>\n</main>", "users", "main", ""},
		{"f/users.html", "hi\n<main data-bogus=1>\n<p>\n</main>\n<section></section>", "users", "main section", "STP-009@1:1;STP-005@2:7;STP-002@3:1;STP-009@5:1"},
		{"empty.html", "", "empty", "", "STP-009@0:0"},
		{"f/한글.html", "<main>\r\n<p>x</p></main>\r\n<", "한글", "main", "STP-009@1:1;STP-009@3:1"},
		{"f/l.html", "<main><slot data-outlet></slot></main>", "l", "main", "STP-006@1:13"},
	}
	for _, c := range cases {
		page, ds := ParsePage(c.file, []byte(c.src))
		var roots, diags []string
		for _, el := range page.Elements {
			roots = append(roots, el.Tag)
		}
		for _, d := range ds {
			diags = append(diags, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if r, d := strings.Join(roots, " "), strings.Join(diags, ";"); page.Name != c.name || page.File != c.file || r != c.roots || d != c.diags {
			t.Errorf("ParsePage(%q) = %q %q [%s] [%s], want %q %q [%s] [%s]", c.file, page.Name, page.File, r, d, c.name, c.file, c.roots, c.diags)
		}
	}
}
