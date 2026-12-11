//ff:func feature=stml type=util control=iteration dimension=1
//ff:what sourceNames — 원천 목록 중 한 종류의 이름 집합
package stml

// sourceNames returns the names of the sources of the given kind.
func sourceNames(srcs []Source, kind SourceKind) map[string]bool {
	names := map[string]bool{}
	for _, s := range srcs {
		if s.Kind == kind {
			names[s.Name] = true
		}
	}
	return names
}
