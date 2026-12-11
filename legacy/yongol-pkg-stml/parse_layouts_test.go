//ff:func feature=stml type=test control=iteration dimension=1
//ff:what parseLayouts — layouts/의 *.html만 Layout으로(이름 순), 하위 폴더 .html은 STP-010, 못 읽는 파일·폴더는 STP-001; 받은 진단은 앞에 둔다
package stml

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestParseLayouts(t *testing.T) {
	dir := writeSite(t, map[string]string{
		"layouts/main.html":     "<main>\n<slot data-outlet></slot>\n</main>",
		"layouts/admin.html":    "<main>\n<aside>\n</main>",
		"layouts/readme.txt":    "",
		"layouts/sub/x.html":    "",
		"layouts/empty/keep.md": "",
		"plain/only.html":       "<main></main>",
	})
	if err := os.Symlink(filepath.Join(dir, "nowhere"), filepath.Join(dir, "layouts", "broken.html")); err != nil {
		t.Fatal(err)
	}
	prior := diagnostic.Diagnostic{Code: "PRIOR"}
	cases := []struct{ sub, layouts, diags string }{
		{"layouts", "admin main", "PRIOR;STP-002 layouts/admin.html@2:1;STP-001 layouts/broken.html@0:0;STP-010 layouts/sub/x.html@0:0"},
		{"plain", "only", "PRIOR"},
		{"missing", "", "PRIOR;STP-001 missing@0:0"},
	}
	for _, c := range cases {
		layouts, ds := parseLayouts(filepath.Join(dir, c.sub), []diagnostic.Diagnostic{prior})
		var names []string
		for _, l := range layouts {
			names = append(names, l.Name)
		}
		diags := []string{ds[0].Code}
		for _, d := range ds[1:] {
			diags = append(diags, fmt.Sprintf("%s %s@%d:%d", d.Code, strings.TrimPrefix(d.File, dir+"/"), d.Line, d.Col))
		}
		if n, d := strings.Join(names, " "), strings.Join(diags, ";"); n != c.layouts || d != c.diags {
			t.Errorf("parseLayouts(%s) = [%s] [%s], want [%s] [%s]", c.sub, n, d, c.layouts, c.diags)
		}
	}
}
