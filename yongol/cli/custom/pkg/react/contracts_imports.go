//ff:func feature=react type=generator control=sequence
//ff:what contractsImports — contracts.ts가 실제로 쓰는 형만 가져오는 import 줄(noUnusedLocals)
package react

// contractsImports writes the type imports contracts.ts uses.
func contractsImports(use typeUse) string {
	imp := &imports{}
	if use.reactNode {
		imp.addType("react", "ReactNode")
	}
	if use.menuItem {
		imp.addType("./runtime", "MenuItem")
	}
	if use.slot {
		imp.addType("./runtime", "Slot")
	}
	if use.components {
		imp.addType("../api/schema", "components")
	}
	return imp.render()
}
