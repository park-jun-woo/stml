//ff:func feature=stml type=util control=iteration dimension=1
//ff:what routeParams — 경로의 마디 이름들(:Name)
package stml

import "strings"

// routeParams returns the segment names of route ("/posts/:PostID" ->
// PostID).
func routeParams(route string) []string {
	var names []string
	for _, seg := range strings.Split(route, "/") {
		if name, ok := strings.CutPrefix(seg, ":"); ok {
			names = append(names, name)
		}
	}
	return names
}
