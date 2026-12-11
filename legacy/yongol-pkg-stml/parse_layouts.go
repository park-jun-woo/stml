//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what parseLayouts — layouts/ 폴더의 *.html을 Layout으로 읽는다(하위 폴더의 .html은 STP-010)
package stml

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// parseLayouts reads every <dir>/*.html as a layout, appending diagnostics
// to diags.
func parseLayouts(dir string, diags []diagnostic.Diagnostic) ([]*Layout, []diagnostic.Diagnostic) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, append(diags, readDiag(dir, err))
	}
	var layouts []*Layout
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if e.IsDir() {
			diags = append(diags, strayHTML(path)...)
			continue
		}
		if !strings.HasSuffix(e.Name(), ".html") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			diags = append(diags, readDiag(path, err))
			continue
		}
		layout, more := ParseLayout(path, src)
		layouts = append(layouts, layout)
		diags = append(diags, more...)
	}
	return layouts, diags
}
