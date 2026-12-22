//ff:func feature=react type=generator control=iteration dimension=1
//ff:what contractsFile — src/stml/contracts.ts(계약마다 Props 형, 이름 순)
package react

import (
	"sort"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// contractsFile writes src/stml/contracts.ts: one Props type per contract.
func contractsFile(site *stml.Site) []byte {
	names := make([]string, 0, len(site.Components))
	for name := range site.Components {
		names = append(names, name)
	}
	sort.Strings(names)
	var use typeUse
	var body strings.Builder
	for _, name := range names {
		body.WriteString("\n" + contractType(site.Components[name], &use))
	}
	if len(names) == 0 {
		return []byte(generatedHeader + "export {};\n")
	}
	return []byte(generatedHeader + contractsImports(use) + body.String())
}
