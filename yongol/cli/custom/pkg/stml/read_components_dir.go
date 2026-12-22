//ff:func feature=contract type=parser control=iteration dimension=1
//ff:what readComponentsDir — components/의 계약(.yaml)을 읽고 구현(.tsx)을 짝짓는다(다른 파일, 계약 없는 .tsx는 진단)
package stml

import (
	"os"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readComponentsDir reads components/: every <name>.yaml is a contract and
// every <name>.tsx the implementation of the contract of the same name.
func readComponentsDir(site *Site, dir string) []diagnostic.Diagnostic {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []diagnostic.Diagnostic{readDiag(dir, err)}
	}
	tsx := map[string]string{}
	var diags []diagnostic.Diagnostic
	for _, e := range entries {
		diags = append(diags, readComponentEntry(site, dir, e, tsx)...)
	}
	return append(diags, pairTSX(site, tsx)...)
}
