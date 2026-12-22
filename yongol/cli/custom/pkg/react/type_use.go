//ff:type feature=react type=model
//ff:what typeUse — contracts.ts가 실제로 쓰는 형 import(components 스키마, Slot)
package react

// typeUse records which type imports contracts.ts needs (noUnusedLocals).
type typeUse struct {
	components bool // components["schemas"][...] from ../api/schema
	slot       bool // Slot from ./runtime
	menuItem   bool // MenuItem from ./runtime
	reactNode  bool // ReactNode from react
}
