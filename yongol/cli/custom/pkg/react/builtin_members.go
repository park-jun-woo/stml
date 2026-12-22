//ff:func feature=react type=generator control=iteration dimension=1
//ff:what builtinMembers — Props 형에 생성기가 더하는 선택 멤버(links, menu, onLogout, children) 중 계약 이름과 겹치지 않는 것
package react

import "strings"

// builtinMembers writes the optional members every Props type gets, except
// those a contract prop or event already declares, and records the type
// imports they need.
func builtinMembers(taken map[string]bool, use *typeUse) string {
	members := [][2]string{
		{"links", "Record<string, string>"},
		{"menu", "MenuItem[]"},
		{"onLogout", "() => void"},
		{"children", "ReactNode"},
	}
	var b strings.Builder
	for _, m := range members {
		if taken[m[0]] {
			continue
		}
		use.menuItem = use.menuItem || m[0] == "menu"
		use.reactNode = use.reactNode || m[0] == "children"
		b.WriteString("  " + m[0] + "?: " + m[1] + ";\n")
	}
	return b.String()
}
