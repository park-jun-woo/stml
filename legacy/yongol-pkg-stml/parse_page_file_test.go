//ff:func feature=stml type=test control=iteration dimension=1
//ff:what parsePageFile — 파일을 읽어 ParsePage하고 진단을 뒤에 잇는다; 못 읽으면 이름·파일만 든 Page와 STP-001
package stml

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestParsePageFile(t *testing.T) {
	dir := writeSite(t, map[string]string{
		"users.html": "<main>\n  <h1>사용자</h1>\n</main>",
		"bad.html":   "<main>\n<p>\n</main>",
	})
	if err := os.Symlink(filepath.Join(dir, "nowhere.html"), filepath.Join(dir, "broken.html")); err != nil {
		t.Fatal(err)
	}
	prior := diagnostic.Diagnostic{Code: "PRIOR"}
	cases := []struct{ file, name, roots, diags string }{
		{"users.html", "users", "main", "PRIOR"},
		{"bad.html", "bad", "main", "PRIOR;STP-002@2:1"},
		{"broken.html", "broken", "", "PRIOR;STP-001@0:0"},
		{"missing.html", "missing", "", "PRIOR;STP-001@0:0"},
	}
	for _, c := range cases {
		path := filepath.Join(dir, c.file)
		page, ds := parsePageFile(path, []diagnostic.Diagnostic{prior})
		var roots, diags []string
		for _, el := range page.Elements {
			roots = append(roots, el.Tag)
		}
		for _, d := range ds[1:] {
			diags = append(diags, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col)+map[bool]string{true: "", false: "(file " + d.File + ")"}[d.File == path])
		}
		if r, d := strings.Join(roots, " "), strings.Join(append([]string{ds[0].Code}, diags...), ";"); page.Name != c.name || page.File != path || r != c.roots || d != c.diags {
			t.Errorf("parsePageFile(%s) = %q %q [%s] [%s], want %q [%s] [%s]", c.file, page.Name, page.File, r, d, c.name, c.roots, c.diags)
		}
	}
}
