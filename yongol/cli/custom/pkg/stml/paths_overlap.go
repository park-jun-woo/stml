//ff:func feature=stml type=util control=sequence
//ff:what pathsOverlap — 두 ctx 경로가 같거나 하나가 다른 하나 안에 있는지
package stml

import "slices"

// pathsOverlap reports whether a and b are the same path or one is a
// prefix of the other.
func pathsOverlap(a, b []string) bool {
	n := min(len(a), len(b))
	return slices.Equal(a[:n], b[:n])
}
