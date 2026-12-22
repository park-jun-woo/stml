//ff:func feature=react type=util control=iteration dimension=1
//ff:what namer.take — base 이름을 잡는다. 이미 있으면 뒤에 2, 3 …을 붙인다
package react

import "strconv"

// take reserves base, or base2, base3 ... when base is taken.
func (n *namer) take(base string) string {
	name := base
	for i := 2; n.taken[name]; i++ {
		name = base + strconv.Itoa(i)
	}
	n.taken[name] = true
	return name
}
