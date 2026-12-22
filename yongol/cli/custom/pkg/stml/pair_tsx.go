//ff:func feature=contract type=parser control=iteration dimension=1
//ff:what pairTSX — 구현 .tsx를 같은 이름의 계약에 붙인다(계약 없는 .tsx는 진단)
package stml

import (
	"fmt"
	"maps"
	"slices"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// pairTSX sets Contract.TSX for every implementation with a contract and
// reports the others: the generator types every component from its
// contract.
func pairTSX(site *Site, tsx map[string]string) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, name := range slices.Sorted(maps.Keys(tsx)) {
		if c := site.Components[name]; c != nil {
			c.TSX = tsx[name]
			continue
		}
		diags = append(diags, parseDiag(diagnostic.Pos{File: tsx[name]}, CodeNotRead, fmt.Sprintf("components/%s.tsx has no contract components/%s.yaml", name, name), "Write the contract (props, required, events) beside it"))
	}
	return diags
}
