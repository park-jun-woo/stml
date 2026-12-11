//ff:func feature=stml type=parser control=sequence
//ff:what parsePageFile — 페이지 파일을 읽어 ParsePage하고 진단을 이어 붙인다
package stml

import (
	"os"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// parsePageFile reads and parses the page at path, appending diagnostics
// to diags.
func parsePageFile(path string, diags []diagnostic.Diagnostic) (*Page, []diagnostic.Diagnostic) {
	src, err := os.ReadFile(path)
	if err != nil {
		return &Page{Name: fileName(path), File: path}, append(diags, readDiag(path, err))
	}
	page, more := ParsePage(path, src)
	return page, append(diags, more...)
}
