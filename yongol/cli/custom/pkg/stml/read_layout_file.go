//ff:func feature=stml type=parser control=sequence
//ff:what readLayoutFile — 레이아웃 파일 하나를 읽어 사이트에 담는다
package stml

import (
	"os"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readLayoutFile reads one layout file into site.Layouts.
func readLayoutFile(site *Site, path string) []diagnostic.Diagnostic {
	src, err := os.ReadFile(path)
	if err != nil {
		return []diagnostic.Diagnostic{readDiag(path, err)}
	}
	l, diags := readLayout(path, src)
	site.Layouts = append(site.Layouts, l)
	return diags
}
