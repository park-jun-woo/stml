//ff:func feature=stml type=parser control=sequence
//ff:what readPageFile — 페이지 파일 하나를 읽어 사이트에 담는다
package stml

import (
	"os"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readPageFile reads one page file into site.Pages.
func readPageFile(site *Site, path string) []diagnostic.Diagnostic {
	src, err := os.ReadFile(path)
	if err != nil {
		return []diagnostic.Diagnostic{readDiag(path, err)}
	}
	p, diags := readPage(path, src)
	site.Pages = append(site.Pages, p)
	return diags
}
