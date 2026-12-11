//ff:func feature=stml type=test control=iteration dimension=1
//ff:what sourceNames — 원천 목록에서 그 종류의 이름만 집합으로 모으는지 본다
package stml

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestSourceNames(t *testing.T) {
	srcs := []Source{{Kind: SourceQuery, Name: "page"}, {Kind: SourceRoute, Name: "ID"}, {Kind: SourceQuery, Name: "sort"}, {Kind: SourceQuery, Name: "page"}, {Kind: SourceCarry, Name: "token"}}
	cases := []struct {
		kind SourceKind
		want string
	}{
		{SourceQuery, "page sort"},
		{SourceRoute, "ID"},
		{SourceEnv, ""},
	}
	for _, c := range cases {
		if got := strings.Join(slices.Sorted(maps.Keys(sourceNames(srcs, c.kind))), " "); got != c.want {
			t.Errorf("sourceNames(%s) = %q, want %q", c.kind, got, c.want)
		}
	}
}
