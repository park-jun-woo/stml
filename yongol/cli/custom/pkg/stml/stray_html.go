//ff:func feature=stml type=parser control=sequence
//ff:what strayHTML — STML이 읽지 않는 폴더 안의 .html마다 진단한다(STP-010)
package stml

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// strayHTML reports every .html file under dir, a folder STML does not
// read: a page or layout there would silently not exist.
func strayHTML(dir string) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".html") {
			diags = append(diags, parseDiag(diagnostic.Pos{File: path}, CodeNotRead, "STML does not read .html files in this folder", "Pages sit in the frontend directory, layouts in layouts/"))
		}
		return nil
	})
	if err != nil {
		diags = append(diags, readDiag(dir, err))
	}
	return diags
}
