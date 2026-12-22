//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what readLayoutsDir — layouts/의 .html을 레이아웃으로 읽는다(하위 폴더의 .html은 진단)
package stml

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readLayoutsDir reads every .html of layouts/ as a layout. Subfolders
// are not read; .html files in them are reported.
func readLayoutsDir(site *Site, dir string) []diagnostic.Diagnostic {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []diagnostic.Diagnostic{readDiag(dir, err)}
	}
	var diags []diagnostic.Diagnostic
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if strings.HasSuffix(e.Name(), ".html") {
			diags = append(diags, readLayoutFile(site, path)...)
			continue
		}
		if e.IsDir() {
			diags = append(diags, strayHTML(path)...)
		}
	}
	return diags
}
