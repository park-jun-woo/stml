//ff:func feature=stml type=test control=iteration dimension=1
//ff:what componentNames — *.tsx 파일 이름(확장자 뺌, 이름 순)만 모으고, 아래 .html은 STP-010, 못 읽는 폴더는 STP-001; 받은 진단은 앞에 그대로 둔다
package stml

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestComponentNames(t *testing.T) {
	dir := writeSite(t, map[string]string{
		"components/UserChart.tsx":    "",
		"components/AvatarPicker.tsx": "",
		"components/helper.ts":        "",
		"components/folder.tsx/x.tsx": "",
		"components/stray.html":       "",
		"components/sub/deep.html":    "",
		"components/sub/Nested.tsx":   "",
		"empty/readme.md":             "",
	})
	prior := diagnostic.Diagnostic{Code: "PRIOR"}
	cases := []struct{ sub, names, diags string }{
		{"components", "AvatarPicker UserChart", "PRIOR;STP-010 components/stray.html;STP-010 components/sub/deep.html"},
		{"empty", "", "PRIOR"},
		{"missing", "", "PRIOR;STP-001 missing"},
	}
	for _, c := range cases {
		names, ds := componentNames(filepath.Join(dir, c.sub), []diagnostic.Diagnostic{prior})
		var diags []string
		for _, d := range ds {
			diags = append(diags, strings.TrimSpace(fmt.Sprintf("%s %s", d.Code, strings.TrimPrefix(d.File, dir+"/"))))
		}
		if n, d := strings.Join(names, " "), strings.Join(diags, ";"); n != c.names || d != c.diags {
			t.Errorf("componentNames(%s) = [%s] [%s], want [%s] [%s]", c.sub, n, d, c.names, c.diags)
		}
	}
}
