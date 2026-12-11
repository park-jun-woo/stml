//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what componentNames — components/ 폴더의 *.tsx 이름 목록(.html이 있으면 STP-010)
package stml

import (
	"os"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// componentNames lists the island components of <dir>: every *.tsx file
// name without the extension. An .html file below it is not read and is
// reported.
func componentNames(dir string, diags []diagnostic.Diagnostic) ([]string, []diagnostic.Diagnostic) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, append(diags, readDiag(dir, err))
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tsx") && !e.IsDir() {
			names = append(names, strings.TrimSuffix(e.Name(), ".tsx"))
		}
	}
	return names, append(diags, strayHTML(dir)...)
}
