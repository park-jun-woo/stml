//ff:func feature=stml type=util control=iteration dimension=1
//ff:what cycleMembers — 키 하나와 서로 닿는 키들(그 고리), 이름 차례
package stml

import "slices"

// cycleMembers returns the keys on a cycle with name (each reaches name
// and is reached from it), sorted.
func cycleMembers(g map[string][]string, name string) []string {
	members := []string{name}
	for k := range reach(g, name, map[string]bool{}) {
		if k != name && reach(g, k, map[string]bool{})[name] {
			members = append(members, k)
		}
	}
	slices.Sort(members)
	return members
}
